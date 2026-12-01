# Changelog

## 0.1.10

- `gobatt prefetch` warms one battery selection instead of every combination. It accepts the `--core-only` and `--with` flags of `new`. Without flags it uses the current project’s batteries. An offline failure names the exact prefetch command to run.
- The heavy acceptance suite and the lockset refresh tooling left the repository. They remain at tag v0.1.9.
- Duplicate mascot animations were removed.

## 0.1.9

- Documentation and artwork only. The lockset stays at 2026.11.9.
- New README with a recorded demo and the battery mascots.
- `go install` no longer downloads the README artwork: `brand/` and `docs/readme/` are kept out of the module zip.

## 0.1.8

- The generated gate now inherits the host’s `CI` setting. Projects created or updated on CI runners can regenerate their TypeScript contracts without pnpm prompting for a terminal. [Lockset 2026.11.9](internal/catalog/locksets/2026.11.9.json)
- Pushes and pull requests run the toolkit gate with `scripts/check.sh`. The acceptance suite is dormant.

## 0.1.7 · pre-release

- Generate an owned Go and PostgreSQL backend with workspace auth, OpenAPI and TypeScript contracts. The scaffold receives its first commit after the full gate passes.
- Install and remove code batteries, browse extension recipes, and record off-catalog dependency decisions in Git.
- Preview lockset updates and merge them against pristine snapshots. Product code has its own registration hook and SQL directories.
- Check gate integrity, lint and nil flows, race-test coverage, called vulnerabilities and HTTP/SSE behavior. Agent-facing commands expose JSON results and stable exit codes.

The lockset records the pins and tested combinations for this version. [Lockset](internal/catalog/locksets/2026.11.8.json)
