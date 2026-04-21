package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/enterprise/workflow-engine/internal/domain"
	"github.com/enterprise/workflow-engine/internal/infrastructure/database"
	pkgerrors "github.com/enterprise/workflow-engine/pkg/errors"
)

type workflowRepository struct {
	db *database.DB
}

func NewWorkflowRepository(db *database.DB) domain.WorkflowRepository {
	return &workflowRepository{db: db}
}

func (r *workflowRepository) Create(ctx context.Context, workflow *domain.Workflow) error {
	query := `
		INSERT INTO workflows (id, user_id, name, description, trigger_type, status, config, webhook_secret, webhook_url, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	workflow.ID = uuid.New()

	configJSON, err := json.Marshal(workflow.Config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Generate webhook URL if trigger type is webhook
	var webhookURL sql.NullString
	var webhookSecret sql.NullString
	if workflow.TriggerType == domain.TriggerTypeWebhook {
		webhookURL.String = fmt.Sprintf("/api/v1/webhooks/%s", workflow.ID.String())
		webhookURL.Valid = true
		webhookSecret.String = uuid.New().String()
		webhookSecret.Valid = true
	}

	_, err = r.db.ExecContext(ctx, query,
		workflow.ID, workflow.UserID, workflow.Name, workflow.Description,
		workflow.TriggerType, workflow.Status, configJSON,
		webhookSecret, webhookURL,
		workflow.CreatedAt, workflow.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create workflow: %w", err)
	}

	return nil
}

func (r *workflowRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Workflow, error) {
	query := `
		SELECT id, user_id, name, description, trigger_type, status, config, webhook_secret, webhook_url, created_at, updated_at
		FROM workflows
		WHERE id = $1
	`

	var workflow domain.Workflow
	var configJSON []byte
	var webhookSecret, webhookURL sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&workflow.ID, &workflow.UserID, &workflow.Name, &workflow.Description,
		&workflow.TriggerType, &workflow.Status, &configJSON,
		&webhookSecret, &webhookURL,
		&workflow.CreatedAt, &workflow.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, pkgerrors.NewNotFoundError("workflow not found")
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get workflow: %w", err)
	}

	if len(configJSON) > 0 {
		if err := json.Unmarshal(configJSON, &workflow.Config); err != nil {
			return nil, fmt.Errorf("failed to unmarshal config: %w", err)
		}
	}

	// Add webhook info to config if available
	if webhookURL.Valid {
		if workflow.Config == nil {
			workflow.Config = make(map[string]any)
		}
		workflow.Config["webhook_url"] = webhookURL.String
		workflow.Config["webhook_secret"] = webhookSecret.String
	}

	return &workflow, nil
}

func (r *workflowRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Workflow, error) {
	query := `
		SELECT id, user_id, name, description, trigger_type, status, config, webhook_secret, webhook_url, created_at, updated_at
		FROM workflows
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get workflows by user: %w", err)
	}
	defer rows.Close()

	var workflows []domain.Workflow
	for rows.Next() {
		var workflow domain.Workflow
		var configJSON []byte
		var webhookSecret, webhookURL sql.NullString

		err := rows.Scan(
			&workflow.ID, &workflow.UserID, &workflow.Name, &workflow.Description,
			&workflow.TriggerType, &workflow.Status, &configJSON,
			&webhookSecret, &webhookURL,
			&workflow.CreatedAt, &workflow.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan workflow: %w", err)
		}

		if len(configJSON) > 0 {
			if err := json.Unmarshal(configJSON, &workflow.Config); err != nil {
				return nil, fmt.Errorf("failed to unmarshal config: %w", err)
			}
		}

		if webhookURL.Valid {
			if workflow.Config == nil {
				workflow.Config = make(map[string]any)
			}
			workflow.Config["webhook_url"] = webhookURL.String
		}

		workflows = append(workflows, workflow)
	}

	return workflows, nil
}

func (r *workflowRepository) Update(ctx context.Context, workflow *domain.Workflow) error {
	query := `
		UPDATE workflows
		SET name = $1, description = $2, trigger_type = $3, status = $4, config = $5, updated_at = $6
		WHERE id = $7
	`

	configJSON, err := json.Marshal(workflow.Config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	result, err := r.db.ExecContext(ctx, query,
		workflow.Name, workflow.Description, workflow.TriggerType,
		workflow.Status, configJSON, workflow.UpdatedAt, workflow.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update workflow: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return pkgerrors.NewNotFoundError("workflow not found")
	}

	return nil
}

func (r *workflowRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM workflows WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete workflow: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return pkgerrors.NewNotFoundError("workflow not found")
	}

	return nil
}

func (r *workflowRepository) GetActiveWorkflows(ctx context.Context) ([]domain.Workflow, error) {
	query := `
		SELECT id, user_id, name, description, trigger_type, status, config, webhook_secret, webhook_url, created_at, updated_at
		FROM workflows
		WHERE status = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, domain.WorkflowStatusActive)
	if err != nil {
		return nil, fmt.Errorf("failed to get active workflows: %w", err)
	}
	defer rows.Close()

	var workflows []domain.Workflow
	for rows.Next() {
		var workflow domain.Workflow
		var configJSON []byte
		var webhookSecret, webhookURL sql.NullString

		err := rows.Scan(
			&workflow.ID, &workflow.UserID, &workflow.Name, &workflow.Description,
			&workflow.TriggerType, &workflow.Status, &configJSON,
			&webhookSecret, &webhookURL,
			&workflow.CreatedAt, &workflow.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan workflow: %w", err)
		}

		if len(configJSON) > 0 {
			if err := json.Unmarshal(configJSON, &workflow.Config); err != nil {
				return nil, fmt.Errorf("failed to unmarshal config: %w", err)
			}
		}

		workflows = append(workflows, workflow)
	}

	return workflows, nil
}

func (r *workflowRepository) GetScheduledWorkflows(ctx context.Context) ([]domain.Workflow, error) {
	query := `
		SELECT id, user_id, name, description, trigger_type, status, config, webhook_secret, webhook_url, created_at, updated_at
		FROM workflows
		WHERE status = $1 AND trigger_type = $2
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, domain.WorkflowStatusActive, domain.TriggerTypeSchedule)
	if err != nil {
		return nil, fmt.Errorf("failed to get scheduled workflows: %w", err)
	}
	defer rows.Close()

	var workflows []domain.Workflow
	for rows.Next() {
		var workflow domain.Workflow
		var configJSON []byte
		var webhookSecret, webhookURL sql.NullString

		err := rows.Scan(
			&workflow.ID, &workflow.UserID, &workflow.Name, &workflow.Description,
			&workflow.TriggerType, &workflow.Status, &configJSON,
			&webhookSecret, &webhookURL,
			&workflow.CreatedAt, &workflow.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan workflow: %w", err)
		}

		if len(configJSON) > 0 {
			if err := json.Unmarshal(configJSON, &workflow.Config); err != nil {
				return nil, fmt.Errorf("failed to unmarshal config: %w", err)
			}
		}

		workflows = append(workflows, workflow)
	}

	return workflows, nil
}
