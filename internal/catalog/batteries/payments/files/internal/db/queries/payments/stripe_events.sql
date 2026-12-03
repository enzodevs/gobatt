-- name: AcceptPaymentsEvent :execrows
INSERT INTO stripe_events(workspace_id,event_id,kind,payload) VALUES ($1,$2,$3,$4)
ON CONFLICT(workspace_id,event_id) DO NOTHING;
-- name: ProcessPaymentsEvent :execrows
UPDATE stripe_events SET processed_at=now() WHERE workspace_id=$1 AND event_id=$2 AND processed_at IS NULL;

-- name: LockStripeEvent :one
SELECT * FROM stripe_events WHERE workspace_id=$1 AND event_id=$2 AND processed_at IS NULL FOR UPDATE;

-- name: PaymentOperationByIntent :one
SELECT * FROM stripe_intent_operations WHERE stripe_account=$1 AND intent_id=sqlc.arg(provider_id)::text;
