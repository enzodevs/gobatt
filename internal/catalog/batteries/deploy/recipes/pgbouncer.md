# Scale Postgres connections: PgBouncer and a read replica

Each server instance opens one pgx pool (the CPU count, and at least 10), so instances × pool size must stay under Postgres `max_connections`. Cap each pool with `pool_max_conns` in the URL first, at 3 or more where the job worker runs (it keeps up to two connections, and the server refuses to start with fewer than 3); add PgBouncer only when that budget still runs out.

## PgBouncer in transaction mode

Run it as a Kamal accessory beside Postgres and point `DATABASE_URL` at it. Transaction pooling breaks features that keep state on a server connection:

- **LISTEN/NOTIFY and DBOS:** DBOS listens for notifications and holds session state, and the realtime battery listens on every instance. Give the job workers (`WORKER_IN_SERVER=true`), and any instance that serves realtime streams, a direct `DATABASE_URL`; route the others through PgBouncer.
- **Advisory session locks:** `cmd/migrate` takes a goose session lock. Run it against Postgres directly.
- **Prepared statements:** pgx caches them per connection. PgBouncer ≥ 1.21 with `max_prepared_statements` set supports them; on older versions add `default_query_exec_mode=exec` to the URL.
- **SET / temporary tables:** use `SET LOCAL` inside a transaction only.

## Read replica

Set `DATABASE_REPLICA_URL` to a streaming replica. `registries.Replica` then reads from it; without it, `Replica` is the primary pool, so code written against it works in both setups.

Use `Replica` only for reads that tolerate lag: lists, dashboards, search, reports. Read-your-writes paths (just-saved forms, auth, payments, anything inside a transaction) stay on `Pool`. Rate-limit counters live in an UNLOGGED table and never reach a replica.

## Verification

Point a local `DATABASE_REPLICA_URL` at the same database, run `gobatt check`, then exercise one replica read in an end-to-end test. Measure connection counts (`SELECT count(*) FROM pg_stat_activity`) under load before and after PgBouncer.
