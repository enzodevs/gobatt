# Curation review, 2026-11-30

## 14. Webhooks — ADOPT · signed delivery/ingress battery

Use the **Standard Webhooks Go library**. Import `github.com/standard-webhooks/standard-webhooks/libraries/go`, but pin the **`/libraries` module**, not the repo root tag. Verify the original bytes and signed headers before parsing; persist a unique message ID to make retries harmless.
- **Evidence:** [`github.com/standard-webhooks/standard-webhooks/libraries` v1.3.0](https://proxy.golang.org/github.com/standard-webhooks/standard-webhooks/libraries/@v/v1.3.0.info) (tag 2026-11-17; Go ≥1.21.0). [Apache-2.0; 1,823 stars; last commit 2026-11-23](https://github.com/standard-webhooks/standard-webhooks); [issues 26 open / 27 closed](https://github.com/standard-webhooks/standard-webhooks/issues). OSV 0; [Scorecard 5.5](https://api.securityscorecards.dev/projects/github.com/standard-webhooks/standard-webhooks).
- Provider-specific verifier (e.g. Stripe's) is required for other wire formats. [Svix](https://www.svix.com/) can own delivery/retries/observability at service cost. The signing library itself does not deliver, persist, or authorize a webhook.
- Risk: key rotation, clock skew and outbound destinations. Restrict egress to approved endpoints; track delivery attempts separately from successful application processing.
