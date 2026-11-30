-- +goose Up
ALTER TABLE approvals ADD COLUMN message_id uuid NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000', ADD COLUMN model_ref text NOT NULL DEFAULT '';
-- +goose Down
ALTER TABLE approvals DROP COLUMN message_id, DROP COLUMN model_ref;
