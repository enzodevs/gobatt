-- +goose Up
ALTER TABLE documents ADD COLUMN page_count integer NOT NULL DEFAULT 0 CHECK(page_count>=0);
-- +goose Down
ALTER TABLE documents DROP COLUMN page_count;
