-- +goose Up
-- An account is its id. An address is one way to reach its owner, and some
-- people have none: a student with an access code, a doorman with a badge.
ALTER TABLE users ALTER COLUMN email DROP NOT NULL;
UPDATE users SET email=NULL WHERE email='' OR email LIKE id||'.%@no-address.invalid';
ALTER TABLE users ADD CONSTRAINT users_email_not_empty CHECK(email<>'');

-- +goose Down
-- The previous version needs an address: give those who have none one that no
-- mail reaches and nobody could have taken. Up knows it by the account's id.
ALTER TABLE users DROP CONSTRAINT users_email_not_empty;
UPDATE users SET email=id||'.'||gen_random_uuid()||'@no-address.invalid' WHERE email IS NULL;
ALTER TABLE users ALTER COLUMN email SET NOT NULL;
