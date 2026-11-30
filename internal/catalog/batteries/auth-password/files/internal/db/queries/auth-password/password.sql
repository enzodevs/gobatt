-- name: GetLogin :one
SELECT u.*,p.encoded FROM users u JOIN password_credentials p ON p.user_id=u.id WHERE u.email=lower(sqlc.arg(email));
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
