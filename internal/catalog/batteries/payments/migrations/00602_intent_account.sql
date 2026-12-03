-- +goose Up
ALTER TABLE stripe_intent_operations ADD COLUMN stripe_account text NOT NULL DEFAULT '';
CREATE UNIQUE INDEX stripe_intent_provider_id ON stripe_intent_operations(stripe_account,intent_id);
-- +goose Down
DROP INDEX stripe_intent_provider_id;
ALTER TABLE stripe_intent_operations DROP COLUMN stripe_account;
