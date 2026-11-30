-- +goose Up
CREATE TABLE password_credentials(user_id uuid PRIMARY KEY REFERENCES users ON DELETE CASCADE, encoded text NOT NULL);
CREATE TABLE email_tokens(digest bytea PRIMARY KEY, user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE, purpose text NOT NULL CHECK (purpose IN ('verify','reset')), expires_at timestamptz NOT NULL);
-- +goose Down
DROP TABLE email_tokens,password_credentials;
