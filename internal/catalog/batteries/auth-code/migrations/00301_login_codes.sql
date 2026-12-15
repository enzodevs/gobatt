-- +goose Up
-- One row per request for a sign-in mail. The code and the link are derived
-- from id under ACCOUNT_EMAIL_KEY, so neither is stored here or in a job.
CREATE TABLE login_codes(id uuid PRIMARY KEY, email text NOT NULL, attempts integer NOT NULL DEFAULT 0, expires_at timestamptz NOT NULL);
CREATE INDEX login_codes_email ON login_codes(email);
CREATE INDEX login_codes_expiry ON login_codes(expires_at);
-- +goose Down
DROP TABLE login_codes;
