# Seed a demo; build test data separately

Make demo seeding an explicit local-only command, never a server startup hook or migration. Require a separate `DEV_SEED_DATABASE_URL` and dev-only credentials, with no fallback to `DATABASE_URL`. Before any write, verify the connected database against a dev designation provisioned out of band (e.g. a read-only marker owned by the local bootstrap role). Refuse missing or mismatched designation; the seeder cannot create it. Don't rely on a URL substring, environment flag or confirmation prompt.

Use reserved synthetic IDs and typed sqlc insert-if-absent queries. In one pgx transaction bind queries to the transaction, create the demo workspace, user and membership, and verify existing rows match before accepting a conflict. Never attach by email or workspace name; roll back on mismatch. With auth-password, encode synthetic passwords using `password.Encode`. No wipes or real credentials. Required reference data belongs in goose.

For tests, let `testdb.Run` migrate the package's disposable database. Small helpers in `internal/testkit` take context, typed overrides and `*sqlc.Queries`, and return generated rows and errors. Compose CreateUser, CreateWorkspace and AddMember. Default to unique identities per call. Pass transaction-bound queries and roll back when code shares the transaction; for HTTP tests commit distinct workspaces so other connections can see them. Drive `accounts.Handler(mux, middleware, log)` with a plain request or `req.AddCookie(testdb.SignIn(t, accounts, user))`. Give each simulated client its own `req.RemoteAddr = testdb.Address()`, or every test shares one per-client rate limit. No shared demo IDs or truncation.

## Verification

Seed twice and compare IDs and row counts. Prove an unmarked target receives no writes even with the dev flag set. Force a late identity conflict and assert rollback. The gate requires `internal/testkit` to have its own passing test: run parallel factories there and verify distinct users, isolated memberships and explicit overrides.
