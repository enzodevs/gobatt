# Cache an expensive read

Use Otter for a bounded in-process cache. Include workspace and visibility in each key. Set a TTL and invalidate after the write commits. Add Valkey only when replicas need a shared invalidation signal.

## Lockset dependencies

```sh
go get github.com/maypok86/otter/v2@v2.4.0
go get github.com/valkey-io/valkey-go@v1.0.80
```

## Verification

Request the same object ID in two workspaces. Update one object and check eviction and bounded stale reads. Run `gobatt check`.
