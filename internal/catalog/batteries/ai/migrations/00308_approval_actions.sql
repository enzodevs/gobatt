-- +goose Up
ALTER TABLE approvals ADD COLUMN tool_name text NOT NULL DEFAULT 'saveNote';
ALTER TABLE approvals ALTER COLUMN input TYPE jsonb USING jsonb_build_object('text',input);
ALTER TABLE approvals ALTER COLUMN tool_name DROP DEFAULT, ADD CHECK(tool_name <> '' AND jsonb_typeof(input)='object');
-- +goose Down
DO $$ BEGIN RAISE EXCEPTION 'typed actions require a forward repair'; END $$;
