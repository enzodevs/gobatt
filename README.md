<p align="center"><img src="brand/mascot-1-anim.webp" width="260" alt="A waving Go gopher in a battery suit"></p>

<h1 align="center">gobatt</h1>
<p align="center"><strong>Batteries for agent-built Go backends.</strong><br>
Generate a backend you own. Give your agent a working example, a place to add product code, and a gate it can run before committing.</p>

<p align="center">
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27-007d86?style=flat-square" alt="Go 1.27"></a>
  <a href="https://pkg.go.dev/github.com/enzodevs/gobatt"><img src="https://img.shields.io/badge/pkg.go.dev-reference-007d86?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go reference"></a>
  <a href="https://github.com/enzodevs/gobatt/releases"><img src="https://img.shields.io/github/v/tag/enzodevs/gobatt?style=flat-square&amp;label=release&amp;color=2fbf71" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-314348?style=flat-square" alt="MIT license"></a>
  <a href="https://github.com/enzodevs/gobatt/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/enzodevs/gobatt/ci.yml?style=flat-square&amp;label=CI" alt="Toolkit CI"></a>
  <a href="internal/catalog/core/.agents/skills/gobatt/SKILL.md"><img src="https://img.shields.io/badge/agent%20skill-SKILL.md-495f94?style=flat-square" alt="Project-local agent skill"></a>
</p>
<p align="center">
  <a href="#-quick-start">Quick start</a> · <a href="#-does-it-work">Evidence</a> ·
  <a href="#-batteries">Batteries</a> · <a href="#-the-gate">Gate</a> ·
  <a href="#-how-it-stays-yours">Ownership</a> · <a href="#-commands">Commands</a>
</p>

An agent can write Go that compiles and still ship a nil dereference, swallow an error, or return another tenant’s row. A webhook can acknowledge an event before its transaction commits. The compiler sees valid Go in every case. gobatt checks the error paths with analyzers and exercises the service boundaries with real tests.

- **A working backend on the first commit.** gobatt wires Go constructors, PostgreSQL migrations, sqlc queries and HTTP handlers, generates OpenAPI and TypeScript contracts, and runs the full project gate before publishing the scaffold.
- **Batteries you can read and change.** Add an AI agent endpoint, retrieval, payments or durable jobs as Go source in your repository. The project-local agent skill points to each battery’s extension hooks and tests.
- **Authorization you cannot forget.** Every route’s input type declares who may call it. A route without that decision does not compile.
- **One verdict for the agent and CI.** A failed check names the step and prints a bounded finding. The full log stays on disk. The CLI verifies the gate against the lockset embedded in its binary.

## 🎬 Demo

<p align="center"><img src="docs/readme/demo.gif" width="100%" alt="A chat and RAG scaffold passes its first gate. A plan lookup returns nil, nil and fails nilnil. Removing the lint rule fails integrity. Returning a missing-plan error passes all 14 steps."></p>

Recorded with gobatt 0.1, whose catalog still had `chat` and `rag`. Each verdict comes from the CLI. [Demo source](docs/readme/demo.py)

## ⚡ Quick start

<img align="right" src="brand/mascot-2.png" width="84" alt="">

Use Go **1.27.5**, Git, a running Docker Engine 25 or newer with Compose v5, sqlc, golangci-lint, govulncheck, Node with pnpm, Python 3, jq and ripgrep. The generated gate builds its pinned NilAway analyzer. CI’s host-tool installer takes its versions from the lockset. [Tool installer](scripts/install-tools.sh) · [CI setup](.github/workflows/ci.yml)

Install the CLI:

```sh
go install github.com/enzodevs/gobatt/cmd/gobatt@latest
```

```sh
gobatt new acme --module example.com/acme --with ai,retrieval
cd acme
scripts/dev.sh
```

The default includes password auth, transactional mail and durable jobs on DBOS. `--core-only` starts with sessions, API tokens and workspace authorization. The local agent endpoint uses a deterministic fake model. Stop the server with Ctrl-C and run `docker compose down` to stop its services.

### Inside a monorepo

