---
name: gobatt
description: Extend and maintain this generated Go backend.
metadata:
  gobatt-version: "@@version@@"
  lockset: "@@lockset@@"
---
Run `gobatt list` to find a capability and its installation status. Use `gobatt show <battery>` for versions, files and recipe paths.

- For a code battery, run `gobatt add <battery>` if needed; it needs a clean tree and commits its own change. Use the extension hooks in its project recipe in `.agents/skills/gobatt/recipes/<battery>/`.
- For a recipe-only entry, follow the recipe directly. When the recipe names a curated escalation package, add it at the version `gobatt show` prints; it needs no trailers and is not drift.
- For an off-catalog dependency, end its commit message with a blank line and these five trailers. Replace the prompts with evidence. Run `gobatt doctor` to inspect untested drift.

```text
Dependency-Role: <module and why it meets the product need>
Dependency-License: <license and source>
Dependency-Maintenance: <dated release or maintainer evidence and adoption>
Dependency-Alternative: <alternative considered and why it falls short>
Dependency-Risks: <concrete limitations or security and correctness risks>
```

For who may sign in, second steps and a sign-in method of your own (`sign-in`), codes an organisation hands out (`access-code`), devices and other callers that are not users (`callers`), organisations as customers and company SSO (`business-customers`), app commands, demo seeds and test factories, cursor pagination, product roles and policies, bulk SQL, verified-host selection, error codes, HTTP defaults (content policy, timeouts) or secrets and settings, use the matching recipe in `.agents/skills/gobatt/recipes/core/`. These need no battery installation.

Keep batteries product-neutral. Wire features in `cmd/server/app.go`, keep services in `internal/<product>/`, and put product SQL in `internal/db/{migrations,queries}/app/`. Edit battery-owned files only if no hook fits. Explain the missing hook in that commit. Run `gobatt check` before committing.
