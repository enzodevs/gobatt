# Cache an expensive read

Measure first: most reads are fast enough from Postgres. When a cache pays off, start with a small owned type: a `map` guarded by a `sync.Mutex`, entries with an expiry time, and a size bound that evicts the oldest entry. Include the workspace and visibility in every key. Set a TTL and invalidate after the write commits, never before.

With several instances, invalidate across processes with Postgres `LISTEN/NOTIFY`: the writer runs `pg_notify('cache', key)` in the same transaction, and each process holds one dedicated connection (not through PgBouncer transaction mode) that listens and deletes the key. Keep the TTL as the bound on staleness if a notification is missed.

Reach for the curated escalation `github.com/maypok86/otter/v2`, at the lockset pin (`gobatt show cache`), only after profiling shows lock contention or a poor hit ratio; it is not drift. Do not add Redis or Valkey for invalidation alone.

## Verification

Request the same object ID in two workspaces. Update one object and check eviction, the TTL bound on stale reads, and that a second process drops the key after the notification. Run `gobatt check`.
