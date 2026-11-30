-- +goose Up
ALTER TABLE documents ADD COLUMN uploaded_at timestamptz NOT NULL DEFAULT now();
-- +goose Down
ALTER TABLE documents DROP COLUMN uploaded_at;
