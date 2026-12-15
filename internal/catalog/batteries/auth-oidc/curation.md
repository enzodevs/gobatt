# Curation review, 2026-11-30

## OIDC / OAuth — ADOPT go-oidc + x/oauth2 · federated-login battery

- [`github.com/coreos/go-oidc/v3 v3.21.0`](https://proxy.golang.org/github.com/coreos/go-oidc/v3/@v/v3.21.0.info) · 2026-09-01 · Go ≥1.25.0 · Apache-2.0. [Repo](https://github.com/coreos/go-oidc): 2510 stars; commit 2026-09-01; issues 18/211 open/closed, 1 closed since Oct 31. [Scorecard](https://api.securityscorecards.dev/projects/github.com/coreos/go-oidc): 4.1 (2026-11-30).
- [`golang.org/x/oauth2 v0.38.0`](https://proxy.golang.org/golang.org/x/oauth2/@v/v0.38.0.info) · 2026-11-06 · Go ≥1.26.0 · BSD-3-Clause. [Repo](https://github.com/golang/oauth2): 5911 stars; commit 2026-11-06; issues 36/383 open/closed, 0 closed since Oct 31. [Scorecard](https://api.securityscorecards.dev/projects/github.com/golang/oauth2): 3.8 (2026-11-16).

Since 0.7 GitHub is served by `x/oauth2` and its REST API, and Apple by a client secret signed with go-jose. Use discovery and `IDTokenVerifier` for issuer/audience/signature/expiry; bind one-time state, nonce and PKCE verifier to the initiating browser session, verify nonce explicitly, key accounts by `(issuer, subject)`. A provider outage affects login; link a matching address only when the provider runs that mailbox ([Google on `email_verified` and `hd`](https://developers.google.com/identity/gsi/web/guides/verify-google-id-token)). [OIDC verifier](https://pkg.go.dev/github.com/coreos/go-oidc/v3/oidc#IDTokenVerifier).

`x/oauth2` alone exchanges codes but does not verify OIDC identity. [Goth](https://github.com/markbates/goth) buys provider-specific adapters at a larger surface than one standards-based integration.
