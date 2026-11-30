-- +goose Up
ALTER TABLE documents DROP CONSTRAINT documents_status_check, ADD CHECK(status IN ('pending','retrying','ready','failed')), ADD COLUMN claim uuid, ADD COLUMN lease_until timestamptz;
CREATE TABLE blob_reservations(workspace_id uuid NOT NULL,key text PRIMARY KEY,charge bigint NOT NULL CHECK(charge>=0),expires timestamptz NOT NULL);
CREATE INDEX reservations_by_workspace ON blob_reservations(workspace_id);
-- Charge legacy objects conservatively until removed (the original upload cap).
INSERT INTO blob_reservations SELECT workspace_id,blob_key,10485760,'infinity' FROM documents;
-- +goose Down
DROP TABLE blob_reservations;
UPDATE documents SET status='pending' WHERE status='retrying';
ALTER TABLE documents DROP CONSTRAINT documents_status_check, ADD CHECK(status IN ('pending','ready','failed')), DROP COLUMN claim, DROP COLUMN lease_until;
