package usecase

import (
	"context"
	"time"

	"github.com/enterprise/workflow-engine/internal/domain"
	pkgerrors "github.com/enterprise/workflow-engine/pkg/errors"
	"github.com/google/uuid"
)

type WorkflowUseCase interface {
	CreateWorkflow(ctx context.Context, userID uuid.UUID, req CreateWorkflowRequest) (*domain.Workflow, error)
	GetWorkflow(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*domain.Workflow, error)
	GetUserWorkflows(ctx context.Context, userID uuid.UUID) ([]domain.Workflow, error)
	UpdateWorkflow(ctx context.Context, id uuid.UUID, userID uuid.UUID, req UpdateWorkflowRequest) (*domain.Workflow, error)
	DeleteWorkflow(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	ActivateWorkflow(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	DeactivateWorkflow(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
}

type CreateWorkflowRequest struct {
	Name        string                      `json:"name" validate:"required,min=3,max=100"`
	Description string                      `json:"description" validate:"max=500"`
	TriggerType domain.TriggerType          `json:"trigger_type" validate:"required,oneof=webhook manual schedule"`
	Steps       []CreateWorkflowStepRequest `json:"steps" validate:"required,min=1,dive"`
	Config      map[string]any              `json:"config"`
}

type CreateWorkflowStepRequest struct {
	Name       string            `json:"name" validate:"required,min=2,max=100"`
	ActionType domain.ActionType `json:"action_type" validate:"required,oneof=http delay log email"`
	Config     map[string]any    `json:"config" validate:"required"`
	Order      int               `json:"order" validate:"required,min=1"`
}

type UpdateWorkflowRequest struct {
	Name        string             `json:"name" validate:"omitempty,min=3,max=100"`
	Description string             `json:"description" validate:"max=500"`
	TriggerType domain.TriggerType `json:"trigger_type" validate:"omitempty,oneof=webhook manual schedule"`
}

type workflowUseCase struct {
	workflowRepo     domain.WorkflowRepository
	workflowStepRepo domain.WorkflowStepRepository
	executionRepo    domain.ExecutionRepository
}

func NewWorkflowUseCase(
	workflowRepo domain.WorkflowRepository,
	workflowStepRepo domain.WorkflowStepRepository,
) WorkflowUseCase {
	return &workflowUseCase{
		workflowRepo:     workflowRepo,
		workflowStepRepo: workflowStepRepo,
	}
}

func (u *workflowUseCase) CreateWorkflow(ctx context.Context, userID uuid.UUID, req CreateWorkflowRequest) (*domain.Workflow, error) {
	workflow := &domain.Workflow{
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		TriggerType: req.TriggerType,
		Status:      domain.WorkflowStatusDraft,
		Config:      req.Config,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := u.workflowRepo.Create(ctx, workflow); err != nil {
		return nil, pkgerrors.NewInternalError("failed to create workflow", false)
	}

	steps := make([]domain.WorkflowStep, 0, len(req.Steps))
	for _, stepReq := range req.Steps {
		step := domain.WorkflowStep{
			ID:         uuid.New(),
			WorkflowID: workflow.ID,
			Name:       stepReq.Name,
			ActionType: stepReq.ActionType,
			Config:     stepReq.Config,
			Order:      stepReq.Order,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}
		steps = append(steps, step)
	}

	if err := u.workflowStepRepo.BulkCreate(ctx, steps); err != nil {
		return nil, pkgerrors.NewInternalError("failed to create workflow steps", false)
	}

	workflow.Steps = steps
	return workflow, nil
}

func (u *workflowUseCase) GetWorkflow(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*domain.Workflow, error) {
	workflow, err := u.workflowRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if workflow.UserID != userID {
		return nil, pkgerrors.NewForbiddenError("access denied")
	}

	steps, err := u.workflowStepRepo.GetByWorkflowID(ctx, id)
	if err != nil {
		return nil, pkgerrors.NewInternalError("failed to get workflow steps", false)
	}

	workflow.Steps = steps
	return workflow, nil
}

func (u *workflowUseCase) GetUserWorkflows(ctx context.Context, userID uuid.UUID) ([]domain.Workflow, error) {
	workflows, err := u.workflowRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, pkgerrors.NewInternalError("failed to get workflows", false)
	}

	for i := range workflows {
		steps, err := u.workflowStepRepo.GetByWorkflowID(ctx, workflows[i].ID)
		if err != nil {
			return nil, pkgerrors.NewInternalError("failed to get workflow steps", false)
		}
		workflows[i].Steps = steps
	}

	return workflows, nil
}

func (u *workflowUseCase) UpdateWorkflow(ctx context.Context, id uuid.UUID, userID uuid.UUID, req UpdateWorkflowRequest) (*domain.Workflow, error) {
	workflow, err := u.workflowRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if workflow.UserID != userID {
		return nil, pkgerrors.NewForbiddenError("access denied")
	}

	if req.Name != "" {
		workflow.Name = req.Name
	}
	if req.Description != "" {
		workflow.Description = req.Description
	}
	if req.TriggerType != "" {
		workflow.TriggerType = req.TriggerType
	}

	workflow.UpdatedAt = time.Now()

	if err := u.workflowRepo.Update(ctx, workflow); err != nil {
		return nil, pkgerrors.NewInternalError("failed to update workflow", false)
	}

	return workflow, nil
}

func (u *workflowUseCase) DeleteWorkflow(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	workflow, err := u.workflowRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if workflow.UserID != userID {
		return pkgerrors.NewForbiddenError("access denied")
	}

	if err := u.workflowStepRepo.DeleteByWorkflowID(ctx, id); err != nil {
		return pkgerrors.NewInternalError("failed to delete workflow steps", false)
	}

	if err := u.workflowRepo.Delete(ctx, id); err != nil {
		return pkgerrors.NewInternalError("failed to delete workflow", false)
	}

	return nil
}

func (u *workflowUseCase) ActivateWorkflow(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	workflow, err := u.workflowRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if workflow.UserID != userID {
		return pkgerrors.NewForbiddenError("access denied")
	}

	workflow.Status = domain.WorkflowStatusActive
	workflow.UpdatedAt = time.Now()

	// If it's a scheduled workflow, enable the schedule and set next run time
	if workflow.TriggerType == domain.TriggerTypeSchedule {
		if workflow.Config == nil {
			workflow.Config = make(map[string]any)
		}

		if scheduleConfig, ok := workflow.Config["schedule"].(map[string]interface{}); ok {
			// Enable the schedule
			scheduleConfig["enabled"] = true

			// Get interval seconds
			// intervalSeconds := int64(300) // default 5 minutes
			// if val, ok := scheduleConfig["interval_seconds"].(float64); ok {
			// 	intervalSeconds = int64(val)
			// }

			// Set next run time to NOW (immediate first execution)
			now := time.Now()
			scheduleConfig["start_time"] = now.Format(time.RFC3339)
			scheduleConfig["next_run_time"] = now.Format(time.RFC3339)
			scheduleConfig["last_run_time"] = nil

			workflow.Config["schedule"] = scheduleConfig
		}
	}

	if err := u.workflowRepo.Update(ctx, workflow); err != nil {
		return pkgerrors.NewInternalError("failed to activate workflow", false)
	}

	return nil
}

func (u *workflowUseCase) DeactivateWorkflow(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	workflow, err := u.workflowRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if workflow.UserID != userID {
		return pkgerrors.NewForbiddenError("access denied")
	}

	workflow.Status = domain.WorkflowStatusInactive
	workflow.UpdatedAt = time.Now()

	// If it's a scheduled workflow, disable the schedule
	if workflow.TriggerType == domain.TriggerTypeSchedule && workflow.Config != nil {
		if scheduleConfig, ok := workflow.Config["schedule"].(map[string]interface{}); ok {
			scheduleConfig["enabled"] = false
			workflow.Config["schedule"] = scheduleConfig
		}
	}

	if err := u.workflowRepo.Update(ctx, workflow); err != nil {
		return pkgerrors.NewInternalError("failed to deactivate workflow", false)
	}

	return nil
}
