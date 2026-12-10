# Accounts, registration and login

Set options in `configure` in `cmd/server/app.go`; do not edit `internal/password`. To let members invite people, copy `invitations.md`.

## Registration

`POST /api/auth/register` answers 204 for every address, free or taken, after the same work, and changes nothing on a taken one. The owner learns by mail: a new account gets a confirmation link, an existing one a notice (once a day). Never show "this address is taken".

**By default a new account signs in at once**: post the same credentials to login. This leaves a leak: registering an address and then signing in with that password succeeds only if the address was free, so anyone can learn whether it has an account, at the price of creating one. `options.RequireVerifiedEmail = true` closes it: a new account then signs in only after its link is opened, and login answers the same 401 until then, so show "check your mail". Registering again mails a new link with the new password; a reset confirms the address too. Turning it on locks out nobody who already has an account.

- `options.ClosedRegistration = true` refuses public registration, through passwords and OIDC alike (403 `auth.registration_closed`). Close it with this, not with an error from `Provision`, which answers 409 for a free address only.
- `options.Provision` runs in the signup transaction, for passwords and OIDC (default: a personal workspace).

## Mail

`options.AccountEmail` returns a subject and introduction for `verify`, `reset` and `registered`; the worker appends the private link. Links use `PUBLIC_URL`; with several hosts, follow the core `verified-host` recipe.

`ACCOUNT_EMAIL_KEY` must be the same 32 random bytes in hex on every instance and after every restart; local scaffolds generate one in `.env`.

## Login limits

`options.LoginLimits` holds them all; a zero field keeps its default:

```go
o.LoginLimits = password.LoginLimits{
	PerNetwork: 10,  // attempts by one network on one address
	PerAddress: 200, // by all networks on one address, except known ones
	AnyAddress: 300, // by one network on all addresses: each costs a hash
	Window:     15 * time.Minute,
	Remember:   30 * 24 * time.Hour, // a network stays known after a login
}
```

A login or a completed reset clears an address's count, so someone who knows only the address cannot keep its owner out. What remains:

- Someone on the owner's own network (one office, one school) can use up its tries. Another network or a reset still works: raise `PerNetwork` if many people share one.
- An attacker with many networks can hold `PerAddress` and spend the 20 reset mails an hour; an owner on a new network waits.
- Whoever registers an address first chooses its password until the owner resets it: people must not open a link they did not ask for.
- Behind a proxy all of this needs `TRUSTED_PROXIES`, or everyone is one network.

## Change the battery

In `internal/password/tokens.go`, bind each grant to its purpose and credential epoch, store a digest and an expiration, and lock the owner before consuming it. Work before a password check must not depend on the account existing: `TestAnswersDoNotRevealAccounts` counts the hashes. Run `gobatt check`.
