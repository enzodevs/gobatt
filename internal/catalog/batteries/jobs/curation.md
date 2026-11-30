# Curation review, 2026-11-30

## Background jobs and cron — ADOPT River · jobs battery

- [`github.com/riverqueue/river v0.51.2`](https://proxy.golang.org/github.com/riverqueue/river/@v/v0.51.2.info) · 2026-11-09 · Go ≥1.26.0 · MPL-2.0. [Repo](https://github.com/riverqueue/river): 5961 stars; commit 2026-11-14; issues 31/285 open/closed, 5 closed since Oct 31. [Scorecard](https://api.securityscorecards.dev/projects/github.com/riverqueue/river): 6.2 (2026-11-23).

Use pgx `InsertTx` to commit work with application state. Workers must be idempotent across retries. Pin core, driver and migrations together. Use [periodic jobs](https://riverqueue.com/docs/periodic-jobs) for best-effort scheduling: queued jobs persist, the scheduler’s timetable does not. If missed ticks matter, design reconciliation or evaluate [durable periodic jobs (Pro)](https://riverqueue.com/docs/pro/durable-periodic-jobs); do not promise catch-up by default. Pre-1.0; monitor pool contention and table growth.

[asynq](https://github.com/hibiken/asynq) needs Redis and cannot share a PG transaction. [`robfig/cron`](https://github.com/robfig/cron) parses schedules but is not a durable queue. Temporal is justified for long-lived cross-service workflows, not ordinary retries.
