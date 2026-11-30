-- +goose Up
CREATE TABLE identities(issuer text NOT NULL, subject text NOT NULL, user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE, PRIMARY KEY(issuer,subject));
CREATE TABLE oidc_flows(binding text NOT NULL,state text NOT NULL,nonce text NOT NULL,verifier text NOT NULL,expires timestamptz NOT NULL DEFAULT now()+interval '10 minutes',PRIMARY KEY(binding,state));
CREATE INDEX oidc_flows_expiry ON oidc_flows(expires);
-- +goose Down
DROP TABLE oidc_flows;
DROP TABLE identities;
