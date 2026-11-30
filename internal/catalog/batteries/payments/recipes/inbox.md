# Handle a verified payments event

Extend EventWorker.Work in internal/payments/service.go. Load the stored event
by workspace and event ID, lock the row, and return if processed_at is set.
Apply the business operation and mark the event processed in one transaction.
For an outbound payment intent, configure STRIPE_API_KEY and call QueueIntent in the same transaction with a stable workspace-scoped operation ID, amount in minor units and lowercase currency. The worker reuses the persisted Stripe key and parameters after timeout. Reconcile an ambiguous operation older than 23 hours before creating another intent.

Test duplicate delivery and a worker retry with TestSignedInbox. For a new
provider event type, use a signed fixture and verify its workspace mapping.
Run `gobatt check` before committing.

For Stripe Connect set `options.Payments.Workspace` in `configure` to look up the verified event account ID in your connected-account table. Return an error for an unknown account. Configure the provider webhook signing secret independently.

In `cmd/server/app.go`, assign `options.Payments.Handle` to your event handler. Inspect the locked kind and payload, perform scoped writes or enqueue follow-on work with the supplied transaction, and return any error. River retries a failed transaction. A duplicate after success skips the handler.
