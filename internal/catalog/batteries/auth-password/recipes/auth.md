# Accounts, registration and login

Set options in `configure` in `cmd/server/app.go`; do not edit `internal/password`. To let members invite people, copy `invitations.md`.

## Registration

`POST /api/auth/register` answers 204 for every address, free or taken, after the same work, and changes nothing on a taken one. The owner learns by mail: a new account gets a confirmation link, an existing one a notice (once a day).

**By default a new account signs in at once**: post the same credentials to login. Two risks remain. Registering an address and then signing in with that password succeeds only if the address was free, so anyone can learn whether it has an account, at the price of creating one. And whoever registers an address first chooses its password until the owner resets it, so people must not open a link they did not ask for.

**`options.RequireVerifiedEmail = true` closes both.** A new account has no password until its mailed link is opened, and the page there asks for one:

- Sign-up: ask for the address only. The body still needs a `password`; send a random one, which is not kept. Then show "check your mail, only the newest link works".
- `POST /api/auth/verify` with `{token}` answers 422 `auth.password_required`; post `{token, password}`. The link is not spent until then. The `web` battery's page does this.
- Login answers the same 401 until the link is opened. Registering again mails a new link.
- Accounts that exist when you turn it on are not affected.

**Other options**

- `options.ClosedRegistration = true` refuses public registration, through passwords and OIDC alike (403 `auth.registration_closed`). Close it with this, not with an error from `Provision`, which answers 409 for a free address only.
- `options.Provision` runs in the signup transaction, for passwords and OIDC (default: a personal workspace).

## A signed-in person

- `POST /api/auth/password` `{password}` sets a first password or a new one. It needs a recent proof (403 `auth.proof_required`) and an address (409 `auth.email_required`). A change signs out every other session and ends the API tokens.
- `POST /api/auth/prove/password` `{password}` is that proof, or a second step.
- A reset also gives a first password to someone who signs in another way, and removes passkeys and connected accounts with another address.

## Mail

`options.AccountEmail` returns a subject and introduction for `verify`, `reset` and `registered`; the worker appends the private link. Without it all three are in English. Links use `PUBLIC_URL`; with several hosts, follow the core `verified-host` recipe, and name the host or pick its language with `AccountEmailFor` instead:

```go
options.AccountEmailFor = func(ctx context.Context, purpose string) (subject, intro string) {
    return product.AccountMail(httpx.Origin(ctx), purpose) // "https://school.example", or "" for PUBLIC_URL
}
```

`ACCOUNT_EMAIL_KEY` must be the same 32 random bytes in hex on every instance and after every restart; local scaffolds generate one in `.env`.

## Limits

Login, registration, reset and mail limits, how long links work, and what the battery stores about people: `limits.md`.

## Change the battery

In `internal/password/tokens.go`, bind each grant to its purpose and credential epoch, store a digest and an expiration, and lock the owner before consuming it. Work before a password check must not depend on the account existing: `TestAnswersDoNotRevealAccounts` counts the hashes and `TestResetRequestsLookAlike` the statements. Run `gobatt check`.
