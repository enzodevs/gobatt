# Add a transactional River worker

Define job arguments containing stable resource IDs. Implement `Kind()` with a
unique name and embed `river.WorkerDefaults[Args]` in your worker. Keep the
worker beside the service it extends. In `cmd/server/app.go`, register it in `registerApp` with `river.AddWorker(r.Jobs.Workers, worker)`
before the composition root starts the River client.

Use `InsertTx` inside the transaction that records the business event. In
`Work`, reload the resource and use a unique operation ID to make retries safe.
Return delivery or database errors so River can retry. Keep credentials and
message bodies out of persisted job arguments.

Test a rolled-back submission and two executions of the same operation ID.
Run `scripts/gen.sh` after changing the SQL and finish with `gobatt check`.