From an existing checkout, run `mkdir -p backend && gobatt new backend/api --module example.com/backend/api`. The scaffold commit belongs to the enclosing repository. Run `gobatt check`, `add`, `remove` and `upgrade` from `backend/api`. Only that directory needs to be clean for mutations; staged and unstaged work elsewhere stays out of the commit. If Git would ignore scaffold files, `new` lists the missing paths and stops before publishing. Adjust the ignore rules and retry. During a pending upgrade, keep HEAD unchanged until you continue or abort.

`add`, `remove` and `upgrade` make their own commits in temporary worktrees that contain only the project. Preparing and committing a candidate there skips Git hooks (disabled `core.hooksPath`, including relative paths, and `--no-verify` for commits), even for a pending conflict snapshot. The gobatt gate still runs before publishing a verified change. `new` commits in the real checkout and runs its hooks.

If a hook rejects the `new` commit, the scaffold is already in the target directory and its files are staged. Do not rerun `new`. In that directory, inspect `git status -- .` and `git diff --cached -- .`, fix the cause, stage any fixes explicitly, rerun `gobatt check` and finish with `git commit --only -m "Scaffold gated Go backend" -- .`. To unstage instead, run `git restore --staged -- .` (on an unborn branch, `git rm -r --cached -- .`); this keeps the files on disk.

If HEAD moves during an upgrade, `--continue` refuses. `gobatt upgrade --abort` can still restore the pending paths when the committed project tree is unchanged (for example, another team committed outside it). If the project changed too, first back up your working files and staged changes, including any resolution, and note your current branch. In the same checkout, `git switch --detach <original-commit>` using the hash in the error, run `gobatt upgrade --abort`, then `git switch <your-branch>`. If Git refuses to switch, do not force it: preserve the conflicting local edits separately before retrying.

GitHub Actions only discovers workflows at the repository root. Copy `backend/api/.github/workflows/ci.yml` to `.github/workflows/api.yml` yourself. In the copy, add this alongside `runs-on` under `jobs.test`:

```yaml
defaults:
  run:
    working-directory: backend/api
```

Keep the checkout and tool setup steps, the service and package installation, `gobatt check` and the `always()` Compose cleanup. The default applies to every `run` step, not to `uses` steps. Review the root copy when the generated workflow changes.

## 📊 Does it work?

