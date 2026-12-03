-- +goose Up
ALTER TABLE webhook_deliveries ADD COLUMN occurrence_key text, ADD UNIQUE(workspace_id, occurrence_key);
-- +goose Down
ALTER TABLE webhook_deliveries DROP COLUMN occurrence_key;
