# Curation review, 2026-11-30

## 6. Payments — ADOPT · Stripe battery

Use **stripe-go**, preferably with hosted Checkout and Customer Portal. Store provider IDs and process verified, deduplicated webhook events; a browser redirect is not proof of payment.
- **Evidence:** [`github.com/stripe/stripe-go/v87` v87.2.0](https://proxy.golang.org/github.com/stripe/stripe-go/v87/@v/v87.2.0.info) (2026-11-19; Go ≥1.24). [MIT; 2,653 stars; last commit 2026-11-26](https://github.com/stripe/stripe-go); [issues 8 open / 2 closed](https://github.com/stripe/stripe-go/issues). OSV 0; [Scorecard 8.3](https://api.securityscorecards.dev/projects/github.com/stripe/stripe-go).
- [Direct REST](https://docs.stripe.com/api): more ownership of versioning, signatures and error decoding. A payment-provider abstraction is premature until there is a second settlement model.
- Risk: paid provider, API-version and major-module churn. Pin the API/event contract, supply idempotency keys for mutations, and reconcile out-of-order events.
