-- name: RenameChat :execrows
UPDATE conversations SET title=$3 WHERE workspace_id=$1 AND id=$2 AND NOT deleted;
-- name: DeleteChat :execrows
UPDATE conversations c SET deleted=true WHERE c.workspace_id=$1 AND c.id=$2 AND NOT c.deleted AND NOT EXISTS (SELECT FROM turns t WHERE t.workspace_id=c.workspace_id AND t.conversation_id=c.id AND state IN ('running','pending'));
-- name: SetInstructions :exec
UPDATE workspaces SET instructions=$2 WHERE id=$1;
-- name: Memories :many
SELECT id,body FROM notes WHERE workspace_id=$1 ORDER BY id;
-- name: Forget :execrows
DELETE FROM notes WHERE workspace_id=$1 AND id=$2;
-- name: DailyUsage :many
SELECT to_char(t.started_at AT TIME ZONE 'UTC','YYYY-MM-DD')::text AS day,t.model,count(DISTINCT t.id)::bigint AS turns, coalesce(sum((step->>'inputTokens')::bigint),0)::bigint AS input_tokens, coalesce(sum((step->>'outputTokens')::bigint),0)::bigint AS output_tokens FROM turns t LEFT JOIN LATERAL jsonb_array_elements(CASE WHEN jsonb_typeof(t.usage)='array' THEN t.usage ELSE '[]'::jsonb END) step ON true WHERE workspace_id=$1 GROUP BY day,t.model ORDER BY day DESC,t.model;
