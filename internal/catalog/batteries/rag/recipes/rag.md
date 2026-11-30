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

```go
// At boot: supply the real retrieval service, not a model-selected tenant.
chatService.Scope = ai.Scope{Search: docs.Search}
// In turn.run, after tenant resolution/admission:
ctx = ai.Scoped(ctx, t.input.Workspace, t.s.Scope)
```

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
