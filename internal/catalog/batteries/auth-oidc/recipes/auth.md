# Extend OIDC login

In internal/oidcauth/google.go, keep discovery and verifier scoped to the configured issuer. Store state, nonce, and PKCE in the session before redirect. Consume them once on callback. Bind accounts by verified issuer and subject.

Extend TestGoogleBinding with the new claim and a provider response lacking it. Run `gobatt check`.
