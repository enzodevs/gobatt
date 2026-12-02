# Ingest uploaded documents

The battery indexes passages; it does not decide how files arrive. A typical pipeline with `blobs`, `jobs` and `extract`:

1. App migration: `documents(workspace_id, id, title, blob_key, status, uploaded_at)` with `status IN ('pending','ready','failed')`, keyed by workspace.
2. Upload handler: resolve the workspace with `tenancy.Scope`, cap the size with `http.MaxBytesReader`, write the bytes to the bucket under a random key, then insert the row **and** enqueue the ingest job in one transaction, so a crash cannot leave a row without a job.
3. Ingest job: read the blob, `extract.New().Extract(ctx, r)`, map each span to `retrieval.Passage{Title: doc.Title, Location: span.Location, Body: span.Text}` and call `Index(ctx, workspace, "document:"+id, passages)`. `Index` replaces the source's passages, so a retried job is harmless. Mark the row `ready` afterwards.
4. Delete: `Delete(ctx, workspace, "document:"+id)`, delete the row, then delete the blob in a job (the blob outlives a failed transaction, not the other way round).

With the optional `vector` battery, changing `AI_EMBEDDING_MODEL` leaves old vectors in place: vector search ignores rows from another model and hybrid falls back to its full-text list. Re-run the ingest job for every document to re-embed.

Test two workspaces, a retried job, a failed extraction (row ends `failed`, no passages) and deletion.
