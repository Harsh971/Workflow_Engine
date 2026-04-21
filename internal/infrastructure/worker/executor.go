package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/enterprise/workflow-engine/config"
	"github.com/enterprise/workflow-engine/internal/domain"
	"github.com/enterprise/workflow-engine/internal/infrastructure/logger"
	pkgerrors "github.com/enterprise/workflow-engine/pkg/errors"
)

type Executor interface {
	ExecuteWorkflow(ctx context.Context, executionID uuid.UUID, steps []domain.WorkflowStep)
}

type executor struct {
	executionRepo    domain.ExecutionRepository
	executionLogRepo domain.ExecutionLogRepository
	cfg              config.WorkerConfig
	httpClient       *http.Client
}

func NewExecutor(
	executionRepo domain.ExecutionRepository,
	executionLogRepo domain.ExecutionLogRepository,
	cfg config.WorkerConfig,
) Executor {
	return &executor{
		executionRepo:    executionRepo,
		executionLogRepo: executionLogRepo,
		cfg:              cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (e *executor) ExecuteWorkflow(ctx context.Context, executionID uuid.UUID, steps []domain.WorkflowStep) {
	logger.Info(ctx, "Starting workflow execution", map[string]interface{}{
		"execution_id": executionID.String(),
		"steps_count":  len(steps),
	})

	err := e.executionRepo.UpdateStatus(ctx, executionID, domain.ExecutionStatusRunning, "")
	if err != nil {
		logger.Error(ctx, "Failed to update execution status to running", err, map[string]interface{}{
			"execution_id": executionID.String(),
		})
		return
	}

	var executionError string
	for _, step := range steps {
		if err := e.executeStep(ctx, executionID, step); err != nil {
			executionError = err.Error()
			logger.Error(ctx, "Step execution failed", err, map[string]interface{}{
				"execution_id": executionID.String(),
				"step_id":      step.ID.String(),
				"step_name":    step.Name,
			})
			break
		}
	}

	finalStatus := domain.ExecutionStatusCompleted
	if executionError != "" {
		finalStatus = domain.ExecutionStatusFailed
	}

	err = e.executionRepo.UpdateStatus(ctx, executionID, finalStatus, executionError)
	if err != nil {
		logger.Error(ctx, "Failed to update execution final status", err, map[string]interface{}{
			"execution_id": executionID.String(),
			"status":       finalStatus,
		})
	}

	logger.Info(ctx, "Workflow execution completed", map[string]interface{}{
		"execution_id": executionID.String(),
		"status":       finalStatus,
	})
}

func (e *executor) executeStep(ctx context.Context, executionID uuid.UUID, step domain.WorkflowStep) error {
	log := &domain.ExecutionLog{
		ExecutionID: executionID,
		StepID:      step.ID,
		StepName:    step.Name,
		Status:      domain.ExecutionStatusRunning,
		Input:       step.Config,
		StartedAt:   time.Now(),
		CreatedAt:   time.Now(),
	}

	if err := e.executionLogRepo.Create(ctx, log); err != nil {
		return fmt.Errorf("failed to create execution log: %w", err)
	}

	var stepErr error
	var output map[string]any

	for attempt := 0; attempt <= e.cfg.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := e.calculateBackoff(attempt)
			logger.Info(ctx, "Retrying step execution", map[string]interface{}{
				"step_id": step.ID.String(),
				"attempt": attempt,
				"delay":   delay,
			})
			time.Sleep(delay)
		}

		output, stepErr = e.executeStepAction(ctx, step)
		if stepErr == nil {
			break
		}

		if !pkgerrors.IsRetryable(stepErr) {
			break
		}

		log.RetryCount = attempt + 1
	}

	now := time.Now()
	log.CompletedAt = &now
	log.Output = output

	if stepErr != nil {
		log.Status = domain.ExecutionStatusFailed
		log.Error = stepErr.Error()
	} else {
		log.Status = domain.ExecutionStatusCompleted
	}

	if err := e.executionLogRepo.Update(ctx, log); err != nil {
		logger.Error(ctx, "Failed to update execution log", err, map[string]interface{}{
			"log_id": log.ID.String(),
		})
	}

	return stepErr
}

