# Handle a verified webhooks event

Test duplicate delivery and a worker retry with TestSignedInbox. For a new
provider event type, use a signed fixture and verify its workspace mapping.
Run `gobatt check` before committing.

In `configure`, set `options.Webhooks.Endpoint` to look up a path ID in your trusted endpoint table and return its workspace and signing secret. Each endpoint needs its own secret. The receiver verifies the signature with that secret before queuing. Set `Destination` to resolve an authorized (workspace, destination ID) to its HTTPS URL and key. Call `QueueTo` with the authorized workspace and ID. The worker resolves both again and checks the queued URL fingerprint.

In `cmd/server/app.go`, assign `options.Webhooks.Handle` to your event handler. Inspect the locked kind and payload, perform scoped writes or enqueue follow-on work with the supplied transaction, and return any error. The jobs battery retries a failed transaction with backoff. A duplicate after success skips the handler.
