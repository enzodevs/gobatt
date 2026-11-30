# Curation review, 2026-11-30

## 10. Durable workflows — TRIAL · workflow battery; ADOPT River for jobs

For **resumable multi-step workflows**, trial **DBOS Transact Go**: checkpoints in existing Postgres, no separate orchestrator. Keep **River** for transactional enqueue and retryable independent jobs. Do not install both by default or describe a retrying job as a checkpointed workflow.
- **Evidence:** [`github.com/dbos-inc/dbos-transact-golang` v1.10.0](https://proxy.golang.org/github.com/dbos-inc/dbos-transact-golang/@v/v1.10.0.info) (2026-11-24; Go ≥1.26.0). [MIT; 879 stars; last commit 2026-11-24](https://github.com/dbos-inc/dbos-transact-golang); [issues 8 open / 13 closed](https://github.com/dbos-inc/dbos-transact-golang/issues). OSV 0; [Scorecard unavailable](https://api.securityscorecards.dev/projects/github.com/dbos-inc/dbos-transact-golang).
- **Evidence:** [`github.com/riverqueue/river` v0.51.2](https://proxy.golang.org/github.com/riverqueue/river/@v/v0.51.2.info) (2026-11-09; Go ≥1.26.0). [MPL-2.0; 5,961 stars; last commit 2026-11-14](https://github.com/riverqueue/river); [issues 31 open / 5 closed](https://github.com/riverqueue/river/issues). OSV 0; [Scorecard 6.2](https://api.securityscorecards.dev/projects/github.com/riverqueue/river).
- [River Pro workflows](https://riverqueue.com/docs/pro/workflows): paid alternative if already standardized on River. [Temporal](https://github.com/temporalio/sdk-go): preferable for cross-service orchestration with mature operational tooling, but needs a service or cloud plan.
- Trial gate: crash after an external side effect but before checkpoint, then restart and upgrade a worker mid-run. Require deduplication and compatible replay; no engine makes an external payment exactly once.
