package domain

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user in the system
type User struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// WorkflowStatus represents the status of a workflow
type WorkflowStatus string

const (
	WorkflowStatusActive   WorkflowStatus = "active"
	WorkflowStatusInactive WorkflowStatus = "inactive"
	WorkflowStatusDraft    WorkflowStatus = "draft"
)

// Workflow represents a workflow definition
type Workflow struct {
	ID          uuid.UUID      `json:"id"`
	UserID      uuid.UUID      `json:"user_id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	TriggerType TriggerType    `json:"trigger_type"`
	Status      WorkflowStatus `json:"status"`
	Config      map[string]any `json:"config,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	Steps       []WorkflowStep `json:"steps,omitempty"`
}

// TriggerType represents the type of trigger
type TriggerType string

const (
	TriggerTypeWebhook  TriggerType = "webhook"
	TriggerTypeManual   TriggerType = "manual"
	TriggerTypeSchedule TriggerType = "schedule"
)

// ActionType represents the type of action
type ActionType string

const (
	ActionTypeHTTP  ActionType = "http"
	ActionTypeDelay ActionType = "delay"
	ActionTypeLog   ActionType = "log"
	ActionTypeEmail ActionType = "email"
)

// WorkflowStep represents a step in a workflow
type WorkflowStep struct {
	ID         uuid.UUID      `json:"id"`
	WorkflowID uuid.UUID      `json:"workflow_id"`
	Name       string         `json:"name"`
	ActionType ActionType     `json:"action_type"`
	Config     map[string]any `json:"config"`
	Order      int            `json:"order"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

// ExecutionStatus represents the status of an execution
type ExecutionStatus string

const (
	ExecutionStatusPending   ExecutionStatus = "pending"
	ExecutionStatusRunning   ExecutionStatus = "running"
	ExecutionStatusCompleted ExecutionStatus = "completed"
	ExecutionStatusFailed    ExecutionStatus = "failed"
	ExecutionStatusCancelled ExecutionStatus = "cancelled"
)

// Execution represents a workflow execution
type Execution struct {
	ID          uuid.UUID       `json:"id"`
	WorkflowID  uuid.UUID       `json:"workflow_id"`
	Status      ExecutionStatus `json:"status"`
	TriggerData map[string]any  `json:"trigger_data,omitempty"`
	StartedAt   time.Time       `json:"started_at"`
	CompletedAt *time.Time      `json:"completed_at,omitempty"`
	Error       string          `json:"error,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	Logs        []ExecutionLog  `json:"logs,omitempty"`
}

// ExecutionLog represents a log entry for an execution step
type ExecutionLog struct {
	ID          uuid.UUID       `json:"id"`
	ExecutionID uuid.UUID       `json:"execution_id"`
	StepID      uuid.UUID       `json:"step_id"`
	StepName    string          `json:"step_name"`
	Status      ExecutionStatus `json:"status"`
	Input       map[string]any  `json:"input,omitempty"`
	Output      map[string]any  `json:"output,omitempty"`
	Error       string          `json:"error,omitempty"`
	RetryCount  int             `json:"retry_count"`
	StartedAt   time.Time       `json:"started_at"`
	CompletedAt *time.Time      `json:"completed_at,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
}

// Job represents a queued job
type Job struct {
	ID          uuid.UUID      `json:"id"`
	Type        string         `json:"type"`
	Payload     map[string]any `json:"payload"`
	Status      string         `json:"status"`
	MaxRetries  int            `json:"max_retries"`
	RetryCount  int            `json:"retry_count"`
	ScheduledAt time.Time      `json:"scheduled_at"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// WebhookConfig represents webhook configuration for GitHub
type WebhookConfig struct {
	RepoURL    string `json:"repo_url"`    // GitHub repository URL
	Secret     string `json:"secret"`      // Webhook secret for validation
	WebhookURL string `json:"webhook_url"` // Auto-generated webhook URL
	Events     []string `json:"events"`    // Events to listen for (push, pull_request, etc.)
}

// ScheduleConfig represents schedule configuration for cron jobs
type ScheduleConfig struct {
	IntervalSeconds int       `json:"interval_seconds"` // Interval in seconds
	StartTime       time.Time `json:"start_time"`       // When the schedule was started
	LastRunTime     *time.Time `json:"last_run_time"`   // Last execution time
	NextRunTime     *time.Time `json:"next_run_time"`   // Next scheduled execution time
	Enabled         bool      `json:"enabled"`          // Whether schedule is active
}

// WebhookEvent represents a webhook event from GitHub
type WebhookEvent struct {
	ID          uuid.UUID      `json:"id"`
	WorkflowID  uuid.UUID      `json:"workflow_id"`
	EventType   string         `json:"event_type"`   // push, pull_request, etc.
	Payload     map[string]any `json:"payload"`      // Full GitHub payload
	Signature   string         `json:"signature"`    // GitHub signature for validation
	Processed   bool           `json:"processed"`
	CreatedAt   time.Time      `json:"created_at"`
}