| What was exercised | What the repository records |
| --- | --- |
| Battery combinations | Lockset 2026.12.25 covers **core alone**, **retrieval with and without vector**, and **all 17 code batteries together**. [Recorded matrix](internal/catalog/locksets/2026.12.25.json) |
| Planted defects (0.1) | The harness requires rejection of **15 defects**. Ten alter battery behavior and must fail their named regression test and the gate. Five exercise NilAway, a missing sealed-interface case, `musttag`, `nilnil` and `recvcheck`. Examples include a corrupted chat replay and a RAG citation shifted by one page. The 0.1.7 release ran this harness. It is heavy, so it runs by hand outside the repository. [Acceptance harness at v0.1.9](https://github.com/enzodevs/gobatt/blob/v0.1.9/tests/acceptance.py) |
| Database compatibility (0.1) | **PostgreSQL 18.7 and 19.0** both passed the then job-queue schema, pgvector distance and PostGIS intersection checks on Linux amd64. The current lockset ships 19.0. [Matrix and versions](docs/decisions/0002-postgres.md) |
| Fresh agent (0.1) | The project reports a pass after **three rounds**. Using only the generated guidance, the agent had to build workspace-scoped bookmark search, prove isolation for identical titles, and justify an off-catalog phone library. Evaluation combines the gate with a human review of the query and tests. [Task and evaluation at v0.1.9](https://github.com/enzodevs/gobatt/blob/v0.1.9/tests/validator.md) |

## 🔋 Batteries

`gobatt list` shows kind, status and requirements. Code batteries install their dependencies recursively. Recipe-only entries ship guidance with every scaffold and leave implementation to the product.

| Kind | Status | Catalog entries |
| --- | --- | --- |
| Code · identity and infrastructure | ADOPT | `auth-password`, `auth-code`, `auth-passkey`, `auth-oidc`, `jobs`, `mail`, `blobs` |
| Code · models and documents | ADOPT | `ai`, `extract`, `vector`, `retrieval` |
| Code · events | ADOPT | `payments`, `webhooks`, `realtime` |
| Recipe only | ADOPT | `cache`, `chat`, `deploy`, `flags`, `geo`, `http-client`, `i18n`, `images`, `mcp`, `money`, `otel`, `pdf`, `quota`, `search`, `xlsx` |
| Recipe only | TRIAL | `sentry`, `test-plus` |
| On hold | HOLD | `search-bm25` |

- `ai`: Genkit provider config, a fake model, workspace-scoped tools and a streaming agent endpoint (`POST /api/agent`, AI SDK `useChat` body).
- `retrieval`: one `Retrieve` gateway over Postgres with full-text, vector and hybrid strategies, each also a model tool. It requires `ai`; full-text search uses plain Postgres, and the optional `vector` battery enables vector and hybrid search; `extract` (Apache Tika) turns uploads into text with citation spans.
- `realtime`: a change committed on one instance wakes open streams on all of them, over Postgres `LISTEN/NOTIFY`.
- `auth-password`, `auth-code` (a mailed code or link), `auth-passkey` and `auth-oidc` (Google, GitHub, Apple, any OpenID provider) open the same account and combine freely. A signed-in person adds and removes them after a fresh proof. `options.SignIn` decides who enters and asks for a second step.
- `blobs`: one bucket API for a local folder and S3, and direct browser uploads in parts on S3.
- `jobs`: DBOS Transact in your Postgres. Jobs enqueue inside your transaction; recurring work is one `jobs.Schedule` call; durable workflows and approvals are its `workflow` recipe.

Every code battery states how it behaves with several server instances. Run `gobatt show <battery>` for that, plus the exact files, recipes and pinned dependencies.

## 🚦 The gate

| Rust compiler guarantee or diagnostic | What gobatt checks in Go | Boundary |
| --- | --- | --- |
| Safe references and explicit optional values | NilAway follows nil flows in production code. `nilnil` flags a nil pointer paired with a nil error. | Static analysis covers common paths. Go still permits nil dereferences. |
| Unused `Result` produces a diagnostic | `errcheck`, `nilerr` and `errorlint` check ignored, lost and incorrectly wrapped errors. | A handled error can still trigger the wrong behavior. |
| Exhaustive enum matches | `gochecksumtype` checks sealed-interface type switches and `exhaustive` checks enum switches. | This applies to types and switches the analyzers recognize. |
| Ownership, borrowing and data-race freedom in safe Rust | `go test -race` observes concurrent execution. Resource linters catch selected unclosed HTTP bodies and SQL rows. | Go has no compile-time ownership or race check. Unexecuted paths can still race. |

A route registered without an authorization decision does not compile, and direct `huma` route registration fails lint. The full **14-step gate** also starts Compose, regenerates contracts to detect drift, checks build inclusion and formatting, audits lint suppressions, enforces coverage floors, runs an API smoke test (HTTP requests to a local server, no browser) and calls govulncheck. It verifies trusted scripts and config before execution. [Gate steps](internal/catalog/core/scripts/gate-check.sh) · [Lint policy](.golangci.yml)

### The gate alone

Any Go module can have this gate without the backend: a standard-library service, a CLI, a library. At its root:

```sh
gobatt gate      # writes the lint config, the gate scripts, gobatt.toml and a note in AGENTS.md
gobatt check     # 11 steps: no Compose, generated contracts or API smoke test
```

It needs Go, golangci-lint, govulncheck, Python 3, jq and ripgrep: no Docker, database or Node. The gate runs with a clean environment, so `GOFLAGS` or `GOVULNDB` in your shell cannot change its verdict. It compiles with `-trimpath`: a test that finds its files with `runtime.Caller` must open them relative to its package instead. The rules are the backend's, minus the two that name its HTTP packages. The whole gate applies from the first run: a skipped test fails, a file outside the build fails (a file for another operating system counts) and half of the statements must be covered, counting every test together: a suite of integration tests alone can pass. `gobatt gate` refuses to replace a `.golangci.yml` or script that is yours and commits nothing. After a new gobatt release, run it again to refresh the gate; `gobatt doctor` names a linter on your PATH that is not the pinned one. In CI, install gobatt at this release and the pinned tools, then run `gobatt check`: it verifies the gate files before it runs them, which `scripts/check.sh` alone does not.

## 🧩 How it stays yours

Wire handlers, jobs and tools in `cmd/server/app.go`: `configure` builds your service once, `options.Start` completes it with the running batteries and a context that ends at shutdown. Register routes with `auth.Get`/`Post`/… and an input that embeds `auth.Public`, `auth.SignedIn` or `auth.SessionOnly` or implements `Authorize`. Put domain code in `internal/<product>/`. Put product queries in `internal/db/queries/app/` and Goose migrations in `internal/db/migrations/app/`, with sequential IDs starting at 1000000. The generated skill and its battery recipes describe the available hooks. [Registration hook](internal/catalog/core/cmd/server/app.go.tmpl) · [Agent guidance](internal/catalog/core/AGENTS.md)

`gobatt.toml` records the installed batteries and lockset. `upgrade` performs a three-way merge using the pristine scaffold, your working version and the new template. Resolve conflicts and continue, or abort. `doctor` identifies local scaffold edits and dependency drift. Removing a battery retains its migrations and data. A minor release may break generated projects: gobatt 0.2 refuses projects generated by 0.1.x, which keep the 0.1 binary.

## 🧰 Commands

| Command | Use it to |
| --- | --- |
| `new DIR --module PATH [--with ai,retrieval]` | Create a gated project in a new or empty directory. |
| `gate` | Install or refresh the quality gate alone at the root of any Go module. No backend. |
| `list` · `show NAME` | Browse the catalog, then inspect one entry’s pins, files, recipes and curation. |
| `add NAME` · `remove NAME` | Change batteries in a clean project and commit the result. `remove --drop-data NAME` writes a down migration for review. |
| `check` · `doctor` | Run the verified gate, or inspect compatibility, local modifications, dependency drift and called vulnerabilities. |
| `upgrade --check` · `upgrade` | Preview or merge the bundled lockset. Resolve with `--continue` or roll back with `--abort`. |
| `prefetch [--core-only] [--with ai,retrieval]` | Warm Go, image, Node and vulnerability caches for one selection before setting `GOBATT_OFFLINE=1`. Without flags it uses the current project’s batteries. |
| `version` | Print the binary version and embedded lockset ID. |

**Agent interface (AXI).** Add `--json` to any command for one result object on stdout. Progress goes to stderr. The object’s `code` matches the process exit status. For a failure, read `summary` for the finding, suggested action and log path when available.

| Exit | Meaning |
| --- | --- |
| 0 | Success |
| 1 | Operational failure |
| 2 | Usage error or unmet precondition |
| 3 | Gate findings |
| 4 | Upgrade conflicts requiring resolution |

## 📌 Curation and lockset

Each catalog entry explains the dependency’s role, license, maintenance evidence, alternatives and risks. Some recipe-only entries also name a curated escalation package (circuit breakers, decimal, rollouts, a contended cache), pinned for when the stdlib recipe stops fitting. An off-catalog choice uses five commit trailers to record the same decision. The lockset pins the Go toolchain, modules, tools and service images alongside the tested battery matrix and trusted gate hashes. A new lockset ships only with a gobatt release. [Example curation](internal/catalog/batteries/ai/curation.md) · [Skill and trailers](internal/catalog/core/.agents/skills/gobatt/SKILL.md)

## 🧭 Limits

gobatt scaffolds new backends. The lockset records which combinations the release matrix exercised. The shipped tests cover the installed batteries and their contracts. Each product still needs its own authorization tests, migration review and deployment configuration. Multi-instance behavior is declared per battery but tested by hand. Local model tests exercise deterministic streams and tool behavior. Live provider behavior and billing need separate validation. An offline vulnerability check uses the database from the last prefetch.

## 🛠 Develop

```sh
go install ./cmd/gobatt
scripts/check.sh                       # toolkit gate
python3 docs/readme/demo.py --mp4 demo.mp4  # rebuild the GIF and keep an MP4
```

The demo renderer also needs npm and FFmpeg. The optional MP4 export uses FFmpeg’s libaom-av1 encoder. Changes to a gate rule belong with a case that demonstrates the behavior. [Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md) · [Security reporting](SECURITY.md)

## 📄 License and artwork

The toolkit uses MIT. Templates and battery material copied into generated projects are also available under MIT-0. Dependencies retain their own licenses. [Toolkit license](LICENSE) · [Template license](LICENSE-TEMPLATES)

The gobatt mascot adapts the Go Gopher by Renee French. The artwork adds a battery and changes the pose and styling. [Artwork credit](brand/CREDIT.md) · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
