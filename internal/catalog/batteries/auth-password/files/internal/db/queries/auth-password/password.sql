-- name: GetLogin :one
SELECT u.*,p.encoded,p.pending FROM users u JOIN password_credentials p ON p.user_id=u.id WHERE u.email=lower(sqlc.arg(email));
-- name: SetPassword :exec
INSERT INTO password_credentials(user_id,encoded) VALUES($1,$2) ON CONFLICT(user_id) DO UPDATE SET encoded=excluded.encoded;
-- name: IssueToken :exec
INSERT INTO email_tokens(digest,user_id,purpose,expires_at) VALUES($1,$2,$3,$4);
-- name: LockGrantOwner :one
SELECT u.id FROM users u JOIN email_tokens t ON u.id=t.user_id WHERE t.digest=$1 AND t.purpose=$2 AND t.expires_at>now() FOR UPDATE OF u;
-- name: LockUser :one
SELECT * FROM users WHERE id=$1 FOR UPDATE;
-- name: RevokeGrants :exec
DELETE FROM email_tokens WHERE user_id=$1 AND purpose=$2;
-- name: ConsumeToken :one
DELETE FROM email_tokens WHERE digest=$1 AND purpose=$2 AND expires_at>now() RETURNING user_id;
-- name: InvalidateSessions :exec
UPDATE users SET credential_epoch=credential_epoch+1 WHERE id=$1;
-- name: RegisterUser :one
INSERT INTO users(email) VALUES(lower(sqlc.arg(email))) ON CONFLICT(email) DO NOTHING RETURNING *;
-- name: LockAccount :one
SELECT u.id,u.credential_epoch,COALESCE(p.pending,false)::boolean AS pending FROM users u LEFT JOIN password_credentials p ON p.user_id=u.id WHERE u.email=lower(sqlc.arg(email)) FOR UPDATE OF u;
-- name: SetPending :exec
UPDATE password_credentials SET pending=$2 WHERE user_id=$1;
-- name: RememberLoginClient :exec
WITH stale AS (DELETE FROM login_clients l WHERE l.user_id=$1 AND l.client<>$2 AND l.seen_at<now()-interval '30 days')
INSERT INTO login_clients(user_id,client) VALUES($1,$2) ON CONFLICT(user_id,client) DO UPDATE SET seen_at=now();
-- name: KnownLoginClient :one
SELECT EXISTS(SELECT FROM login_clients c JOIN users u ON u.id=c.user_id WHERE u.email=lower(sqlc.arg(email)) AND c.client=sqlc.arg(client) AND c.seen_at>now()-interval '30 days');
-- name: PruneInvitations :exec
DELETE FROM workspace_invitations WHERE workspace_id=$1 AND expires_at<=now();
-- name: InvitationTo :one
SELECT role FROM workspace_invitations WHERE workspace_id=$1 AND email=lower(sqlc.arg(email)) FOR UPDATE;
-- name: MemberEmail :one
SELECT EXISTS(SELECT FROM memberships m JOIN users u ON u.id=m.user_id WHERE m.workspace_id=$1 AND u.email=lower(sqlc.arg(email)));
-- name: SaveInvitation :one
INSERT INTO workspace_invitations(workspace_id,email,role,expires_at) VALUES($1,lower(sqlc.arg(email)),$2,now()+interval '7 days')
ON CONFLICT(workspace_id,email) DO UPDATE SET role=excluded.role,expires_at=excluded.expires_at RETURNING *;
-- name: ListInvitations :many
SELECT * FROM workspace_invitations WHERE workspace_id=$1 AND expires_at>now() ORDER BY email;
-- name: InvitationRole :one
SELECT role FROM workspace_invitations WHERE workspace_id=$1 AND id=$2 FOR UPDATE;
-- name: RevokeInvitation :exec
DELETE FROM workspace_invitations WHERE workspace_id=$1 AND id=$2;
-- name: ArmInvitation :one
UPDATE workspace_invitations i SET digest=$2 FROM workspaces w WHERE i.id=$1 AND i.expires_at>now() AND w.id=i.workspace_id RETURNING i.email,w.name AS workspace;
-- name: OpenInvitation :one
-- account is null for a pending account too: the link proves the address better.
SELECT i.id,i.email,i.role,w.name AS workspace,u.id AS account FROM workspace_invitations i JOIN workspaces w ON w.id=i.workspace_id LEFT JOIN users u ON u.email=i.email AND NOT EXISTS(SELECT FROM password_credentials p WHERE p.user_id=u.id AND p.pending) WHERE i.digest=$1 AND i.expires_at>now();
-- name: ConsumeInvitation :one
DELETE FROM workspace_invitations WHERE id=$1 AND digest=$2 AND expires_at>now() RETURNING workspace_id,role;
-- name: JoinWorkspace :exec
INSERT INTO memberships(workspace_id,user_id,role) VALUES($1,$2,$3) ON CONFLICT(workspace_id,user_id) DO NOTHING;
