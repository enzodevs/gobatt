-- name: CreateConversation :one
INSERT INTO conversations(workspace_id,title) VALUES($1,$2) RETURNING *;
-- name: GetConversation :one
SELECT * FROM conversations WHERE workspace_id=$1 AND id=$2 AND NOT deleted;
-- name: ListConversations :many
SELECT * FROM conversations WHERE workspace_id=$1 AND NOT deleted ORDER BY updated_at DESC,id;
-- name: History :many
SELECT * FROM messages WHERE workspace_id=$1 AND conversation_id=$2 AND NOT replaced ORDER BY seq;
-- name: DisplayPage :many
SELECT * FROM (SELECT id,role,parts,seq FROM messages WHERE workspace_id=$1 AND conversation_id=$2 AND NOT replaced ORDER BY seq DESC LIMIT 50 OFFSET sqlc.arg(page_offset)::int) page ORDER BY seq;
-- name: AppendMessage :exec
INSERT INTO messages(id,workspace_id,conversation_id,role,parts,model_messages,turn_id) VALUES($1,$2,$3,$4,$5,$6,sqlc.arg(turn_id)::uuid);
-- name: BeginTurn :exec
INSERT INTO turns(id,workspace_id,conversation_id,user_id,model,submission,state) VALUES($1,$2,$3,$4,$5,sqlc.arg(submission)::text,'running');
-- name: FinishTurn :exec
UPDATE turns SET incomplete=$3, usage=$4,state=$5 WHERE workspace_id=$1 AND id=$2 AND state='running';
-- name: RequireApproval :exec
INSERT INTO approvals(id,workspace_id,conversation_id,user_id,tool_call_id,input,message_id,model_ref,tool_name) VALUES($1,$2,$3,$4,$5,$6,sqlc.arg(message_id)::uuid,sqlc.arg(model_ref)::text,sqlc.arg(tool_name)::text);
-- name: Decide :one
UPDATE approvals SET approved=sqlc.arg(decision)::boolean WHERE workspace_id=$1 AND user_id=$2 AND conversation_id=$3 AND id=$4 AND tool_call_id=$5 AND approved IS NULL RETURNING tool_name,input,coalesce(message_id,'00000000-0000-0000-0000-000000000000'::uuid)::uuid AS message_id,model_ref;
-- name: LockDecisionMember :one
SELECT user_id FROM memberships WHERE workspace_id=$1 AND user_id=$2 FOR SHARE;
-- name: LockAssistant :one
SELECT parts,model_messages FROM messages WHERE workspace_id=$1 AND conversation_id=$2 AND id=$3 AND role='assistant' FOR UPDATE;
-- name: UpdateAssistant :exec
UPDATE messages SET parts=$4,model_messages=$5 WHERE workspace_id=$1 AND conversation_id=$2 AND id=$3 AND role='assistant';
-- name: SaveNote :exec
INSERT INTO notes(id,workspace_id,body) VALUES($1,$2,$3);
