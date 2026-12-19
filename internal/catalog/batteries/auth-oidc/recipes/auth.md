# Google, GitHub, Apple or another provider

Each provider is on when its client ID is set, in `.env`. Register `PUBLIC_URL/api/auth/<slug>/callback` at the provider: one address, however many hosts the product answers at. A sign-in begun at a host the product verified (core `verified-host` recipe, `httpx.WithOrigin`) passes through that address and ends at the host it began at, with the session there, when that host is under a domain you serve yourself: set `options.SignInDomain = "example.com"` in `configure` for `school.example.com` (default: the host of `PUBLIC_URL`). At a customer's own domain a provider sign-in fails, on purpose: whoever controls that DNS could sign in as anyone. Send those people to a host of yours.

| Provider | Settings |
|---|---|
| Google (default) or any OpenID issuer | `OIDC_ISSUER`, `OIDC_SLUG`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET` |
| GitHub, slug `github` | `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET` |
| Apple, slug `apple` | `APPLE_CLIENT_ID` (Services ID), `APPLE_TEAM_ID`, `APPLE_KEY_ID`, `APPLE_PRIVATE_KEY_FILE` |

More of them: `r.Providers.RegisterProvider` in `options.Start` (core `business-customers` recipe). Run `scripts/gen.sh` after changing `OIDC_SLUG`.

**In a browser**
- Sign in: a plain link to `/api/auth/google?next=/path`. `GET /api/auth/providers` lists the slugs.
- Add one to the signed-in account, or prove who is there: `POST /api/auth/providers/{provider}/go` `{purpose: "connect"|"prove", next}`, then send the browser to `url`. A provider may confirm without asking anything, so a proof by it is worth what its own session is worth.
- Failures come back as `next?auth_error=<code>`.
- `GET /api/auth/identities` lists, `DELETE /api/auth/identities/{identity}` disconnects.

**Whose account opens?** The one the identity is connected to. On a first visit: a new account, or the one that has the address, if the provider runs that mailbox (Gmail, Google Workspace, or `OIDC_TRUST_EMAIL=true` for your own directory). Any other match answers `auth.account_exists`: the person signs in as before, then connects the provider. An address the provider did not verify is not stored.

`options.Identity` changes that: it runs at each sign-in with the verified claims and returns the account, `uuid.Nil` for the rules above, or a refusal. `options.ClosedRegistration` and `options.Provision` work as with the others.

**Apps** (Android, iOS): see `native.md`.

Not tested here against the real Apple, GitHub or Entra: try each once with your credentials.
