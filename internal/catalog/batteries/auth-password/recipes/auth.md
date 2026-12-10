# Accounts, registration and login

Set options in `configure` in `cmd/server/app.go`; do not edit `internal/password`. Invitations have their own recipe, `invitations.md`.

## Registration

`POST /api/auth/register` answers 204 for every address, free or taken, after the same work. The owner learns by mail: a new account gets a confirmation link, an existing one a notice (once a day). **A new account cannot sign in until its link is opened**, and login answers the same 401 until then: show "check your mail" after registering, never "this address is taken". Registering again mails a new link with the new password; a password reset confirms the address too. Tests that need a signed-in person use `testdb.SignIn`; seeds write `password.Encode` through `SetPassword`, which needs no confirmation.

- `options.ClosedRegistration = true` refuses accounts nobody invited, through passwords and OIDC alike (403 `auth.registration_closed`). Close registration with this, not with an error from `Provision`: that error answers 409 for a free address only.
- `options.Provision` runs in the signup transaction, for passwords and OIDC (default: a personal workspace). It does not run for an invitation.

## Mail

`options.AccountEmail` returns a subject and introduction for `verify`, `reset` and `registered`; `options.InvitationEmail` does it for a named workspace. The worker appends the private link. Links use `PUBLIC_URL`; a product with several hosts follows the core `verified-host` recipe, so each link leads back to the host the request came through.

`ACCOUNT_EMAIL_KEY` must be the same 32 random bytes in hex on every instance and after every restart; local scaffolds generate one in `.env`.

## Login limits, and what they do not stop

Ten wrong passwords in 15 minutes stop one network address from trying one account, 300 stop it altogether. 200 attempts from anywhere stop every network the owner has not signed in from in 30 days. A correct login or a completed reset clears the count. So someone who knows only an address cannot keep its owner out. What remains:

- Someone on the owner's own network (the same office or school address) can use up that network's ten tries. Another network or a reset still works.
- An attacker with many addresses can hold the ceiling, and spend the 20 reset mails an hour; an owner on a new network then waits or uses one of those mails.
- Whoever registers an address first chooses its password until the owner registers, resets or is invited: people must not open a link they did not ask for.
- Behind a proxy all of this needs `TRUSTED_PROXIES`, or everyone counts as one network.

## Change the battery

In `internal/password/tokens.go`, bind each grant to its purpose and credential epoch, store a digest and an expiration, and lock the owner before consuming it; change the password and end sessions in one transaction. Whatever runs before a password check must not depend on the account existing: `TestAnswersDoNotRevealAccounts` counts the hashes. Run `gobatt check`.
