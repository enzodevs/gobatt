# Curation review, 2026-11-30

## 20. Distributed rate limiting — ADOPT · Postgres quota battery, bounded traffic only

Use **Postgres** for low-volume shared workspace quotas, no new module. Atomically increment a `(scope, bucket)` row with a conditional `ON CONFLICT … DO UPDATE`; use database time, expire old buckets, and report when capacity returns. This is a fixed window, not a smooth token bucket.
- **Evidence:** [PostgreSQL 19.0](https://www.postgresql.org/versions.json) (2026-11-19; SQL; no Go minimum). [PostgreSQL; 23,007 stars; last commit 2026-11-30](https://github.com/postgres/postgres); [issues 0 open / 0 closed](https://github.com/postgres/postgres/issues). OSV 0; [Scorecard 6.1](https://api.securityscorecards.dev/projects/github.com/postgres/postgres).
- [redis_rate](https://github.com/go-redis/redis_rate): choose shared Redis/GCRA when hot rows or smoother bursts matter. [`x/time/rate`](https://pkg.go.dev/golang.org/x/time/rate) is enough per process, not a global quota. Use an edge limiter for volumetric abuse rather than routing every rejection to Postgres.
- Risk: boundary bursts and lock contention. Load-test one hot tenant across replicas and define fail-open/closed per endpoint; billing or irreversible operations should not silently bypass quotas.
