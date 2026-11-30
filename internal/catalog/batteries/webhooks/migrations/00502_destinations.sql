-- +goose Up
ALTER TABLE webhook_deliveries ADD COLUMN destination_key text NOT NULL DEFAULT 'default';
-- +goose Down
ALTER TABLE webhook_deliveries DROP COLUMN destination_key;
