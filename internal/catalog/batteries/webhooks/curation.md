# Curation review, 2026-12-01

## 14. Webhooks — ADOPT · signed delivery/ingress battery

Implement the **Standard Webhooks v1 symmetric scheme** with `crypto/hmac` and `crypto/sha256` in `signature.go` (about 60 lines). The battery verifies the original bytes and signed headers before parsing, enforces a five-minute timestamp window, accepts a space-separated signature list for key rotation, and persists a unique message ID to make retries harmless.
- **Why no package:** the reference library [`standard-webhooks/libraries`](https://github.com/standard-webhooks/standard-webhooks) is a thin HMAC wrapper. The stdlib covers it in a few dozen lines (v0.2 stdlib-first rule). `signature_test.go` pins the reference known-answer vector, so drift from the specification fails the gate.
- Provider-specific verifiers (e.g. Stripe's) are required for other wire formats. [Svix](https://www.svix.com/) can own delivery/retries/observability at service cost.
- Risk: key rotation, clock skew and outbound destinations. Restrict egress to approved endpoints; track delivery attempts separately from successful application processing.
