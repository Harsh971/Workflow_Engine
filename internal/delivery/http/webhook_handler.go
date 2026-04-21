package http

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/enterprise/workflow-engine/internal/domain"
	"github.com/enterprise/workflow-engine/internal/usecase"
	pkgerrors "github.com/enterprise/workflow-engine/pkg/errors"
	"github.com/enterprise/workflow-engine/pkg/response"
)

type WebhookHandler struct {
	workflowUseCase  usecase.WorkflowUseCase
	executionUseCase usecase.ExecutionUseCase
	webhookRepo      domain.WebhookEventRepository
	workflowRepo     domain.WorkflowRepository
}

func NewWebhookHandler(
	workflowUseCase usecase.WorkflowUseCase,
	executionUseCase usecase.ExecutionUseCase,
	webhookRepo domain.WebhookEventRepository,
	workflowRepo domain.WorkflowRepository,
) *WebhookHandler {
	return &WebhookHandler{
		workflowUseCase:  workflowUseCase,
		executionUseCase: executionUseCase,
		webhookRepo:      webhookRepo,
		workflowRepo:     workflowRepo,
	}
}

// HandleGitHubWebhook receives and processes GitHub webhook events
func (h *WebhookHandler) HandleGitHubWebhook(c *gin.Context) {
	workflowIDStr := c.Param("workflow_id")
	workflowID, err := uuid.Parse(workflowIDStr)
	if err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError("invalid workflow ID"))
		return
	}

	// Get workflow to verify it exists and get webhook secret
	workflow, err := h.workflowRepo.GetByID(c.Request.Context(), workflowID)
	if err != nil {
		response.Error(c, err)
		return
	}

	// Verify workflow is active and is webhook type
	if workflow.Status != domain.WorkflowStatusActive {
		response.Error(c, pkgerrors.NewInvalidInputError("workflow is not active"))
		return
	}

	if workflow.TriggerType != domain.TriggerTypeWebhook {
		response.Error(c, pkgerrors.NewInvalidInputError("workflow is not configured for webhooks"))
		return
	}

	// Read the request body
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError("failed to read request body"))
		return
	}

	// Get GitHub signature for validation
	signature := c.GetHeader("X-Hub-Signature-256")
	eventType := c.GetHeader("X-GitHub-Event")

	// Validate signature if webhook secret is configured
	if webhookSecret, ok := workflow.Config["webhook_secret"].(string); ok && webhookSecret != "" {
		if !h.validateGitHubSignature(body, signature, webhookSecret) {
			response.Error(c, pkgerrors.NewUnauthorizedError("invalid webhook signature"))
			return
		}
	}

	// Parse the payload
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError("invalid JSON payload"))
		return
	}

	// Store the webhook event
	webhookEvent := &domain.WebhookEvent{
		WorkflowID: workflowID,
		EventType:  eventType,
		Payload:    payload,
		Signature:  signature,
		Processed:  false,
		CreatedAt:  time.Now(),
	}

	if err := h.webhookRepo.Create(c.Request.Context(), webhookEvent); err != nil {
		response.Error(c, pkgerrors.NewInternalError("failed to store webhook event", false))
		return
	}

	// Prepare trigger data from GitHub payload
	triggerData := map[string]any{
		"source":     "github_webhook",
		"event_type": eventType,
		"event_id":   webhookEvent.ID.String(),
	}

	// Extract useful information based on event type
	if eventType == "push" {
		if ref, ok := payload["ref"].(string); ok {
			triggerData["branch"] = strings.TrimPrefix(ref, "refs/heads/")
		}
		if commits, ok := payload["commits"].([]interface{}); ok {
			triggerData["commits_count"] = len(commits)
		}
		if pusher, ok := payload["pusher"].(map[string]interface{}); ok {
			if name, ok := pusher["name"].(string); ok {
				triggerData["pusher"] = name
			}
		}
	} else if eventType == "pull_request" {
		if pr, ok := payload["pull_request"].(map[string]interface{}); ok {
			if number, ok := pr["number"].(float64); ok {
				triggerData["pr_number"] = int(number)
			}
			if title, ok := pr["title"].(string); ok {
				triggerData["pr_title"] = title
			}
		}
		if action, ok := payload["action"].(string); ok {
			triggerData["action"] = action
		}
	}

	// Trigger workflow execution asynchronously
	go func() {
		_, err := h.executionUseCase.TriggerWorkflow(c.Request.Context(), workflowID, triggerData)
		if err != nil {
			// Log error but don't fail the webhook response
			println("Failed to trigger workflow:", err.Error())
		} else {
			// Mark webhook as processed
			_ = h.webhookRepo.MarkAsProcessed(c.Request.Context(), webhookEvent.ID)
		}
	}()

	// Return success immediately
	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"message":  "Webhook received and processing",
		"event_id": webhookEvent.ID.String(),
	})
}

// validateGitHubSignature validates the GitHub webhook signature
func (h *WebhookHandler) validateGitHubSignature(body []byte, signature, secret string) bool {
	if signature == "" || secret == "" {
		return false
	}

	// GitHub sends signature in format: sha256=<hash>
	if !strings.HasPrefix(signature, "sha256=") {
		return false
	}

	expectedSig := signature[7:] // Remove "sha256=" prefix

	// Compute HMAC
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	actualSig := hex.EncodeToString(mac.Sum(nil))

	// Compare signatures
	return hmac.Equal([]byte(expectedSig), []byte(actualSig))
}

// GetWebhookInfo returns webhook configuration for a workflow
func (h *WebhookHandler) GetWebhookInfo(c *gin.Context) {
	workflowIDStr := c.Param("id")
	workflowID, err := uuid.Parse(workflowIDStr)
	if err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError("invalid workflow ID"))
		return
	}

	workflow, err := h.workflowRepo.GetByID(c.Request.Context(), workflowID)
	if err != nil {
		response.Error(c, err)
		return
	}

	if workflow.TriggerType != domain.TriggerTypeWebhook {
		response.Error(c, pkgerrors.NewInvalidInputError("workflow is not configured for webhooks"))
		return
	}

	webhookURL, _ := workflow.Config["webhook_url"].(string)
	webhookSecret, _ := workflow.Config["webhook_secret"].(string)

	// Get the full URL including domain
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	fullWebhookURL := scheme + "://" + c.Request.Host + webhookURL

	response.Success(c, http.StatusOK, "", gin.H{
		"webhook_url":    fullWebhookURL,
		"webhook_secret": webhookSecret,
		"instructions": gin.H{
			"1": "Go to your GitHub repository settings",
			"2": "Click on 'Webhooks' and then 'Add webhook'",
			"3": "Set the Payload URL to the webhook_url above",
			"4": "Set Content type to 'application/json'",
			"5": "Set Secret to the webhook_secret above",
			"6": "Select the events you want to trigger this workflow (e.g., 'push', 'pull_request')",
			"7": "Click 'Add webhook' to save",
		},
	})
}
