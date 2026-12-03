# List the next page with Huma and sqlc

Register a typed list on `scope.Routes(api)` with `auth.Get`. Resolve membership on every request. Declare a limit (default 50, min 1, max 100) and optional cursor (max 512 characters) on the Huma input. Return an items array (tag the slice `nullable:"false"` and initialize it so empty is `[]`) and omit next_cursor on exhaustion.

Use two sqlc queries with the same workspace and visibility filters. Order both by immutable, non-null `created_at DESC, id DESC`. Index `(workspace_id, created_at DESC, id DESC)` in an app migration. The continuation query adds `(created_at, id) < ($time, $id)`; no OFFSET or lookup of the boundary row. Fetch limit+1 and, only if there is an extra row, encode the **last returned** row, not the extra one.

Encode a small versioned tuple with base64.RawURLEncoding: workspace, list/filter identity, exact database timestamp and UUID. Clients opaque-pass it unchanged. Reject malformed, unknown-version and wrong-context cursors with 422 before the query. Base64 provides neither secrecy nor authority: never take the SQL workspace or permissions from the cursor. This is traversal of a changing list, not a snapshot.

## Verification

Page through tied timestamps at limit one with two workspaces. Verify exact order, no duplicates or omissions, a deleted boundary still resumes, and empty/exact-limit/final pages have no cursor. Reject oversized, malformed, wrong-context cursors and out-of-range limits. Revoke membership between requests and deny the next page.
