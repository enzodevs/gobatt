-- +goose Up
CREATE EXTENSION IF NOT EXISTS vector;
CREATE TABLE documents(workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,id uuid NOT NULL,revision integer NOT NULL DEFAULT 1,title text NOT NULL,blob_key text NOT NULL UNIQUE,status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','retrying','ready','failed')),extracted text NOT NULL DEFAULT '', claim uuid, lease_until timestamptz,
 embedding_model text, embedding_dimensions integer,
 CHECK(status<>'ready' OR (embedding_model IS NOT NULL AND embedding_dimensions IS NOT NULL AND embedding_dimensions=@@dimensions@@)),
 uploaded_at timestamptz NOT NULL DEFAULT now(), page_count integer NOT NULL DEFAULT 0 CHECK(page_count>=0),
 PRIMARY KEY(workspace_id,id,revision));
CREATE TABLE chunks(workspace_id uuid NOT NULL,document_id uuid NOT NULL,revision integer NOT NULL,position integer NOT NULL,location text NOT NULL,start_byte integer NOT NULL,end_byte integer NOT NULL,body text NOT NULL,embedding halfvec(@@dimensions@@) NOT NULL,PRIMARY KEY(workspace_id,document_id,revision,position),FOREIGN KEY(workspace_id,document_id,revision) REFERENCES documents ON DELETE CASCADE);
CREATE INDEX chunks_cosine ON chunks USING hnsw(embedding halfvec_cosine_ops);
CREATE TABLE blob_reservations(workspace_id uuid NOT NULL,key text PRIMARY KEY,charge bigint NOT NULL CHECK(charge>=0),expires timestamptz NOT NULL);
CREATE INDEX reservations_by_workspace ON blob_reservations(workspace_id);

-- +goose StatementBegin
CREATE FUNCTION enqueue_document_cleanup() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 UPDATE blob_reservations SET expires=now() WHERE workspace_id=OLD.workspace_id AND key=OLD.blob_key;
 IF FOUND THEN
  INSERT INTO river_job(kind,args,max_attempts)
  VALUES ('blob_cleanup',jsonb_build_object('workspace',OLD.workspace_id,'key',OLD.blob_key),25);
 END IF;
 RETURN NULL;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER cleanup_deleted_document AFTER DELETE ON documents
FOR EACH ROW EXECUTE FUNCTION enqueue_document_cleanup();

-- +goose Down
DROP TABLE blob_reservations, chunks, documents;
DROP FUNCTION enqueue_document_cleanup();
