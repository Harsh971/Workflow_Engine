-- migrations/002_webhooks_schedules.up.sql

-- Add webhook_events table
CREATE TABLE IF NOT EXISTS webhook_events (
    id UUID PRIMARY KEY,
    workflow_id UUID NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
    event_type VARCHAR(100) NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}',
    signature VARCHAR(255),
    processed BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_webhook_events_workflow_id ON webhook_events(workflow_id);
CREATE INDEX idx_webhook_events_processed ON webhook_events(processed);
CREATE INDEX idx_webhook_events_created_at ON webhook_events(created_at DESC);

-- Add columns to workflows table for webhook secret
ALTER TABLE workflows ADD COLUMN IF NOT EXISTS webhook_secret VARCHAR(255);
ALTER TABLE workflows ADD COLUMN IF NOT EXISTS webhook_url VARCHAR(500);

-- Create index for webhook lookup
CREATE INDEX IF NOT EXISTS idx_workflows_webhook_url ON workflows(webhook_url);

COMMENT ON TABLE webhook_events IS 'Stores incoming webhook events from GitHub';
COMMENT ON COLUMN workflows.webhook_secret IS 'Secret for validating GitHub webhook signatures';
COMMENT ON COLUMN workflows.webhook_url IS 'Unique webhook URL for this workflow';
