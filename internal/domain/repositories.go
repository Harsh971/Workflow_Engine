package domain

import (
	"context"

	"github.com/google/uuid"
)

// UserRepository defines the interface for user data access
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// WorkflowRepository defines the interface for workflow data access
type WorkflowRepository interface {
	Create(ctx context.Context, workflow *Workflow) error
	GetByID(ctx context.Context, id uuid.UUID) (*Workflow, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]Workflow, error)
	Update(ctx context.Context, workflow *Workflow) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetActiveWorkflows(ctx context.Context) ([]Workflow, error)
	GetScheduledWorkflows(ctx context.Context) ([]Workflow, error)
}

// WorkflowStepRepository defines the interface for workflow step data access
type WorkflowStepRepository interface {
	Create(ctx context.Context, step *WorkflowStep) error
	GetByWorkflowID(ctx context.Context, workflowID uuid.UUID) ([]WorkflowStep, error)
	GetByID(ctx context.Context, id uuid.UUID) (*WorkflowStep, error)
	Update(ctx context.Context, step *WorkflowStep) error
	Delete(ctx context.Context, id uuid.UUID) error
	DeleteByWorkflowID(ctx context.Context, workflowID uuid.UUID) error
	BulkCreate(ctx context.Context, steps []WorkflowStep) error
}

// ExecutionRepository defines the interface for execution data access
type ExecutionRepository interface {
	Create(ctx context.Context, execution *Execution) error
	GetByID(ctx context.Context, id uuid.UUID) (*Execution, error)
	GetByWorkflowID(ctx context.Context, workflowID uuid.UUID, limit, offset int) ([]Execution, error)
	Update(ctx context.Context, execution *Execution) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status ExecutionStatus, err string) error
}

// ExecutionLogRepository defines the interface for execution log data access
type ExecutionLogRepository interface {
	Create(ctx context.Context, log *ExecutionLog) error
	GetByExecutionID(ctx context.Context, executionID uuid.UUID) ([]ExecutionLog, error)
	Update(ctx context.Context, log *ExecutionLog) error
}

// JobRepository defines the interface for job queue data access
type JobRepository interface {
	Enqueue(ctx context.Context, job *Job) error
	Dequeue(ctx context.Context) (*Job, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
	IncrementRetry(ctx context.Context, id uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (*Job, error)
}

// CacheRepository defines the interface for cache operations
type CacheRepository interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string, expiration int) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
}

// WebhookEventRepository defines the interface for webhook event data access
type WebhookEventRepository interface {
	Create(ctx context.Context, event *WebhookEvent) error
	GetByID(ctx context.Context, id uuid.UUID) (*WebhookEvent, error)
	GetUnprocessedEvents(ctx context.Context, limit int) ([]WebhookEvent, error)
	MarkAsProcessed(ctx context.Context, id uuid.UUID) error
}