func (e *executor) executeStepAction(ctx context.Context, step domain.WorkflowStep) (map[string]any, error) {
	switch step.ActionType {
	case domain.ActionTypeHTTP:
		return e.executeHTTPAction(ctx, step.Config)
	case domain.ActionTypeDelay:
		return e.executeDelayAction(ctx, step.Config)
	case domain.ActionTypeLog:
		return e.executeLogAction(ctx, step.Config)
	default:
		return nil, pkgerrors.NewInvalidInputError(fmt.Sprintf("unsupported action type: %s", step.ActionType))
	}
}

func (e *executor) executeHTTPAction(ctx context.Context, config map[string]any) (map[string]any, error) {
	url, ok := config["url"].(string)
	if !ok || url == "" {
		return nil, pkgerrors.NewInvalidInputError("url is required for HTTP action")
	}

	method, ok := config["method"].(string)
	if !ok || method == "" {
		method = "GET"
	}
	method = strings.ToUpper(method)

	var body io.Reader
	if method != "GET" && config["body"] != nil {
		bodyBytes, err := json.Marshal(config["body"])
		if err != nil {
			return nil, pkgerrors.NewInternalError("failed to marshal request body", false)
		}
		body = strings.NewReader(string(bodyBytes))
	}

	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, pkgerrors.NewInternalError("failed to create HTTP request", true)
	}

	if headers, ok := config["headers"].(map[string]any); ok {
		for key, value := range headers {
			if strValue, ok := value.(string); ok {
				req.Header.Set(key, strValue)
			}
		}
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, pkgerrors.NewInternalError(fmt.Sprintf("HTTP request failed: %v", err), true)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, pkgerrors.NewInternalError("failed to read response body", true)
	}

	output := map[string]any{
		"status_code": resp.StatusCode,
		"headers":     resp.Header,
		"body":        string(responseBody),
	}

	if resp.StatusCode >= 400 {
		return output, pkgerrors.NewInternalError(fmt.Sprintf("HTTP request returned status %d", resp.StatusCode), true)
	}

	return output, nil
}

func (e *executor) executeDelayAction(ctx context.Context, config map[string]any) (map[string]any, error) {
	durationSec, ok := config["duration"].(float64)
	if !ok || durationSec <= 0 {
		return nil, pkgerrors.NewInvalidInputError("duration is required for delay action")
	}

	duration := time.Duration(durationSec) * time.Second

	select {
	case <-time.After(duration):
		return map[string]any{"delayed_for": duration.String()}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (e *executor) executeLogAction(ctx context.Context, config map[string]any) (map[string]any, error) {
	message, ok := config["message"].(string)
	if !ok || message == "" {
		return nil, pkgerrors.NewInvalidInputError("message is required for log action")
	}

	level, _ := config["level"].(string)
	if level == "" {
		level = "info"
	}

	fields := map[string]interface{}{
		"action": "log",
	}

	switch strings.ToLower(level) {
	case "debug":
		logger.Debug(ctx, message, fields)
	case "warn":
		logger.Warn(ctx, message, fields)
	case "error":
		logger.Error(ctx, message, nil, fields)
	default:
		logger.Info(ctx, message, fields)
	}

	return map[string]any{
		"message": message,
		"level":   level,
		"logged":  true,
	}, nil
}

func (e *executor) calculateBackoff(attempt int) time.Duration {
	delay := e.cfg.RetryBaseDelay * time.Duration(1<<uint(attempt-1))
	if delay > e.cfg.RetryMaxDelay {
		delay = e.cfg.RetryMaxDelay
	}
	return delay
}
