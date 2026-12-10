-- +goose Up
ALTER TABLE stripe_intent_operations
 ADD COLUMN attempt integer NOT NULL DEFAULT 0,
 ADD COLUMN failure text;
CREATE TABLE stripe_refund_operations (
 workspace_id uuid NOT NULL REFERENCES workspaces,
 operation_id uuid NOT NULL,
 payment_id uuid NOT NULL,
 idempotency_key uuid NOT NULL DEFAULT uuidv7() UNIQUE,
 attempt integer NOT NULL DEFAULT 0,
 amount bigint NOT NULL CHECK(amount>=0),
 status text NOT NULL DEFAULT 'queued' CHECK(status IN ('queued','pending','succeeded','failed')),
 refunded bigint NOT NULL DEFAULT 0,
 failure text,
 refund_id text,
 first_attempt timestamptz,
 PRIMARY KEY(workspace_id,operation_id),
 FOREIGN KEY(workspace_id,payment_id) REFERENCES stripe_intent_operations(workspace_id,operation_id)
);
CREATE INDEX stripe_refund_payment ON stripe_refund_operations(workspace_id,payment_id);
COMMENT ON COLUMN stripe_refund_operations.amount IS 'Requested amount; 0 refunds whatever is left of the payment.';
COMMENT ON COLUMN stripe_refund_operations.refunded IS 'Amount Stripe reported for this refund; 0 until it reports one.';

-- +goose Down
DROP TABLE stripe_refund_operations;
ALTER TABLE stripe_intent_operations DROP COLUMN attempt, DROP COLUMN failure;
