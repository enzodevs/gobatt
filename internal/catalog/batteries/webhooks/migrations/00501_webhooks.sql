-- +goose Up
CREATE TABLE webhook_events (
 workspace_id uuid NOT NULL REFERENCES workspaces(id),
 event_id text NOT NULL,
 kind text NOT NULL,
 payload bytea NOT NULL,
 received_at timestamptz NOT NULL DEFAULT now(),
 processed_at timestamptz,
 PRIMARY KEY (workspace_id, event_id)
);
CREATE TABLE webhook_deliveries (
 id uuid PRIMARY KEY DEFAULT uuidv7(),
 workspace_id uuid NOT NULL REFERENCES workspaces(id),
 payload bytea NOT NULL,
 destination_id bytea NOT NULL CHECK(octet_length(destination_id)=32),
 attempts integer NOT NULL DEFAULT 0,
 delivered_at timestamptz
);
-- +goose Down
DROP TABLE webhook_deliveries;
DROP TABLE webhook_events;
