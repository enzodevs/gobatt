-- +goose Up
ALTER TABLE notifications ADD COLUMN resource_id uuid;

-- +goose Down
ALTER TABLE notifications DROP COLUMN resource_id;
