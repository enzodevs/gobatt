-- +goose Up
-- Pre-0.2.2 projects already have these columns, constraint and index.
ALTER TABLE passages ADD COLUMN IF NOT EXISTS embedding halfvec(@@dimensions@@),
 ADD COLUMN IF NOT EXISTS embedding_model text CHECK((embedding IS NULL) = (embedding_model IS NULL));
CREATE INDEX IF NOT EXISTS passages_by_model ON passages(workspace_id, embedding_model);

-- +goose Down
ALTER TABLE passages DROP COLUMN embedding, DROP COLUMN embedding_model;
