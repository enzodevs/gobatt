-- name: RequestLoginCode :exec
INSERT INTO login_codes(id,email,expires_at,purpose,user_id) VALUES($1,$2,$3,$4,$5);
-- name: PendingLoginCode :one
SELECT email,purpose FROM login_codes WHERE id=$1 AND expires_at>now();
-- name: TryLoginCode :one
UPDATE login_codes SET attempts=attempts+1 WHERE id=$1 AND purpose=$2 AND user_id IS NOT DISTINCT FROM $3 AND expires_at>now() AND attempts<sqlc.arg(allowed)::integer RETURNING email;
-- name: SpendLoginCode :one
DELETE FROM login_codes WHERE id=$1 AND purpose=$2 AND expires_at>now() RETURNING email;
-- name: DropLoginCodes :exec
DELETE FROM login_codes WHERE email=$1 AND purpose='login';
-- name: ForgetLoginCodes :exec
DELETE FROM login_codes WHERE expires_at<now();
-- name: LoginCodeUser :one
SELECT * FROM users WHERE email=sqlc.arg(email)::text;
-- name: OpenLoginCodeAccount :one
INSERT INTO users(email) VALUES(sqlc.arg(email)::text) ON CONFLICT(email) DO NOTHING RETURNING *;
