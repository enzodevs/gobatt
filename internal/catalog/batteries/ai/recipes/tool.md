# Register a product tool

Use `registerApp(r registries)` in `cmd/server/app.go`. Define a read with `ai.DefineScoped(r.Models.G, name, description, run)` and append its reference to `r.Models.Tools`. Build the product service with `r.Queries` in the hook and capture it in the callback. Take the authorized workspace from the callback argument and scope each query to that ID. Register writes with `r.Models.RegisterAction` to require approval.

For a tool backed by a product table, add a Goose migration such as `internal/db/migrations/app/1000000_bookmarks.sql` using the next app ID. Put its workspace-scoped query in `internal/db/queries/app/` and run `scripts/gen.sh`.

Chat installs echo, current time, document search and display tools by default. Set `options.ChatTools` in `configure` to select a different initial toolset. To allow a read after retrieval, start with `policy := ai.DefaultChatPolicy()`, save `base := policy.Allow`, and set `policy.Allow = func(s ai.Scope, name string) bool { return base(s,name) || (s.Retrieved && name=="account_balance") }`. Assign `options.ChatPolicy = policy`. Customize `policy.Ground` to construct grounded provider messages without modifying the stored history. Tool advertisement and execution use the same step policy.

Test two workspaces with different balances, a missing scope and a tool excluded by policy. Compare live and persisted output for chat.

The default evidence transformation is in `internal/ai/grounding.go`. The deterministic provider lives in `internal/ai/fake.go`; its scripted responses exercise search, display and tool failures locally.
