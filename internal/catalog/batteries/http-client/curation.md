# Curation review, 2026-11-30

## 15. Resilient HTTP — ADOPT · outbound integrations battery

Start with deadlines and cancellation in **`net/http`**. Adopt **failsafe-go** when an integration needs bounded retry/backoff plus circuit breaking; model a total time budget rather than stacking retry loops.
- **Evidence:** [`github.com/failsafe-go/failsafe-go` v0.9.8](https://proxy.golang.org/github.com/failsafe-go/failsafe-go/@v/v0.9.8.info) (2026-09-30; Go ≥1.22). [MIT; 2,267 stars; last commit 2026-11-23](https://github.com/failsafe-go/failsafe-go); [issues 22 open / 0 closed](https://github.com/failsafe-go/failsafe-go/issues). OSV 0; [Scorecard 3.8](https://api.securityscorecards.dev/projects/github.com/failsafe-go/failsafe-go).
- [go-retryablehttp](https://github.com/hashicorp/go-retryablehttp): simpler drop-in transport for retries alone. The provider SDK's retry policy is enough when it already owns the request.
- Risk: pre-1.0, retry amplification and duplicate writes. Retry only replayable operations with safe semantics/idempotency keys; honor cancellation and provider retry delays.
