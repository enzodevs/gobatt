# Curation review, 2026-12-01

## Jobs — ADOPT · durable jobs and workflows

**DBOS Transact Go** (MIT) in the application's Postgres: transactional enqueue (`WithEnqueueTransaction`), step retries with backoff, durable workflows (sleep, receive, send), cron schedules, global concurrency and rate limits. It replaced River in v0.2 after a spike: both enqueue atomically with pgx, but durable cron and global limits are River Pro features, and DBOS covers agent approvals that wait across restarts.
- **Evidence:** spike (2026-12-01) killed a worker with SIGKILL during an approval wait; the replacement resumed it and the refund ran once. DBOS added 42 module-graph edges over pgx (River 71) and 13 tables in schema `dbos` (River 5).
- Not used: Conductor and Transact Enterprise (paid): automatic recovery of permanently lost executors, resource-free suspension, dashboard. The battery's exit is a stable executor ID per host. Free viewer: Argus (third party, pre-alpha), optional.
- Risk: workflow code must be deterministic between steps. The battery pins the DBOS application version (`jobs.Version`) so a new build runs jobs queued by the previous one; bump it only for incompatible multi-step workflow changes, after draining old workers.
