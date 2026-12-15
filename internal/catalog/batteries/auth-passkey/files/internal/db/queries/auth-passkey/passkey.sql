-- name: ListPasskeys :many
SELECT id,name,created_at,used_at,credential FROM passkeys WHERE user_id=$1 ORDER BY created_at,id;
-- name: HasPasskey :one
SELECT EXISTS(SELECT FROM passkeys WHERE user_id=$1);
-- name: AddPasskey :one
INSERT INTO passkeys(user_id,credential_id,name,credential) VALUES($1,$2,$3,$4) ON CONFLICT(credential_id) DO NOTHING RETURNING id,created_at;
-- name: LockPasskey :one
SELECT p.id AS passkey,p.credential,sqlc.embed(u) FROM passkeys p JOIN users u ON u.id=p.user_id WHERE p.credential_id=$1 AND p.user_id=$2 FOR UPDATE OF p;
-- name: UsePasskey :exec
UPDATE passkeys SET credential=$2,used_at=now() WHERE id=$1;
-- name: DropPasskeys :exec
DELETE FROM passkeys WHERE user_id=$1;
-- name: RemovePasskey :execrows
DELETE FROM passkeys WHERE id=$1 AND user_id=$2;
