-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
 IF (SELECT atttypmod FROM pg_attribute WHERE attrelid='chunks'::regclass AND attname='embedding') <> @@dimensions@@ THEN
  LOCK TABLE documents, chunks IN ACCESS EXCLUSIVE MODE;
  DELETE FROM chunks;
  ALTER TABLE chunks ALTER COLUMN embedding TYPE halfvec(@@dimensions@@);
  UPDATE documents SET status='pending', claim=NULL, lease_until=NULL, embedding_model=NULL, embedding_dimensions=NULL;
  ALTER TABLE documents DROP CONSTRAINT documents_check;
  ALTER TABLE documents ADD CONSTRAINT documents_check CHECK (status<>'ready' OR
    (embedding_model IS NOT NULL AND embedding_dimensions IS NOT NULL AND embedding_dimensions=@@dimensions@@));
  INSERT INTO river_job(kind,args,max_attempts)
   SELECT 'document_ingest',jsonb_build_object('workspace',workspace_id,'document',id,'revision',revision),25 FROM documents;
 END IF;
END;
$$;
-- +goose StatementEnd
