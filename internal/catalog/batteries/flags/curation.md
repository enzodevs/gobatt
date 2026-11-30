# Curation review, 2026-11-30

## 12. Feature flags — ADOPT · flags battery

Use **OpenFeature Go SDK** when runtime targeting/rollouts are required. Inject a client, use its in-process [memory provider](https://pkg.go.dev/github.com/open-feature/go-sdk/openfeature/memprovider) in tests and small deployments; choose a remote provider only for an actual control plane.
- **Evidence:** [`github.com/open-feature/go-sdk` v1.20.0](https://proxy.golang.org/github.com/open-feature/go-sdk/@v/v1.20.0.info) (2026-10-24; Go ≥1.26.0). [Apache-2.0; 257 stars; last commit 2026-11-29](https://github.com/open-feature/go-sdk); [issues 37 open / 4 closed](https://github.com/open-feature/go-sdk/issues). OSV 0; [Scorecard 7.6](https://api.securityscorecards.dev/projects/github.com/open-feature/go-sdk).
- Static typed config is enough for deployment-wide switches. [flagd](https://flagd.dev/) is an open provider option for centrally managed evaluation, not a required sidecar. Vendor SDKs directly couple generated calls to that vendor.
- Risk: a stale or unavailable provider; specify fallback values, avoid PII in evaluation context, remove expired flags. Never use a flag as an authorization check.
