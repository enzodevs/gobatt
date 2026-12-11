-- +goose Up
-- pending: registered while options.RequireVerifiedEmail was on, and unable to
-- sign in until the mailed link is opened. Existing accounts are not.
ALTER TABLE password_credentials ADD COLUMN pending boolean NOT NULL DEFAULT false;
-- The networks an account recently signed in from: a flood of wrong passwords
-- from elsewhere does not stop these. client is a SHA-256 digest.
CREATE TABLE login_clients(user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE, client bytea NOT NULL, seen_at timestamptz NOT NULL DEFAULT now(), PRIMARY KEY(user_id, client));
-- +goose Down
DROP TABLE login_clients;
ALTER TABLE password_credentials DROP COLUMN pending;
