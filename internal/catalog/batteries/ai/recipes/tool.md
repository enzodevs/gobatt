# Register a product tool

Use `registerApp(r registries)` in `cmd/server/app.go`. Define a read with `ai.DefineScoped(r.Models.G, name, description, run)` and append the returned reference to `r.Models.Tools`; every agent step offers every registered tool. The callback receives the workspace the server authorized, never one chosen by the model: scope every query to that ID. Build the product service with `r.Queries` in the hook and capture it in the callback.

For a tool backed by a product table, add a Goose migration such as `internal/db/migrations/app/1000000_bookmarks.sql` using the next app ID. Put its workspace-scoped query in `internal/db/queries/app/` and run `scripts/gen.sh`.

`internal/ai/example.go` holds the `echo` tool and the `summarize` flow; edit or delete them. Tools run when the model calls them, writes included: autonomy is the default. Make each tool safe to run unattended (workspace-scoped, validated, idempotent or append-only where it can be) and return input errors the model can act on. A `jsonschema:"description=..."` tag ends at the first unescaped comma, silently cutting what the model reads: write `\\,` inside the tag, and test that each served description ends where you wrote it. For standing instructions and optional confirmations, see the `chat` recipe. The deterministic model in `internal/ai/fake.go` requests a tool when the user message is `tool:<name> <text>`, so tests can drive any tool offline.

Test two workspaces, a call without a workspace, and the agent stream through `TestAgentStream`, which checks the wire with the pinned AI SDK reducer.
