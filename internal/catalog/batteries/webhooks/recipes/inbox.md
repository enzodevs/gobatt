# Handle a verified webhooks event

Test duplicate delivery and a worker retry with TestSignedInbox. For a new
provider event type, use a signed fixture and verify its workspace mapping.
Run `gobatt check` before committing.

In `configure`, set `options.Webhooks.Endpoint` to look up a path ID in your trusted endpoint table and return its workspace and signing secret. Each endpoint needs its own secret. The receiver verifies the signature with that secret before queuing. Set `Destination` to resolve an authorized (workspace, destination ID) to its HTTPS URL and key. Keep per-tenant signing keys encrypted at rest or store secret-manager references; never log them. Call `QueueTo` with the authorized workspace, destination ID and a stable occurrence key including the listener version and destination. Replays return the original delivery ID; changed payloads or destinations are refused. The worker resolves the current secret and checks the queued URL fingerprint. Receivers can verify raw bytes with `NewSigner`. Use `options.Webhooks.Transport` with `httptest.NewTLSServer` in tests; run `DeliveryWorker{Service: s}.Work` directly.

In `cmd/server/app.go`, assign `options.Webhooks.Handle` to your event handler. Inspect the locked kind and payload, perform scoped writes or enqueue follow-on work with the supplied transaction, and return any error. The jobs battery retries a failed transaction with backoff. A duplicate after success skips the handler.
