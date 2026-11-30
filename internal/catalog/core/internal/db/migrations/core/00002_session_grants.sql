-- +goose Up
CREATE TABLE session_grants (
 id uuid PRIMARY KEY DEFAULT uuidv7(),
 user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 expiry timestamptz NOT NULL
);
CREATE INDEX session_grants_expiry ON session_grants(expiry);
-- +goose Down
DROP TABLE session_grants;
