-- +goose Up
-- A registration stays pending, unable to sign in, until its mailed link is
-- opened. Accounts that exist already keep signing in.
ALTER TABLE password_credentials ADD COLUMN pending boolean NOT NULL DEFAULT false;
-- The networks an account recently signed in from: a flood of wrong passwords
-- from elsewhere does not stop these. client is a SHA-256 digest.
CREATE TABLE login_clients(user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE, client bytea NOT NULL, seen_at timestamptz NOT NULL DEFAULT now(), PRIMARY KEY(user_id, client));
-- digest stays null until the mail worker derives the link's token.
CREATE TABLE workspace_invitations(
 id uuid PRIMARY KEY DEFAULT uuidv7(),
 workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
 email text NOT NULL,
 role text NOT NULL CHECK(role IN ('owner','admin','member')),
 digest bytea UNIQUE,
 expires_at timestamptz NOT NULL,
 UNIQUE(workspace_id, email)
);
-- +goose Down
DROP TABLE workspace_invitations, login_clients;
ALTER TABLE password_credentials DROP COLUMN pending;
