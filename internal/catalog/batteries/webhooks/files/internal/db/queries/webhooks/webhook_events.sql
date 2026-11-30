-- name: AcceptWebhooksEvent :execrows
INSERT INTO webhook_events(workspace_id,event_id,kind,payload) VALUES ($1,$2,$3,$4)
ON CONFLICT(workspace_id,event_id) DO NOTHING;
-- name: ProcessWebhooksEvent :execrows
UPDATE webhook_events SET processed_at=now() WHERE workspace_id=$1 AND event_id=$2 AND processed_at IS NULL;

-- name: LockWebhookEvent :one
SELECT * FROM webhook_events WHERE workspace_id=$1 AND event_id=$2 AND processed_at IS NULL FOR UPDATE;
