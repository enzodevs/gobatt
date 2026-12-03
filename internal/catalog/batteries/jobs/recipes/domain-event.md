# Fan out an approval in the command transaction

Register approval.granted.v1.mail and approval.granted.v1.slack with jobs.Register in registerApp before workers start. Keep old handler names and argument decoders until their queues drain.

In the command transaction, authorize and update the approval once. Persist the occurrence ID and any immutable facts needed later; a repeated command finds the same occurrence. The approval ID alone is not an occurrence: a later approval transition must be deliverable again. If the inbox is installed, call notifications.Insert(ctx, q.WithTx(tx), params) now, not after commit.

For each enabled listener and intended destination call jobs.EnqueueTx(r.Jobs, tx, listener, args, id). Build id from workspace, occurrence, versioned listener name and destination identity. Pass only stable IDs/version, never addresses, credentials or message bodies. Return any insert/enqueue error and roll back everything. Commit once. No bus, poller or post-commit callback.

Handlers reload the current authorized destination. Each job retries independently; a Slack outage must not resend mail. Provider acceptance before a worker crash can still cause a duplicate: use provider idempotency where available. No cross-listener ordering or historical replay. For replay or audit, persist versioned facts separately.

Test rollback (no inbox or calls), commit with workers stopped then restart (both listeners run), command replay (one logical delivery each), and one transient Slack failure (only Slack retries). Use fake sinks. Give each worker host a stable DBOS__VMID.
