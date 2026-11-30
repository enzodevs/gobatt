-- +goose Up
CREATE TABLE identities(issuer text NOT NULL, subject text NOT NULL, user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE, PRIMARY KEY(issuer,subject));
-- +goose Down
DROP TABLE identities;
