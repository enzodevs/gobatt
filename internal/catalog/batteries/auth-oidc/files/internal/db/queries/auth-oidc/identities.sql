-- name: IdentityUser :one
SELECT user_id FROM identities WHERE issuer=$1 AND subject=$2;
-- name: IdentityEmailUser :one
SELECT id FROM users WHERE email=$1 FOR UPDATE;
-- name: HasIdentity :one
SELECT EXISTS(SELECT FROM identities WHERE user_id=$1 AND issuer=$2);
-- name: AttachIdentity :execrows
-- Nothing changes when the identity opens another account.
INSERT INTO identities(issuer,subject,user_id,email) VALUES($1,$2,$3,$4) ON CONFLICT(issuer,subject) DO UPDATE SET email=excluded.email WHERE identities.user_id=excluded.user_id;
-- name: RefreshIdentity :execrows
UPDATE identities SET email=$4 WHERE issuer=$1 AND subject=$2 AND user_id=$3;
-- name: ListIdentities :many
SELECT id,issuer,email,created_at FROM identities WHERE user_id=$1 ORDER BY created_at,id;
-- name: RemoveIdentity :execrows
DELETE FROM identities WHERE id=$1 AND user_id=$2;
-- name: DropStrangeIdentities :exec
-- Whoever got into the account may have connected their own. One with the account's address is its owner's.
DELETE FROM identities i USING users u WHERE u.id=i.user_id AND i.user_id=$1 AND i.email IS DISTINCT FROM u.email;
