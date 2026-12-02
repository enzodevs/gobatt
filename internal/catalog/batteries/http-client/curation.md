# Curation review, 2026-12-01

## 17. HTTP client — ADOPT · stdlib recipe

`net/http` with a per-provider client, whole-operation deadlines and a three-attempt retry loop with jittered backoff covers outbound integrations in a few dozen lines.
- **Why no package:** [failsafe-go](https://github.com/failsafe-go/failsafe-go) adds circuit breakers, bulkheads and hedging. A single bounded retry loop does not justify the dependency (v0.2 stdlib-first rule).
- Upgrade path: failsafe-go (MIT) is the curated escalation, pinned in the lockset. Adopt it at that pin after measuring cascading failures that need a breaker; `doctor` does not report it as drift.
- Risk: retrying non-idempotent calls and stacking retries under SDKs that already retry.
