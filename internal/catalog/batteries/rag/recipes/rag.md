# Ingest and retrieve with citations

Carry a new document format through the existing bounded extraction and source contract.

## Starting point

Work from the **generated application root**, not the skill checkout.
Open these files together before editing:

- `internal/rag/routes.go`
- `internal/rag/jobs.go`
- `internal/rag/extract.go`
- `internal/rag/jobs_test.go`

## Implementation

Start with this minimal change or adapt the existing example in place:

Use docs.Search(ctx, workspaceID, query) from an authorized handler or job. The renderer connects Search and Titles after constructing both batteries when chat is installed. RAG alone exposes the same ingestion and retrieval services.

Treat each citation as a slice of the normalized extraction revision. Validate UTF-8, block boundaries and overlap when extending the splitter.

```go
for _, span := range spans {
    if text[span.Start:span.End] != span.Text {
        t.Fatalf("incorrect normalized byte span at %s", span.Location)
    }
    if !utf8.ValidString(span.Text) { t.Fatal("split inside a rune") }
}
```

## Regression test

Add a fixture under `internal/rag/testdata/`. Extend `TestRealPDF` or a sibling case with a list/table/heading, two workspaces and two runs of the same job. Check ready, slices, scoped top-k and zero foreign results.

## Verify

```sh
scripts/gen.sh
git diff --stat
# Review and commit intentional generated changes before running the drift check.
scripts/check.sh
scripts/e2e.sh
```

## Common mistakes

Do not hold a row lock while embedding. A retrying revision is not failed. Never compensate an ambiguous upload commit by deleting its key: the durable cleanup reservation reconciles it.

Set `--embedding-dimensions 768` at project creation for a 768-wide installation (default 3072). The manifest renders both Go validation and the halfvec schema. Set `options.Embedder` in `cmd/server/app.go` to supply `EmbeddingModel` and `Embed`. A RAG installation without chat then needs no Google credentials. For an existing database, stop workers, back up, set the installation width before upgrading and run the migrator. Migration 405 retains documents and blobs, clears derived vectors, and queues each revision. For a subsequent width change append a migration in `internal/db/migrations/app/` using 405 as a guide for the new width and update the installation setting and rendered Go constant. `AI_EMBEDDING_MODEL` selects the default provider model. After changing it, mark affected revisions pending and enqueue their document_ingest jobs in one transaction. Workers replace chunks and record the new model on publication. Search refuses incompatible ready revisions.

For a shared library, set `options.WorkspaceScope = func(t tenancy.Service) tenancy.Scope { return tenancy.FixedWorkspace(t, id) }` in `cmd/server/app.go`. Supply the trusted workspace ID and provision memberships. Chat and documents then omit the workspace path segment. A custom `Scope.Select` receives the authenticated user before the membership check.
