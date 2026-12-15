-- +goose Up
-- login: sign in. prove: show again who is there. address: the account's new
-- address. moved: no code, only a notice to the old address. A code works for
-- the purpose and the user it was asked for.
ALTER TABLE login_codes
 ADD COLUMN purpose text NOT NULL DEFAULT 'login' CHECK(purpose IN ('login','prove','address','moved')),
 ADD COLUMN user_id uuid REFERENCES users ON DELETE CASCADE,
 ADD CONSTRAINT login_codes_owner CHECK((purpose='login')=(user_id IS NULL));
CREATE INDEX login_codes_user ON login_codes(user_id) WHERE user_id IS NOT NULL;
-- +goose Down
DELETE FROM login_codes WHERE purpose<>'login';
DROP INDEX login_codes_user;
ALTER TABLE login_codes DROP CONSTRAINT login_codes_owner, DROP COLUMN user_id, DROP COLUMN purpose;
