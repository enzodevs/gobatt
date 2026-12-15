-- name: GetLogin :one
SELECT u.*,p.encoded,p.pending FROM users u JOIN password_credentials p ON p.user_id=u.id WHERE u.email=lower(sqlc.arg(email)::text);
-- name: ResetOwner :one
SELECT id,credential_epoch FROM users WHERE email=lower(sqlc.arg(email)::text);
-- name: HasPassword :one
SELECT EXISTS(SELECT FROM password_credentials p JOIN users u ON u.id=p.user_id WHERE p.user_id=$1 AND NOT p.pending AND u.email IS NOT NULL);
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
INSERT INTO users(email) VALUES(lower(sqlc.arg(email)::text)) ON CONFLICT(email) DO NOTHING RETURNING *;
-- name: LockAccount :one
SELECT u.id,u.credential_epoch,(COALESCE(p.pending,false) AND u.verified_at IS NULL)::boolean AS pending FROM users u LEFT JOIN password_credentials p ON p.user_id=u.id WHERE u.email=lower(sqlc.arg(email)::text) FOR UPDATE OF u;
-- name: SetPending :exec
UPDATE password_credentials SET pending=$2 WHERE user_id=$1;
-- name: AwaitsPassword :one
SELECT EXISTS(SELECT FROM password_credentials WHERE user_id=$1 AND pending);
-- name: RememberLoginClient :exec
INSERT INTO login_clients(user_id,client) VALUES($1,$2) ON CONFLICT(user_id,client) DO UPDATE SET seen_at=now();
-- name: KnownLoginClient :one
SELECT EXISTS(SELECT FROM login_clients c JOIN users u ON u.id=c.user_id WHERE u.email=lower(sqlc.arg(email)::text) AND c.client=sqlc.arg(client) AND c.seen_at>sqlc.arg(since)::timestamptz);
-- name: ForgetLoginClients :execrows
DELETE FROM login_clients WHERE seen_at<sqlc.arg(since)::timestamptz AND (user_id,client) IN (SELECT user_id,client FROM login_clients WHERE seen_at<sqlc.arg(since)::timestamptz LIMIT sqlc.arg(batch));
