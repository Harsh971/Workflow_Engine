package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/enterprise/workflow-engine/internal/domain"
	"github.com/enterprise/workflow-engine/internal/infrastructure/database"
)

type executionLogRepository struct {
	db *database.DB
}

func NewExecutionLogRepository(db *database.DB) domain.ExecutionLogRepository {
	return &executionLogRepository{db: db}
}

func (r *executionLogRepository) Create(ctx context.Context, log *domain.ExecutionLog) error {
	query := `
		INSERT INTO execution_logs 
		(id, execution_id, step_id, step_name, status, input, output, error, retry_count, started_at, completed_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`

	log.ID = uuid.New()

	inputJSON, err := json.Marshal(log.Input)
	if err != nil {
		return fmt.Errorf("failed to marshal input: %w", err)
	}

	outputJSON, err := json.Marshal(log.Output)
	if err != nil {
		return fmt.Errorf("failed to marshal output: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query,
		log.ID, log.ExecutionID, log.StepID, log.StepName, log.Status,
		inputJSON, outputJSON, log.Error, log.RetryCount,
		log.StartedAt, log.CompletedAt, log.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create execution log: %w", err)
	}

	return nil
}

func (r *executionLogRepository) GetByExecutionID(ctx context.Context, executionID uuid.UUID) ([]domain.ExecutionLog, error) {
	query := `
		SELECT id, execution_id, step_id, step_name, status, input, output, error, retry_count, started_at, completed_at, created_at
		FROM execution_logs
		WHERE execution_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, executionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get execution logs: %w", err)
	}
	defer rows.Close()

	var logs []domain.ExecutionLog
	for rows.Next() {
		var log domain.ExecutionLog
		var inputJSON, outputJSON []byte
		var errorMsg sql.NullString
		var completedAt sql.NullTime

		err := rows.Scan(
			&log.ID, &log.ExecutionID, &log.StepID, &log.StepName, &log.Status,
			&inputJSON, &outputJSON, &errorMsg, &log.RetryCount,
			&log.StartedAt, &completedAt, &log.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan execution log: %w", err)
		}

		if len(inputJSON) > 0 {
			if err := json.Unmarshal(inputJSON, &log.Input); err != nil {
				return nil, fmt.Errorf("failed to unmarshal input: %w", err)
			}
		}

		if len(outputJSON) > 0 {
			if err := json.Unmarshal(outputJSON, &log.Output); err != nil {
				return nil, fmt.Errorf("failed to unmarshal output: %w", err)
			}
		}

		if errorMsg.Valid {
			log.Error = errorMsg.String
		}

		if completedAt.Valid {
			log.CompletedAt = &completedAt.Time
		}

		logs = append(logs, log)
	}

	return logs, nil
}

func (r *executionLogRepository) Update(ctx context.Context, log *domain.ExecutionLog) error {
	query := `
		UPDATE execution_logs
		SET status = $1, output = $2, error = $3, retry_count = $4, completed_at = $5
		WHERE id = $6
	`

	outputJSON, err := json.Marshal(log.Output)
	if err != nil {
		return fmt.Errorf("failed to marshal output: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query,
		log.Status, outputJSON, log.Error, log.RetryCount,
		log.CompletedAt, log.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update execution log: %w", err)
	}

	return nil
}
