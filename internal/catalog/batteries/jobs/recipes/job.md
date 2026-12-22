# Add a durable job

Define a JSON-serializable argument struct with stable resource IDs (no secrets, no message bodies). In `cmd/server/app.go`, inside `registerApp`, bind a handler with `jobs.Register(r.Jobs, "invoice_reminder", func(ctx context.Context, a ReminderArgs) error {...})` and return its error (a duplicate name fails) before the composition root starts the workers.

Enqueue with `jobs.EnqueueTx(r.Jobs, tx, "invoice_reminder", args, id)` inside the transaction that records the business event, so the job exists only if the event commits. Pass a stable `id` (for example `"reminder:"+invoiceID`) to make a repeated request enqueue once.

In the handler, reload the resource and make the effect idempotent: a crash can repeat an attempt. Return an error to retry with backoff (ten attempts, one second up to five minutes); wrap it with `jobs.Permanent` when retrying cannot help.

Multi-step work that must survive restarts between steps (wait for an approval, sleep for a day, call two providers) is a DBOS workflow: register it with `dbos.RegisterWorkflow(r.Jobs.DBOS, fn)` and use `dbos.RunAsStep`, `dbos.Sleep`, `dbos.Recv` and `dbos.Send` inside.

Recurring work: `jobs.Schedule(r.Jobs, "expire_holds", "30s", func(ctx context.Context, due time.Time) error {...})` beside `jobs.Register`. The second string is an interval that divides a minute, an hour or a day, or a five-field cron in UTC (`"0 3 * * *"`). Each due time runs once across restarts and instances; removing the call stops the schedule. Keep the run short and idempotent: claim rows with `FOR UPDATE SKIP LOCKED`, and enqueue a job for anything that must be retried for long. Do not call `dbos.CreateSchedule`: it fails on the second boot.

Moving a schedule here from `dbos.ApplySchedules`: the old one stays in the database and runs beside the new one. Replace that call with this one, before `jobs.Schedule`, and return its error; it does nothing once the schedule is gone:

```go
dbos.DeleteSchedule(r.Jobs.DBOS, "old-schedule-name")
```

Rolling deploys: old and new instances share one queue, so an old one can take a due time of a schedule, or a job, that only the new version registers. It fails there and is not tried again. When one lost run matters, stop the old workers first, or register the handler in one release and enqueue it in the next. An old instance that restarts also removes schedules only the new version has, until a new one starts.

Set `JOB_CONCURRENCY` (per process, 1–1000, default 4) and `WORKER_IN_SERVER=false` on web-only processes. With several hosts, give each a stable `DBOS__VMID`; work in flight on a host that is gone for good resumes when a process starts once with that host's ID.

A worker keeps one connection of the pool for as long as it runs, and one worker among all keeps a second. The rest serve the jobs and the HTTP requests: when `JOB_CONCURRENCY` goes up and jobs hold transactions, raise `pool_max_conns` in `DATABASE_URL` with it (default: the CPU count, at least 10; minimum with a worker: 3). In a test that starts several services on one pool, count one connection for each and one more for all.

Test a rolled-back transaction (no run), a duplicate id (one run) and a permanent failure (no retry). Finish with `gobatt check`.
