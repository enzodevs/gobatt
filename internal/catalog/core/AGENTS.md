# Working on this backend

# gobatt:begin core
Run gobatt list before adding a capability. Follow the project-local gobatt skill and run gobatt check before committing.
Wire product code in `cmd/server/app.go` and keep services in `internal/<product>/`. Edit battery-owned files only when no extension hook fits and explain the missing hook in the commit.
Put product migrations in `internal/db/migrations/app/` with sequential IDs starting at 1000000 and sqlc queries in `internal/db/queries/app/`.
# gobatt:end core
@@agents@@