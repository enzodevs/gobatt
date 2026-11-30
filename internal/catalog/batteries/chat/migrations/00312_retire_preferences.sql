-- +goose Up
-- Preserve existing application data when upgrading. Fresh installations leave no product tables.
CREATE TABLE legacy_workspace_instructions AS SELECT id AS workspace_id,instructions FROM workspaces WHERE instructions <> '';
ALTER TABLE workspaces DROP COLUMN instructions;
ALTER TABLE notes RENAME TO legacy_workspace_notes;
-- +goose StatementBegin
DO $$ BEGIN
  IF NOT EXISTS (SELECT FROM legacy_workspace_notes) THEN DROP TABLE legacy_workspace_notes; END IF;
  IF NOT EXISTS (SELECT FROM legacy_workspace_instructions) THEN DROP TABLE legacy_workspace_instructions; END IF;
END $$;
-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'workspace product data requires an application-owned forward migration'; END $$;
-- +goose StatementEnd
