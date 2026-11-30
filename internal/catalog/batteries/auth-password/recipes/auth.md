# Extend account recovery

In internal/password/tokens.go, bind each grant to its purpose and credential epoch. Store a digest and expiration. Acquire the owner lock before consuming a grant. Use the same transaction to change the password and invalidate existing sessions.

Extend TestAccountLifecycle and TestConcurrentRecovery with an expired grant, a replay, and competing requests. Run `gobatt check`.
