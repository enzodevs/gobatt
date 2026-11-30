-- +goose Up
CREATE TABLE documents(workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,id uuid NOT NULL,revision integer NOT NULL DEFAULT 1,title text NOT NULL,blob_key text NOT NULL UNIQUE,status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','ready','failed')),extracted text NOT NULL DEFAULT '',PRIMARY KEY(workspace_id,id,revision));
CREATE TABLE chunks(workspace_id uuid NOT NULL,document_id uuid NOT NULL,revision integer NOT NULL,position integer NOT NULL,location text NOT NULL,start_byte integer NOT NULL,end_byte integer NOT NULL,body text NOT NULL,embedding halfvec(3072) NOT NULL,PRIMARY KEY(workspace_id,document_id,revision,position),FOREIGN KEY(workspace_id,document_id,revision) REFERENCES documents ON DELETE CASCADE);
CREATE INDEX chunks_cosine ON chunks USING hnsw(embedding halfvec_cosine_ops);
-- +goose Down
DROP TABLE chunks,documents;
