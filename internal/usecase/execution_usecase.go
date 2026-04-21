package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/enterprise/workflow-engine/internal/domain"
	"github.com/enterprise/workflow-engine/internal/infrastructure/worker"
	pkgerrors "github.com/enterprise/workflow-engine/pkg/errors"
)

type ExecutionUseCase interface {
	TriggerWorkflow(ctx context.Context, workflowID uuid.UUID, triggerData map[string]any) (*domain.Execution, error)
	GetExecution(ctx context.Context, executionID uuid.UUID) (*domain.Execution, error)
	GetWorkflowExecutions(ctx context.Context, workflowID uuid.UUID, limit, offset int) ([]domain.Execution, error)
	GetExecutionLogs(ctx context.Context, executionID uuid.UUID) ([]domain.ExecutionLog, error)
}

type executionUseCase struct {
	workflowRepo     domain.WorkflowRepository
	workflowStepRepo domain.WorkflowStepRepository
	executionRepo    domain.ExecutionRepository
	executionLogRepo domain.ExecutionLogRepository
	executor         worker.Executor
}

func NewExecutionUseCase(
	workflowRepo domain.WorkflowRepository,
	workflowStepRepo domain.WorkflowStepRepository,
	executionRepo domain.ExecutionRepository,
	executionLogRepo domain.ExecutionLogRepository,
	executor worker.Executor,
) ExecutionUseCase {
	return &executionUseCase{
		workflowRepo:     workflowRepo,
		workflowStepRepo: workflowStepRepo,
		executionRepo:    executionRepo,
		executionLogRepo: executionLogRepo,
		executor:         executor,
	}
}

func (u *executionUseCase) TriggerWorkflow(ctx context.Context, workflowID uuid.UUID, triggerData map[string]any) (*domain.Execution, error) {
	workflow, err := u.workflowRepo.GetByID(ctx, workflowID)
	if err != nil {
		return nil, err
	}

	if workflow.Status != domain.WorkflowStatusActive {
		return nil, pkgerrors.NewInvalidInputError("workflow is not active")
	}

	steps, err := u.workflowStepRepo.GetByWorkflowID(ctx, workflowID)
	if err != nil {
		return nil, pkgerrors.NewInternalError("failed to get workflow steps", false)
	}

	if len(steps) == 0 {
		return nil, pkgerrors.NewInvalidInputError("workflow has no steps")
	}

	execution := &domain.Execution{
		WorkflowID:  workflowID,
		Status:      domain.ExecutionStatusPending,
		TriggerData: triggerData,
		StartedAt:   time.Now(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := u.executionRepo.Create(ctx, execution); err != nil {
		return nil, pkgerrors.NewInternalError("failed to create execution", false)
	}

	go u.executor.ExecuteWorkflow(context.Background(), execution.ID, steps)

	return execution, nil
}

func (u *executionUseCase) GetExecution(ctx context.Context, executionID uuid.UUID) (*domain.Execution, error) {
	execution, err := u.executionRepo.GetByID(ctx, executionID)
	if err != nil {
		return nil, err
	}

	logs, err := u.executionLogRepo.GetByExecutionID(ctx, executionID)
	if err != nil {
		return nil, pkgerrors.NewInternalError("failed to get execution logs", false)
	}

	execution.Logs = logs
	return execution, nil
}

func (u *executionUseCase) GetWorkflowExecutions(ctx context.Context, workflowID uuid.UUID, limit, offset int) ([]domain.Execution, error) {
	executions, err := u.executionRepo.GetByWorkflowID(ctx, workflowID, limit, offset)
	if err != nil {
		return nil, pkgerrors.NewInternalError("failed to get executions", false)
	}

	return executions, nil
}

func (u *executionUseCase) GetExecutionLogs(ctx context.Context, executionID uuid.UUID) ([]domain.ExecutionLog, error) {
	logs, err := u.executionLogRepo.GetByExecutionID(ctx, executionID)
	if err != nil {
		return nil, pkgerrors.NewInternalError("failed to get execution logs", false)
	}

	return logs, nil
}
