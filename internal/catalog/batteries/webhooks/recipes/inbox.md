# Handle a verified webhooks event

Extend EventWorker.Work in internal/webhooks/service.go. Load the stored event
by workspace and event ID, lock the row, and return if processed_at is set.
Apply the business operation and mark the event processed in one transaction.
Use the local event ID as the idempotency key for any follow-on job.

Test duplicate delivery and a worker retry with TestSignedInbox. For a new
provider event type, use a signed fixture and verify its workspace mapping.
Run `gobatt check` before committing.

In `configure`, set `options.Webhooks.Endpoint` to look up a path ID in your trusted endpoint table and return its workspace and signing secret. Each endpoint needs its own secret. The receiver verifies the signature with that secret before queuing. Set `Destination` to resolve an authorized (workspace, destination ID) to its HTTPS URL and key. Call `QueueTo` with the authorized workspace and ID. The worker resolves both again and checks the queued URL fingerprint.
