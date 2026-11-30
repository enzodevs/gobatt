-- +goose Up
ALTER TABLE conversations ALTER COLUMN id SET DEFAULT uuidv7();
-- +goose Down
ALTER TABLE conversations ALTER COLUMN id SET DEFAULT gen_random_uuid();
