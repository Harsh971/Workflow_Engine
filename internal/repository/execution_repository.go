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

type executionRepository struct {
	db *database.DB
}

func NewExecutionRepository(db *database.DB) domain.ExecutionRepository {
	return &executionRepository{db: db}
}

func (r *executionRepository) Create(ctx context.Context, execution *domain.Execution) error {
	query := `
		INSERT INTO executions (id, workflow_id, status, trigger_data, started_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	execution.ID = uuid.New()

	triggerDataJSON, err := json.Marshal(execution.TriggerData)
	if err != nil {
		return fmt.Errorf("failed to marshal trigger data: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query,
		execution.ID, execution.WorkflowID, execution.Status, triggerDataJSON,
		execution.StartedAt, execution.CreatedAt, execution.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create execution: %w", err)
	}

	return nil
}

func (r *executionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Execution, error) {
	query := `
		SELECT id, workflow_id, status, trigger_data, started_at, completed_at, error, created_at, updated_at
		FROM executions
		WHERE id = $1
	`

	var execution domain.Execution
	var triggerDataJSON []byte
	var completedAt sql.NullTime
	var errorMsg sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&execution.ID, &execution.WorkflowID, &execution.Status, &triggerDataJSON,
		&execution.StartedAt, &completedAt, &errorMsg,
		&execution.CreatedAt, &execution.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, pkgerrors.NewNotFoundError("execution not found")
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get execution: %w", err)
	}

	if len(triggerDataJSON) > 0 {
		if err := json.Unmarshal(triggerDataJSON, &execution.TriggerData); err != nil {
			return nil, fmt.Errorf("failed to unmarshal trigger data: %w", err)
		}
	}

	if completedAt.Valid {
		execution.CompletedAt = &completedAt.Time
	}

	if errorMsg.Valid {
		execution.Error = errorMsg.String
	}

	return &execution, nil
}

func (r *executionRepository) GetByWorkflowID(ctx context.Context, workflowID uuid.UUID, limit, offset int) ([]domain.Execution, error) {
	query := `
		SELECT id, workflow_id, status, trigger_data, started_at, completed_at, error, created_at, updated_at
		FROM executions
		WHERE workflow_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, workflowID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get executions: %w", err)
	}
	defer rows.Close()

	var executions []domain.Execution
	for rows.Next() {
		var execution domain.Execution
		var triggerDataJSON []byte
		var completedAt sql.NullTime
		var errorMsg sql.NullString

		err := rows.Scan(
			&execution.ID, &execution.WorkflowID, &execution.Status, &triggerDataJSON,
			&execution.StartedAt, &completedAt, &errorMsg,
			&execution.CreatedAt, &execution.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan execution: %w", err)
		}

		if len(triggerDataJSON) > 0 {
			if err := json.Unmarshal(triggerDataJSON, &execution.TriggerData); err != nil {
				return nil, fmt.Errorf("failed to unmarshal trigger data: %w", err)
			}
		}

		if completedAt.Valid {
			execution.CompletedAt = &completedAt.Time
		}

		if errorMsg.Valid {
			execution.Error = errorMsg.String
		}

		executions = append(executions, execution)
	}

	return executions, nil
}

func (r *executionRepository) Update(ctx context.Context, execution *domain.Execution) error {
	query := `
		UPDATE executions
		SET status = $1, completed_at = $2, error = $3, updated_at = $4
		WHERE id = $5
	`

	result, err := r.db.ExecContext(ctx, query,
		execution.Status, execution.CompletedAt, execution.Error,
		execution.UpdatedAt, execution.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update execution: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return pkgerrors.NewNotFoundError("execution not found")
	}

	return nil
}

func (r *executionRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.ExecutionStatus, errMsg string) error {
	query := `
		UPDATE executions
		SET status = $1, error = $2, updated_at = NOW()
		WHERE id = $3
	`

	result, err := r.db.ExecContext(ctx, query, status, errMsg, id)
	if err != nil {
		return fmt.Errorf("failed to update execution status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return pkgerrors.NewNotFoundError("execution not found")
	}

	return nil
}
