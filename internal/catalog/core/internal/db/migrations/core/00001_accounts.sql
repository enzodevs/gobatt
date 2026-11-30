-- +goose Up
CREATE TABLE users (id uuid PRIMARY KEY DEFAULT uuidv7(), email text NOT NULL UNIQUE, verified_at timestamptz, credential_epoch bigint NOT NULL DEFAULT 0);
CREATE TABLE sessions(token text PRIMARY KEY, data bytea NOT NULL, expiry timestamptz NOT NULL);
CREATE INDEX sessions_expiry ON sessions(expiry);
CREATE TABLE workspaces(id uuid PRIMARY KEY DEFAULT uuidv7(), name text NOT NULL);
CREATE TABLE memberships(workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,PRIMARY KEY(workspace_id,user_id));
CREATE INDEX memberships_user ON memberships(user_id);
CREATE TABLE session_grants (
 id uuid PRIMARY KEY DEFAULT uuidv7(),
 user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 expiry timestamptz NOT NULL
);
CREATE INDEX session_grants_expiry ON session_grants(expiry);

-- +goose Down
DROP TABLE session_grants, memberships, workspaces, sessions, users;
