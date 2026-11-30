-- +goose Up
CREATE TABLE stripe_events (
 workspace_id uuid NOT NULL REFERENCES workspaces(id),
 event_id text NOT NULL,
 kind text NOT NULL,
 payload bytea NOT NULL,
 received_at timestamptz NOT NULL DEFAULT now(),
 processed_at timestamptz,
 PRIMARY KEY (workspace_id, event_id)
);
CREATE TABLE stripe_intent_operations (
 workspace_id uuid NOT NULL REFERENCES workspaces,
 operation_id uuid NOT NULL,
 idempotency_key uuid NOT NULL DEFAULT uuidv7() UNIQUE,
 amount bigint NOT NULL CHECK(amount>0),
 currency text NOT NULL CHECK(currency ~ '^[a-z]{3}$'),
 first_attempt timestamptz,
 intent_id text,
 PRIMARY KEY(workspace_id,operation_id)
);

-- +goose Down
DROP TABLE stripe_intent_operations, stripe_events;
