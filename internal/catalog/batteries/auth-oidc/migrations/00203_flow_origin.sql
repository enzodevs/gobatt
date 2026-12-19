-- +goose Up
-- origin is the verified host a flow began at, when it is not PUBLIC_URL's; the callback returns there.
ALTER TABLE oidc_flows ADD COLUMN origin text NOT NULL DEFAULT '';
CREATE INDEX oidc_flows_state ON oidc_flows(state);
-- +goose Down
DROP INDEX oidc_flows_state;
ALTER TABLE oidc_flows DROP COLUMN origin;
