-- migrations/002_webhooks_schedules.down.sql

-- Remove indexes
DROP INDEX IF EXISTS idx_workflows_webhook_url;
DROP INDEX IF EXISTS idx_webhook_events_created_at;
DROP INDEX IF EXISTS idx_webhook_events_processed;
DROP INDEX IF EXISTS idx_webhook_events_workflow_id;

-- Remove columns
ALTER TABLE workflows DROP COLUMN IF EXISTS webhook_url;
ALTER TABLE workflows DROP COLUMN IF EXISTS webhook_secret;

-- Remove table
DROP TABLE IF EXISTS webhook_events CASCADE;