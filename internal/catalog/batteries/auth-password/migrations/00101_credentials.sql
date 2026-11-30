-- +goose Up
CREATE TABLE password_credentials(user_id uuid PRIMARY KEY REFERENCES users ON DELETE CASCADE, encoded text NOT NULL, verify_requested_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE email_tokens(digest bytea PRIMARY KEY, user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE, purpose text NOT NULL CHECK (purpose IN ('verify','reset')), expires_at timestamptz NOT NULL);
CREATE TABLE account_email_deliveries(user_id uuid REFERENCES users ON DELETE CASCADE,purpose text NOT NULL CHECK(purpose IN ('verify','reset')),job_id bigint NOT NULL,PRIMARY KEY(user_id,purpose));
-- +goose Down
DROP TABLE account_email_deliveries;
DROP TABLE email_tokens,password_credentials;
