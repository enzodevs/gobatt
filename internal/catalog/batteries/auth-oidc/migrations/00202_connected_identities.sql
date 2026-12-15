-- +goose Up
-- email is the address the provider vouched for at the last sign-in; NULL until then.
ALTER TABLE identities ADD COLUMN id uuid NOT NULL DEFAULT uuidv7() UNIQUE, ADD COLUMN email text, ADD COLUMN created_at timestamptz NOT NULL DEFAULT now();
CREATE INDEX identities_user ON identities(user_id);
-- A flow started before this migration is worth ten minutes: drop it.
DELETE FROM oidc_flows;
ALTER TABLE oidc_flows
 ADD COLUMN provider text NOT NULL,
 ADD COLUMN purpose text NOT NULL CHECK(purpose IN ('sign_in','connect','prove','native')),
 ADD COLUMN next text NOT NULL,
 ADD COLUMN user_id uuid REFERENCES users ON DELETE CASCADE;
-- +goose Down
ALTER TABLE oidc_flows DROP COLUMN user_id, DROP COLUMN next, DROP COLUMN purpose, DROP COLUMN provider;
DROP INDEX identities_user;
ALTER TABLE identities DROP COLUMN created_at, DROP COLUMN email, DROP COLUMN id;
