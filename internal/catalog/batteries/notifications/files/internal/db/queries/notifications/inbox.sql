-- name: InsertNotification :exec
INSERT INTO notifications(workspace_id,user_id,event_id,kind,summary)
VALUES ($1,$2,$3,$4,$5)
ON CONFLICT (workspace_id,user_id,event_id,kind) DO NOTHING;

-- name: ListNotifications :many
SELECT id,kind,summary,created_at,read_at FROM notifications
WHERE workspace_id=$1 AND user_id=$2
AND (sqlc.arg(first_page)::boolean OR (created_at,id)<(sqlc.arg(before_time)::timestamptz,sqlc.arg(before_id)::uuid))
ORDER BY created_at DESC,id DESC LIMIT sqlc.arg(page_size)::int;

-- name: ReadNotification :one
UPDATE notifications SET read_at=coalesce(read_at,now())
WHERE workspace_id=$1 AND user_id=$2 AND id=$3 RETURNING read_at;
