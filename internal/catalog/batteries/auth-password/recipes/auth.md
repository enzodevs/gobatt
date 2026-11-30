# Extend account recovery

In internal/password/tokens.go, bind each grant to its purpose and credential epoch. Store a digest and expiration. Acquire the owner lock before consuming a grant. Use the same transaction to change the password and invalidate existing sessions.

Extend TestAccountLifecycle and TestConcurrentRecovery with an expired grant, a replay, and competing requests. Run `gobatt check`.

Set ACCOUNT_EMAIL_KEY to a persistent 32-byte random hex secret in production. Local scaffolds provision it in the private .env. Retain it across worker restarts for stable verification and recovery links.

In `cmd/server/app.go`, set `options.Provision` in `configure` to join the new user to an invited workspace using the supplied transaction. Return an error to roll back signup. Password and OIDC use the same function. Set `HideWorkspaceRoutes` to omit workspace browsing from the HTTP API and its contract.

For recovery and verification mail, set `options.AccountEmail` in `configure` to return a subject and introduction. The worker appends the private fragment link.
