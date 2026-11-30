-- +goose Up
ALTER TABLE conversations ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now(), ADD COLUMN deleted boolean NOT NULL DEFAULT false;
ALTER TABLE messages ADD COLUMN replaced boolean NOT NULL DEFAULT false;
ALTER TABLE workspaces ADD COLUMN instructions text NOT NULL DEFAULT '';
-- +goose Down
ALTER TABLE workspaces DROP COLUMN instructions;
ALTER TABLE messages DROP COLUMN replaced;
ALTER TABLE conversations DROP COLUMN deleted, DROP COLUMN updated_at;
