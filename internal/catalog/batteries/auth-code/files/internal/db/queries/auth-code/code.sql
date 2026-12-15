-- name: RequestLoginCode :exec
INSERT INTO login_codes(id,email,expires_at) VALUES($1,$2,$3);
-- name: PendingLoginCode :one
SELECT email FROM login_codes WHERE id=$1 AND expires_at>now();
-- name: TryLoginCode :one
UPDATE login_codes SET attempts=attempts+1 WHERE id=$1 AND expires_at>now() AND attempts<sqlc.arg(allowed)::integer RETURNING email;
-- name: SpendLoginCode :one
DELETE FROM login_codes WHERE id=$1 AND expires_at>now() RETURNING email;
-- name: DropLoginCodes :exec
DELETE FROM login_codes WHERE email=$1;
-- name: ForgetLoginCodes :exec
DELETE FROM login_codes WHERE expires_at<now();
-- name: LoginCodeUser :one
SELECT * FROM users WHERE email=$1;
-- name: OpenLoginCodeAccount :one
INSERT INTO users(email) VALUES($1) ON CONFLICT(email) DO NOTHING RETURNING *;
