-- +goose Up
CREATE EXTENSION IF NOT EXISTS vector;

-- +goose Down
-- Tables owned by other batteries may still use the extension; drop it by hand.
SELECT 1;
