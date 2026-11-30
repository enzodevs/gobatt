---
name: gobatt
description: Extend and maintain this generated Go backend.
metadata:
  gobatt-version: "@@version@@"
  lockset: "@@lockset@@"
---
Run `gobatt list` to find a capability and its installation status. Use `gobatt show <battery>` for versions, files and recipe paths.

- For a code battery, run `gobatt add <battery>` if needed. Use the extension hooks in its project recipe in `.agents/skills/gobatt/recipes/<battery>/`.
- For a recipe-only entry, follow the recipe directly.
- For an off-catalog dependency, propose it in the commit message with evidence on correctness, maintenance, license, adoption, alternatives and risks. Run `gobatt doctor` to inspect untested drift.

Keep batteries product-neutral. Wire features in `cmd/server/app.go`, keep services in `internal/<product>/`, and put product SQL in `internal/db/{migrations,queries}/app/`. Edit battery-owned files only if no hook fits. Explain the missing hook in that commit. Run `gobatt check` before committing.
