-- name: PaymentOperation :one
SELECT * FROM stripe_intent_operations WHERE workspace_id=$1 AND operation_id=$2;

-- name: QueueStripeIntent :one
INSERT INTO stripe_intent_operations AS o (workspace_id,operation_id,amount,currency,stripe_account)
VALUES ($1,$2,$3,$4,$5)
ON CONFLICT(workspace_id,operation_id) DO UPDATE SET
 attempt=o.attempt+(o.failure IS NOT NULL)::int,
 first_attempt=CASE WHEN o.failure IS NULL THEN o.first_attempt END,
 failure=NULL
WHERE o.amount=excluded.amount AND o.currency=excluded.currency AND o.stripe_account=excluded.stripe_account
RETURNING *;

-- name: RefundOperation :one
SELECT * FROM stripe_refund_operations WHERE workspace_id=$1 AND operation_id=$2;

-- name: QueueStripeRefund :one
INSERT INTO stripe_refund_operations AS r (workspace_id,operation_id,payment_id,amount)
VALUES ($1,$2,$3,$4)
ON CONFLICT(workspace_id,operation_id) DO UPDATE SET
 attempt=r.attempt+(r.status='failed')::int,
 first_attempt=CASE WHEN r.status<>'failed' THEN r.first_attempt END,
 refund_id=CASE WHEN r.status<>'failed' THEN r.refund_id END,
 failure=NULL,
 status=CASE WHEN r.status='failed' THEN 'queued' ELSE r.status END
WHERE r.payment_id=excluded.payment_id AND r.amount=excluded.amount
RETURNING *;

-- name: StartStripeRefund :one
UPDATE stripe_refund_operations r SET first_attempt=coalesce(r.first_attempt,now())
FROM stripe_intent_operations i
WHERE r.workspace_id=$1 AND r.operation_id=$2 AND r.status='queued'
 AND i.workspace_id=r.workspace_id AND i.operation_id=r.payment_id
RETURNING r.amount, r.attempt, r.idempotency_key, r.first_attempt, i.stripe_account, i.intent_id;

-- The refund one Stripe refund belongs to: by its ID, or by the key the job
-- put in its metadata while the job has not recorded the ID yet.
-- name: RefundOperationByProvider :one
SELECT r.* FROM stripe_refund_operations r
JOIN stripe_intent_operations i ON i.workspace_id=r.workspace_id AND i.operation_id=r.payment_id
WHERE r.workspace_id=sqlc.arg(workspace_id) AND i.stripe_account=sqlc.arg(stripe_account) AND i.intent_id=sqlc.arg(intent_id)::text
 AND r.amount IN (0,sqlc.arg(amount)::bigint)
 AND (r.refund_id=sqlc.arg(refund_id)::text
  OR (r.refund_id IS NULL AND r.idempotency_key::text||'-'||r.attempt::text=sqlc.arg(refund_key)::text));

-- A status only moves forward, so a late or repeated report changes nothing.
-- name: SettleStripeRefund :one
UPDATE stripe_refund_operations SET
 status=sqlc.arg(status), failure=sqlc.narg(failure), refunded=sqlc.arg(refunded),
 refund_id=coalesce(sqlc.narg(refund_id),refund_id)
WHERE workspace_id=sqlc.arg(workspace_id) AND operation_id=sqlc.arg(operation_id) AND attempt=sqlc.arg(attempt)
 AND array_position(ARRAY['queued','pending','succeeded','failed'],status)<array_position(ARRAY['queued','pending','succeeded','failed'],sqlc.arg(status)::text)
RETURNING *;
