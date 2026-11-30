-- +goose Up
CREATE EXTENSION IF NOT EXISTS vector;

-- +goose Down
-- Extension may be shared by other schemas; do not drop it.
SELECT 1;
