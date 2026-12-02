# Bound an outbound integration

Use one `*http.Client` per provider, built at boot with `Timeout` and a `Transport` cloned from `http.DefaultTransport`. Every call takes the request `ctx` and a deadline for the whole operation, retries included.

Retry only replayable requests (GET, or POST with a stable provider idempotency key) on transport errors, 429 and 5xx. Use a small loop: at most 3 attempts, exponential backoff with full jitter from `math/rand/v2`, honour `Retry-After` up to the remaining deadline, stop on `ctx.Done()`. Drain and close each response body before retrying. Do not stack this loop on an SDK that already retries.

```go
for attempt := range 3 {
	resp, err = client.Do(req.Clone(ctx)) // body via GetBody for replays
	if !retryable(resp, err) || attempt == 2 { break }
	drain(resp)
	select { case <-ctx.Done(): return ctx.Err(); case <-time.After(backoff(attempt, resp)): }
}
```

When a measured need calls for circuit breakers, bulkheads or hedging, adopt the curated escalation `github.com/failsafe-go/failsafe-go` at the lockset pin (`gobatt show http-client`); it is not drift.

## Verification

An `httptest.Server` returns a transient failure and then success: assert the attempt count, a single side effect, no retry of a non-idempotent call, and prompt return on cancellation. Run `gobatt check`.
