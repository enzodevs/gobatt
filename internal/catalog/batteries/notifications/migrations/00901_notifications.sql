-- +goose Up
CREATE TABLE notifications (
 id uuid PRIMARY KEY DEFAULT uuidv7(),
 workspace_id uuid NOT NULL,
 user_id uuid NOT NULL,
 event_id uuid NOT NULL,
 kind text NOT NULL CHECK (kind <> ''),
 summary text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(),
 read_at timestamptz,
 FOREIGN KEY (workspace_id,user_id) REFERENCES memberships(workspace_id,user_id) ON DELETE CASCADE,
 UNIQUE (workspace_id,user_id,event_id,kind)
);
CREATE INDEX notifications_page ON notifications(workspace_id,user_id,created_at DESC,id DESC);
-- +goose Down
DROP TABLE notifications;
