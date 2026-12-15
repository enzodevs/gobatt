-- +goose Up
-- credential is go-webauthn's record: the public key, its flags and the
-- signature counter. It holds no secret.
CREATE TABLE passkeys(id uuid PRIMARY KEY DEFAULT uuidv7(), user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE, credential_id bytea NOT NULL UNIQUE, name text NOT NULL, credential jsonb NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), used_at timestamptz);
CREATE INDEX passkeys_user ON passkeys(user_id);
-- +goose Down
DROP TABLE passkeys;
