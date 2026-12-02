# Working on this backend

# gobatt:begin core
Run gobatt list before adding a capability. Follow the project-local gobatt skill and run gobatt check before committing.
Wire product code in `cmd/server/app.go` (typed HTTP routes through `options.Routes` in `configure`, so they reach the OpenAPI contract) and keep services in `internal/<product>/`. Edit battery-owned files only when no extension hook fits and explain the missing hook in the commit.
Register HTTP operations with `auth.Get`/`Post`/`Put`/`Patch`/`Delete`: the input type declares who may call by embedding `auth.Public`, `auth.SignedIn` or `auth.SessionOnly`, or by implementing `Authorize(ctx, auth.Session) error`. Resolve workspace resources through `tenancy.Scope`.
Put product migrations in `internal/db/migrations/app/` with sequential IDs starting at 1000000 and sqlc queries in `internal/db/queries/app/`.
# gobatt:end core
@@agents@@