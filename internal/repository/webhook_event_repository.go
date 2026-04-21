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

type webhookEventRepository struct {
	db *database.DB
}

func NewWebhookEventRepository(db *database.DB) domain.WebhookEventRepository {
	return &webhookEventRepository{db: db}
}

func (r *webhookEventRepository) Create(ctx context.Context, event *domain.WebhookEvent) error {
	query := `
		INSERT INTO webhook_events (id, workflow_id, event_type, payload, signature, processed, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	event.ID = uuid.New()

	payloadJSON, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query,
		event.ID, event.WorkflowID, event.EventType, payloadJSON,
		event.Signature, event.Processed, event.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create webhook event: %w", err)
	}

	return nil
}

func (r *webhookEventRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.WebhookEvent, error) {
	query := `
		SELECT id, workflow_id, event_type, payload, signature, processed, created_at
		FROM webhook_events
		WHERE id = $1
	`

	var event domain.WebhookEvent
	var payloadJSON []byte
	var signature sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&event.ID, &event.WorkflowID, &event.EventType, &payloadJSON,
		&signature, &event.Processed, &event.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, pkgerrors.NewNotFoundError("webhook event not found")
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get webhook event: %w", err)
	}

	if len(payloadJSON) > 0 {
		if err := json.Unmarshal(payloadJSON, &event.Payload); err != nil {
			return nil, fmt.Errorf("failed to unmarshal payload: %w", err)
		}
	}

	if signature.Valid {
		event.Signature = signature.String
	}

	return &event, nil
}

func (r *webhookEventRepository) GetUnprocessedEvents(ctx context.Context, limit int) ([]domain.WebhookEvent, error) {
	query := `
		SELECT id, workflow_id, event_type, payload, signature, processed, created_at
		FROM webhook_events
		WHERE processed = FALSE
		ORDER BY created_at ASC
		LIMIT $1
	`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get unprocessed events: %w", err)
	}
	defer rows.Close()

	var events []domain.WebhookEvent
	for rows.Next() {
		var event domain.WebhookEvent
		var payloadJSON []byte
		var signature sql.NullString

		err := rows.Scan(
			&event.ID, &event.WorkflowID, &event.EventType, &payloadJSON,
			&signature, &event.Processed, &event.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan webhook event: %w", err)
		}

		if len(payloadJSON) > 0 {
			if err := json.Unmarshal(payloadJSON, &event.Payload); err != nil {
				return nil, fmt.Errorf("failed to unmarshal payload: %w", err)
			}
		}

		if signature.Valid {
			event.Signature = signature.String
		}

		events = append(events, event)
	}

	return events, nil
}

func (r *webhookEventRepository) MarkAsProcessed(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE webhook_events SET processed = TRUE WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to mark webhook event as processed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return pkgerrors.NewNotFoundError("webhook event not found")
	}

	return nil
}
