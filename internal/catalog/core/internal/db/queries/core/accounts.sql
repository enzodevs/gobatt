-- name: CreateUser :one
INSERT INTO users(email) VALUES(lower(sqlc.arg(email))) RETURNING *;
-- name: GetUser :one
SELECT * FROM users WHERE id=$1;
-- name: CreateWorkspace :one
INSERT INTO workspaces(name) VALUES($1) RETURNING *;
-- name: AddMember :exec
INSERT INTO memberships(workspace_id,user_id) VALUES($1,$2);
-- name: ListWorkspaces :many
SELECT w.* FROM workspaces w JOIN memberships m ON w.id=m.workspace_id WHERE m.user_id=$1 ORDER BY w.id;
-- name: ResolveWorkspace :one
SELECT w.* FROM workspaces w JOIN memberships m ON w.id=m.workspace_id WHERE m.workspace_id=$1 AND m.user_id=$2;
-- name: VerifyUser :exec
UPDATE users SET verified_at=now() WHERE id=$1;
-- name: CreateSessionGrant :one
INSERT INTO session_grants(user_id,expiry) VALUES ($1,$2) RETURNING id;
-- name: RevokeSessionGrant :exec
DELETE FROM session_grants WHERE id=$1;
-- name: SessionUser :one
SELECT u.* FROM users u JOIN session_grants g ON g.user_id=u.id WHERE g.id=$1 AND g.user_id=$2 AND g.expiry>now();
