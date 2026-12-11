# Use an OIDC provider

Set `OIDC_ISSUER` to the provider's HTTPS discovery issuer, including its realm path. Set `OIDC_SLUG` to a lowercase route segment and supply `OIDC_CLIENT_ID` and `OIDC_CLIENT_SECRET`. Register `PUBLIC_URL/api/auth/<slug>/callback` at the provider. Run `scripts/gen.sh` with the same issuer and slug to regenerate the client contract. Google is the default and accepts the legacy Google credential variables.

The callback consumes the browser-bound state once, verifies PKCE, nonce and verified email, and looks up the identity by the verified provider's issuer and subject. `options.ClosedRegistration` refuses a first login; known identities still sign in. `options.Provision` in `cmd/server/app.go` runs in the transaction that creates the account.
