-- name: InsertNotification :exec
INSERT INTO notifications(workspace_id,user_id,event_id,kind,summary,resource_id)
VALUES ($1,$2,$3,$4,$5,$6)
ON CONFLICT (workspace_id,user_id,event_id,kind) DO NOTHING;

-- name: ListNotifications :many
SELECT id,kind,summary,created_at,read_at,resource_id FROM notifications
WHERE workspace_id=$1 AND user_id=$2
AND (sqlc.arg(first_page)::boolean OR (created_at,id)<(sqlc.arg(before_time)::timestamptz,sqlc.arg(before_id)::uuid))
ORDER BY created_at DESC,id DESC LIMIT sqlc.arg(page_size)::int;

-- name: CountUnread :one
SELECT count(*) FROM notifications WHERE workspace_id=$1 AND user_id=$2 AND read_at IS NULL;

-- name: ReadNotification :one
UPDATE notifications SET read_at=coalesce(read_at,now())
WHERE workspace_id=$1 AND user_id=$2 AND id=$3 RETURNING read_at;
