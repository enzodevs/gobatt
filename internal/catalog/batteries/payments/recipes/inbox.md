# Route a Stripe payment

Call `QueueIntent` in the purchase transaction with an authorized workspace, stable operation ID, expected amount in minor units and lowercase currency. Configure `STRIPE_API_KEY`. The worker retries with the persisted account, parameters and Stripe idempotency key. Reconcile ambiguous operations older than 23 hours before creating another intent.

**After a refusal** (any final 4xx) the operation's `failure` holds Stripe's reason and the job stops. Call `QueueIntent` again with the same arguments to retry: it uses a new idempotency key, because Stripe replays a stored refusal for 24 hours under the old one. Never change a key after a timeout, a 5xx, a 409 or a 429: the first request may have worked.

**Client secret:** in a route that checked the buyer owns the order, call `r.Payments.ClientSecret(ctx, workspace, operation)` and return it to Stripe.js over the buyer's session. It reads Stripe each time; never store, cache or log it. `payments.ErrIntentPending` means ask again shortly; `payments.ErrIntentFailed` means offer a retry. With connected accounts Stripe.js also needs that account ID.

**Platform:** leave `IntentArgs.Account` empty. Subscribe the platform endpoint to the `payment_intent.*` types you handle and set `STRIPE_WEBHOOK_SECRET`. Platform events have no `account`. The receiver looks up the persisted operation by provider intent ID, not event metadata. `STRIPE_WORKSPACE_ID` is only a fallback for other platform event types.

**Connect direct charges:** set `IntentArgs.Account` from the workspace's trusted account mapping. The worker sends `Stripe-Account`. Point the connected-account event destination at the same URL, configure its distinct `STRIPE_CONNECT_WEBHOOK_SECRET`, and set `options.Payments.Workspace` to resolve the verified account. Return `pgx.ErrNoRows` for an unmapped account (logged and acknowledged); other errors retry. The mapped workspace must agree with the intent operation.

Intent events must match the stored account, amount and currency; success also requires the full amount received. An event arriving before the worker saves the intent ID gets 503 for retry. Only subscribe this endpoint to intents created through this battery; handle unrelated flows separately.

Set `options.Payments.Handle` in `configure`. Use `PaymentOperationByIntent` to link the verified purchase; apply fulfillment once per operation in the supplied transaction, not once per event ID. Refunds: `refund.md`.

`cmd/server` reads `STRIPE_*` with `payments.Load`; set `options.Payments.Config` to replace it. In tests build `NewWithOptions` with `Config: &payments.Config{APIKey: "sk_test_fixture", Secret: "whsec_fixture"}` and a fake `HTTPClient`, then call `CreateIntent` and `ProcessEvent` directly. See `TestIntentRouting` and `TestSignedInbox`.
