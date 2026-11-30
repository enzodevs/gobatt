![gobatt mascot holding a battery](brand/gobatt-banner.jpg)

# gobatt

Batteries for Go backends. Gobatt generates an application you own, with explicit Go constructors, PostgreSQL migrations, OpenAPI and TypeScript contracts, a project-local agent skill, and a locked quality gate.

Build from this checkout with Go 1.27.4. The release module path is a placeholder pending the owner's distribution decision.

```sh
go install ./cmd/gobatt
gobatt list
gobatt new acme --module example.com/acme --with ai,rag
cd acme
scripts/dev.sh
```

New projects include password authentication, transactional email and River jobs by default. Use `--core-only` to start with sessions and workspace authorization. The server runs with the fake model in local development. The gate uses disposable test databases and checks generated contracts, lint, NilAway, race tests, coverage, vulnerabilities and HTTP/SSE behavior before the scaffold receives its first commit.

## Project commands

| Command | Behavior |
| --- | --- |
| `gobatt list` | List battery names, kinds, status and requirements. |
| `gobatt show <battery>` | Show pinned versions, license, copied files, recipe paths and curation evidence. |
| `gobatt add payments` | Install the battery and its requirements in a clean project. Both gates run before publication. |
| `gobatt remove payments` | Remove code and keep migrations and data. Add `--drop-data` to generate a down migration for review. |
| `gobatt doctor` | Check binary and toolchain compatibility, embedded gate hashes, project files, dependency drift and vulnerabilities. |
| `gobatt check` | Run the verified project gate. |
| `gobatt upgrade --check` | Show bundled lockset changes and untested drift. |
| `gobatt upgrade` | Merge changes against pristine snapshots. Resolve conflicts and run `--continue`, or use `--abort`. |
| `gobatt prefetch` | Warm module, image, Node and vulnerability caches for offline work. |

Use `--json` with any command. Read the result from stdout and phase updates from stderr. A failed gate reports the failing steps and the full log path. Exit codes are 0 for success, 1 for an operational failure, 2 for usage or preconditions, 3 for gate findings and 4 for unresolved upgrade conflicts.

Development requires Go, Git, Docker Compose v5, sqlc, golangci-lint, govulncheck, pnpm, Python 3, jq and ripgrep. The gate builds the pinned NilAway with the project toolchain. Set `GOBATT_OFFLINE=1` after prefetching to use cached dependencies and the local vulnerability database. Use `docker compose down` to stop a development stack.

Run `scripts/check.sh` for the toolkit gate and `python3 tests/acceptance.py` for the release matrix. The validator procedure is in [tests/validator.md](tests/validator.md).

## License and artwork

The toolkit uses MIT. Battery and template material copied into generated projects is additionally available under MIT-0. Dependencies retain their own licenses.

The mascot adapts the Go Gopher by Renee French. [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
