-- name: AddDocument :one
INSERT INTO documents(workspace_id,id,title,blob_key) VALUES($1,$2,$3,$4) RETURNING *;
-- name: ListDocuments :many
SELECT d.id,d.title,d.status,d.revision,d.uploaded_at,coalesce(b.charge,0)::bigint AS bytes,count(c.position)::bigint AS chunks,d.page_count::bigint AS pages FROM documents d LEFT JOIN blob_reservations b ON (b.workspace_id,b.key)=(d.workspace_id,d.blob_key) LEFT JOIN chunks c ON (c.workspace_id,c.document_id,c.revision)=(d.workspace_id,d.id,d.revision) WHERE d.workspace_id=$1 GROUP BY d.workspace_id,d.id,d.revision,b.charge ORDER BY d.title,d.id;
-- name: GetRevision :one
SELECT * FROM documents WHERE workspace_id=$1 AND id=$2 AND revision=$3;
-- name: DeleteDocument :one
DELETE FROM documents WHERE workspace_id=$1 AND id=$2 AND revision=$3 RETURNING blob_key;
