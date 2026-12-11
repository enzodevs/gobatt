# Working on this backend

# gobatt:begin core
Run gobatt list before adding a capability. Follow the project-local gobatt skill and run gobatt check before committing. Its `api-smoke` step sends HTTP requests to a local server; no gate step drives a browser.
Wire product code in `cmd/server/app.go` (typed HTTP routes through `options.Routes` in `configure`, so they reach the OpenAPI contract; build the service in `configure`, complete it in `options.Start`) and keep services in `internal/<product>/`. Edit battery-owned files only when no extension hook fits and explain the missing hook in the commit.
Register HTTP operations with `auth.Get`/`Post`/`Put`/`Patch`/`Delete`: the input type declares who may call by embedding `auth.Public` or `auth.SignedIn` (browser session), or by implementing `Authorize(ctx, auth.Session) error`. Resolve workspace resources through `tenancy.Scope`.
API tokens are bound to one workspace and a list of scopes, and are refused wherever no scope is named. To open an operation to tokens, return `s.Scope(ctx, "reports:read")` from its `Authorize` (raw handlers call `accounts.Scope` first) and list the scope in `accounts.AllowScopes` at startup. A scope is a ceiling: still check what the user may do.
Workspace roles (`tenancy.Owner`, `Admin`, `Member`, from `Scope.Member`) govern the workspace itself: members and settings. Product permissions (who edits which record) are typed checks in `internal/<product>/policy.go`, called by the HTTP handler and by any job acting for the user; scope every query by workspace, answer 404 for another workspace's ID and 403 for a visible but forbidden action, and check and write in one transaction. Never read a role, owner or workspace from a request body.
Answer errors with `huma.Error4xx` or, where a client must tell them apart, a `problem.Define` code (core `errors` recipe); clients match `code`, never the message.
Put product migrations in `internal/db/migrations/app/` with sequential IDs starting at 1000000 and sqlc queries in `internal/db/queries/app/`.
# gobatt:end core
@@agents@@