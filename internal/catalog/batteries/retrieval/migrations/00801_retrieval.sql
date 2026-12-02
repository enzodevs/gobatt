-- +goose Up
CREATE TABLE passages(
 workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
 id uuid NOT NULL,
 source text NOT NULL CHECK(length(source) BETWEEN 1 AND 512),
 position integer NOT NULL CHECK(position >= 0),
 title text NOT NULL,
 location text NOT NULL DEFAULT '',
 body text NOT NULL CHECK(length(body) BETWEEN 1 AND 16384),
 language regconfig NOT NULL DEFAULT 'simple',
 tsv tsvector GENERATED ALWAYS AS (to_tsvector(language, title || ' ' || body)) STORED,
 embedding halfvec(@@dimensions@@),
 embedding_model text,
 CHECK((embedding IS NULL) = (embedding_model IS NULL)),
 PRIMARY KEY(workspace_id, id),
 UNIQUE(workspace_id, source, position));
CREATE INDEX passages_fulltext ON passages USING gin(tsv);
CREATE INDEX passages_by_model ON passages(workspace_id, embedding_model);

-- +goose Down
DROP TABLE passages;
