# Bound an outbound integration

Set a context deadline for the whole operation. Retry only replayable operations on transient failures with bounded attempts, backoff and jitter. Keep provider idempotency keys stable and avoid stacking SDK and application retries.

## Lockset dependencies

```sh
go get github.com/failsafe-go/failsafe-go@v0.9.8
```

## Verification

Return a transient failure followed by success from a test server. Verify the retry budget, cancellation, and single effect. Run `gobatt check`.
