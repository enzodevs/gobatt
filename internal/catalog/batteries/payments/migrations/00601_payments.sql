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
-- +goose Down
DROP TABLE stripe_events;
