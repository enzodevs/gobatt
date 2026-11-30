# Handle a verified webhooks event

Extend EventWorker.Work in internal/webhooks/service.go. Load the stored event
by workspace and event ID, lock the row, and return if processed_at is set.
Apply the business operation and mark the event processed in one transaction.
Use the local event ID as the idempotency key for any follow-on job.

Test duplicate delivery and a worker retry with TestSignedInbox. For a new
provider event type, use a signed fixture and verify its workspace mapping.
Run `gobatt check` before committing.
