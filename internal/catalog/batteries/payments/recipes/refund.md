# Refund a Stripe payment

Call `QueueRefund` in the transaction that decides the refund:

```go
err := r.Payments.QueueRefund(ctx, tx, payments.RefundArgs{Workspace: w, Operation: refundID, Payment: orderID}, amount)
```

`Payment` is the operation ID given to `QueueIntent`; `Operation` is a new stable ID for this refund (one per refund, so two partial refunds have two IDs). `amount` is in minor units; `0` refunds whatever is left. Authorize the caller first: the battery checks only that the payment belongs to the workspace. Platform and connected payments work the same way.

The job moves the operation from `queued` to `pending`, `succeeded` or `failed`. When the payment was already fully refunded some other way (the Dashboard), `0` is `succeeded` with nothing refunded, and a named amount is `failed` with `charge_already_refunded`: look at the payment's refunds before paying anyone again. Read it with the `RefundOperation` query: `refunded` is what Stripe reported, `failure` why it refused.

React in `options.Payments.HandleRefund`, set in `configure`. It runs in the transaction that stores each new status, so mark the order there. Expect `succeeded` to become `failed` days later: the buyer's bank can return the money. Make it safe to run more than once for one status, since a retried refund passes through the same ones.

**Try again after `failed`:** call `QueueRefund` with the same IDs and amount. The battery uses a new idempotency key, because Stripe replays a refusal for 24 hours under the old one. Call it from a person's action or with a limit on `Attempt`, never blindly from `HandleRefund`: a refusal repeats at once. If the job gave up during an outage (still `queued`), the same call restarts it after an hour with the old key.

A partial refund with no answer for 23 hours stops, because a repeat could pay twice. If the Dashboard shows no such refund, use a new `Operation`.

**Events:** subscribe the endpoint to `refund.created`, `refund.updated` and `refund.failed`; without them a `pending` refund never moves. `HandleRefund` already covers refunds you queued. `options.Payments.Handle` also receives these events and `charge.refunded`, checked against the payment and routed to its workspace: use it for refunds made in the Dashboard.

## Verification

Inject `options.Payments.HTTPClient`, then call `CreateRefund` and `ProcessEvent` directly. Cover a refusal followed by a retry, a repeated command, and `succeeded` then `failed`. See `TestRefund` and `TestRefusedRefund`.
