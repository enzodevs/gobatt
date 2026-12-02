# Evaluate a feature flag

Start with the stdlib. A flag is a typed field on a battery or app `Config`, read with `internal/platform/env` at boot, with a default that is safe when the variable is absent (`r.Bool("FEATURE_EXPORTS", false)`). Pass the value to the constructor that needs it; never read the environment inside a handler.

When a flag must change without a deploy or differ per workspace, add an app migration with a `feature_flags(workspace_id uuid NULL, name text, enabled bool, PRIMARY KEY …)` table and one sqlc query that prefers the workspace row over the global row. Read it per request, scoped by the session's workspace. Keep personal data out of flag rows.

When percentage rollouts, audit history or a vendor dashboard become real requirements, adopt the curated escalation `github.com/open-feature/go-sdk` at the lockset pin (`gobatt show flags`); it is not drift. A hosted provider package is off-catalog drift.

## Verification

Table-test the default, an explicit on/off value, a malformed value (boot fails naming the variable), and the workspace override against the global row. Run `gobatt check`.
