# Decide who signs in, and write your own way in

Installed sign-in batteries share one account: whatever proves the person opens it. Your rules go in `configure`, not in the batteries.

**Refuse, audit, ask for a second step.** `options.SignIn` runs at every sign-in, in the transaction that accepts it:

```go
o.SignIn = func(ctx context.Context, tx pgx.Tx, in *auth.SignIn) error {
	p, err := sqlc.New(tx).SignInPolicy(ctx, in.User.ID) // your table
	if err != nil {
		return err
	}
	if p.Suspended {
		return errSuspended // a problem.Define code
	}
	if p.Strict && in.Method == "password" {
		in.Then = []string{"passkey", "code"} // any one of them
	}
	return sqlc.New(tx).LogSignIn(ctx, sqlc.LogSignInParams{UserID: in.User.ID, Method: in.Method})
}
```

While `Then` waits, every operation answers 403 `auth.second_step_required`, except those with `auth.HalfSignedIn`: `/api/auth/prove/...` and `GET /api/auth/methods`. A refusal rolls back what you wrote, so log refusals through the pool. `Then` must be something the person has, or they are locked out: check it first.

**A new method** (phone code, badge and PIN, [access-code](access-code.md)): check the proof in your own `auth.Public` operation, then return `s.Auth.Enter(ctx, user.ID, user.CredentialEpoch, "phone")`. As a second step or a repeated proof, take the user from `s.Auth.HalfUser(ctx)` and call `s.Auth.Prove(ctx, "phone")`. Register it with `s.Auth.Offer("phone", ready)` in `options.Start`, so it counts as a way in. Keep all of these:

- Store digests of secrets, not secrets; spend them in one statement (`DELETE ... RETURNING`).
- Limit guesses per account and per `httpx.Client(ctx)` before checking. Four to six digits need a low daily limit: 10 a day per account.
- Answer the same for an unknown person as for a wrong secret, and do the same work.
- `password.Encode` and `password.Verify` hash passwords, not PINs.

**Sensitive changes:** embed `auth.Proved` in the input. Older than `options.ProofWindow`, the proof must be repeated (403 `auth.proof_required`).

**Marks of your own in the session** (support staff entering as a customer) end at the next sign-in. What a visitor had before signing in stays.

**Accounts by email domain:** never join someone to a customer in `options.Provision` by the address's domain. It also runs for addresses nobody confirmed. Do it in `options.SignIn`, when `in.User.VerifiedAt.Valid`.

## Verification

Test each rule through `accounts.Handler` with `accounts.SignIn` set: the refused person has no session, the second step blocks an ordinary operation until proved, and the next person at that browser inherits nothing.
