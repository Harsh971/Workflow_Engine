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

type workflowStepRepository struct {
	db *database.DB
}

func NewWorkflowStepRepository(db *database.DB) domain.WorkflowStepRepository {
	return &workflowStepRepository{db: db}
}

func (r *workflowStepRepository) Create(ctx context.Context, step *domain.WorkflowStep) error {
	query := `
		INSERT INTO workflow_steps (id, workflow_id, name, action_type, config, "order", created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	step.ID = uuid.New()

	configJSON, err := json.Marshal(step.Config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query,
		step.ID, step.WorkflowID, step.Name, step.ActionType,
		configJSON, step.Order, step.CreatedAt, step.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create workflow step: %w", err)
	}

	return nil
}

func (r *workflowStepRepository) GetByWorkflowID(ctx context.Context, workflowID uuid.UUID) ([]domain.WorkflowStep, error) {
	query := `
		SELECT id, workflow_id, name, action_type, config, "order", created_at, updated_at
		FROM workflow_steps
		WHERE workflow_id = $1
		ORDER BY "order" ASC
	`

	rows, err := r.db.QueryContext(ctx, query, workflowID)
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow steps: %w", err)
	}
	defer rows.Close()

	var steps []domain.WorkflowStep
	for rows.Next() {
		var step domain.WorkflowStep
		var configJSON []byte

		err := rows.Scan(
			&step.ID, &step.WorkflowID, &step.Name, &step.ActionType,
			&configJSON, &step.Order, &step.CreatedAt, &step.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan workflow step: %w", err)
		}

		if len(configJSON) > 0 {
			if err := json.Unmarshal(configJSON, &step.Config); err != nil {
				return nil, fmt.Errorf("failed to unmarshal config: %w", err)
			}
		}

		steps = append(steps, step)
	}

	return steps, nil
}

func (r *workflowStepRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.WorkflowStep, error) {
	query := `
		SELECT id, workflow_id, name, action_type, config, "order", created_at, updated_at
		FROM workflow_steps
		WHERE id = $1
	`

	var step domain.WorkflowStep
	var configJSON []byte

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&step.ID, &step.WorkflowID, &step.Name, &step.ActionType,
		&configJSON, &step.Order, &step.CreatedAt, &step.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, pkgerrors.NewNotFoundError("workflow step not found")
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get workflow step: %w", err)
	}

	if len(configJSON) > 0 {
		if err := json.Unmarshal(configJSON, &step.Config); err != nil {
			return nil, fmt.Errorf("failed to unmarshal config: %w", err)
		}
	}

	return &step, nil
}

func (r *workflowStepRepository) Update(ctx context.Context, step *domain.WorkflowStep) error {
	query := `
		UPDATE workflow_steps
		SET name = $1, action_type = $2, config = $3, "order" = $4, updated_at = $5
		WHERE id = $6
	`

	configJSON, err := json.Marshal(step.Config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	result, err := r.db.ExecContext(ctx, query,
		step.Name, step.ActionType, configJSON, step.Order, step.UpdatedAt, step.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update workflow step: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return pkgerrors.NewNotFoundError("workflow step not found")
	}

	return nil
}

func (r *workflowStepRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM workflow_steps WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete workflow step: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return pkgerrors.NewNotFoundError("workflow step not found")
	}

	return nil
}

func (r *workflowStepRepository) DeleteByWorkflowID(ctx context.Context, workflowID uuid.UUID) error {
	query := `DELETE FROM workflow_steps WHERE workflow_id = $1`

	_, err := r.db.ExecContext(ctx, query, workflowID)
	if err != nil {
		return fmt.Errorf("failed to delete workflow steps: %w", err)
	}

	return nil
}

func (r *workflowStepRepository) BulkCreate(ctx context.Context, steps []domain.WorkflowStep) error {
	if len(steps) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	query := `
		INSERT INTO workflow_steps (id, workflow_id, name, action_type, config, "order", created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	stmt, err := tx.PrepareContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, step := range steps {
		configJSON, err := json.Marshal(step.Config)
		if err != nil {
			return fmt.Errorf("failed to marshal config: %w", err)
		}

		_, err = stmt.ExecContext(ctx,
			step.ID, step.WorkflowID, step.Name, step.ActionType,
			configJSON, step.Order, step.CreatedAt, step.UpdatedAt,
		)

		if err != nil {
			return fmt.Errorf("failed to insert workflow step: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
