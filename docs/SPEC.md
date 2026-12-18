# gobatt — batteries for Go backends

Status: §1–§12 describe v0.1 as shipped (2026-11-30). §13 records the v0.2 direction decided
on 2026-12-01; where they disagree, §13 wins.

## 1. What and why

gobatt is a Go toolkit, installed with `go install`, that generates and grows a gated Go
backend for products built with coding agents. It ships a small **core** and a curated
catalog of opt-in **batteries** (AI chat, RAG, payments, jobs, mail…).

- **Copy-in, not a runtime framework.** Like shadcn: battery code is copied into the project
  and becomes the project's own idiomatic Go. No `gobatt` import at runtime, no reflection, no
  DI container. Agents read real code, not framework conventions. (Contrast: Goravel/Buffalo.)
- **Curated, current, tested together.** Every library has one clear role, was chosen against
  written criteria (§7), and ships in a *lockset*: versions tested together (§6). "Tested"
  is only claimed for combinations the acceptance matrix actually ran.
- **Guardrails included.** Every project gets the locked quality gate (golangci-lint with the locked
  linters, NilAway, race tests, coverage floors, govulncheck, suppression rules), `AGENTS.md`
  and the agent skill. Gate integrity is checked against checksums embedded in the gobatt
  binary, not files an agent could rewrite.

Frontend is out of scope (separate `ai-chat-ui` toolkit/skill). gobatt exposes two stable
contracts: the OpenAPI document and, with the `chat` battery, the AI SDK UI message stream.

## 2. Who uses it and how (UX first)

Two users: a **developer** starting or steering a product, and a **coding agent** working in
the generated repo. Commands are non-interactive, print a short summary, support `--json`.
Exit codes: 0 ok, 1 failed (tree restored), 2 usage/precondition, 3 gate findings, 4 merge
conflicts awaiting resolution.

### J1 — Start a product
```console
$ go install github.com/enzodevs/gobatt/cmd/gobatt@latest
$ gobatt new acme --module github.com/acme/app --with ai,rag
✓ core  ✓ auth-password (default)  ✓ ai  ✓ rag  + requires: jobs, mail, blobs
✓ go1.27.4 · lockset 2026.11.2 · postgres 18.7 (pgvector) + tika
✓ gate passed · first commit 3f2a1c9
Ready: cd acme && scripts/dev.sh
```
Fails before writing anything if prerequisites are missing (install hints) or the target is
non-empty. Allocates free ports and a unique compose project name. Commits only after the
gate passes: the repo either does not exist or is green.

### J2 — Add or remove a capability
```console
$ gobatt list                     # name, status, requires, one-line role, license
$ gobatt add payments
```
`add`: refuses on a dirty tree; runs the gate first and refuses if the project is already
red (`--force-red` to skip, recorded); resolves `requires`; copies files, applies fragments
(§3.2), `go get` lockset versions, runs `gen`, runs the gate. On any failure it restores the
pre-command tree (git stash/worktree based) and exits 1/3 with the gate output. On success it
commits "Add <battery>".
`remove`: refuses while another installed battery requires it or code outside the battery
imports its packages (lists them). Removes code and fragments, keeps migrations and data
(battery recorded as `removed`, re-adding resumes migrations). `remove --drop-data` also
writes a down migration for review; never applied automatically.

### J3 — Stay current
```console
$ gobatt upgrade --check          # lockset diff, battery file changes, untested drift
$ gobatt upgrade                  # newest tested lockset bundled in this gobatt binary
$ gobatt upgrade --continue | --abort
```
Battery-owned and managed files are 3-way merged against the pristine base in `.gobatt/base/`
(local edits survive). Conflicts → markers, exit 4; `--continue` after resolving runs gen +
gate + commit; `--abort` restores the pre-upgrade tree including `go.mod`. Never downgrades a
module: if off-catalog code raised a shared module above the lockset, the module is reported
as **untested drift** and kept.

### J4 — Health
`gobatt doctor`: gobatt binary ≥ the version recorded in `gobatt.toml` (else exit 2 with the
install command); toolchain matches; tools present; trusted gate files match checksums
embedded in the binary for the recorded lockset; manifest matches files; lockset age; untested
drift; vulnerabilities. `gobatt check` runs the gate.

### J5 — An agent needs something
The skill says: (1) `gobatt list`; (2) if a battery fits, `gobatt add`; (3) inside an
installed battery, follow its recipe; (4) catalog entries marked *recipe-only* are followed
as docs (no code copied); (5) off-catalog: propose it with §7 evidence in the commit message
and expect `doctor` to report untested drift — never silently.

### Offline
Catalog, battery files and locksets are embedded in each gobatt release (`embed`); `new`/
`add` work offline with a warm module cache and pre-pulled images, otherwise fail fast naming
the missing module/image and the network command to prefetch (`gobatt prefetch`).

## 3. Generated project

```
acme/
  cmd/server/main.go           # composition root: explicit constructor wiring
  cmd/server/batteries_gen.go  # generated, readable: config parse + New(...) calls in order
  cmd/migrate/                 # explicit deploy-time migrator (goose + River migrations)
  internal/platform/           # core types batteries may import: DB pool, logger, mux, config
  internal/<battery pkgs>/     # copied code, owned by the project
  internal/db/{migrations/<battery>/,queries/<battery>/,sqlc/}
  compose.yaml + compose.d/<battery>.yaml   # compose `include:` fragments
  .guardrails/ scripts/{check,dev,gen,e2e}.sh  Dockerfile  .github/workflows/ci.yml
  gobatt.toml                  # gobatt version, lockset, batteries + state, drift, exceptions
  .gobatt/base/                # pristine copies of battery-owned and managed files
  AGENTS.md  .agents/skills/gobatt/ (+ symlinks for Claude Code / pi / Codex)
```

### 3.1 Wiring (no cycles, no container)
- `internal/platform` holds core types; batteries import platform, never `cmd/server`.
- Each battery exports `Config` (parsed with caarlos0/env before the port binds) and
  `New(deps…) (*Battery, error)` taking typed dependencies — e.g. `mail.New(p, jobs.Client)`.
- `batteries_gen.go` (package main) is generated in dependency order and passes the values by
  hand; it registers routes, workers, periodic jobs and health checks the battery returns.
  The compiler proves every dependency is satisfied.

### 3.2 Shared files
| Shared concern | Mechanism |
|---|---|
| Config | one `Config` struct per battery, composed in `batteries_gen.go` |
| Compose / services | `compose.d/<battery>.yaml` via `include:`; Postgres image owned by core, batteries declare required extensions |
| SQL | `migrations/<battery>/` and `queries/<battery>/`; `sqlc.yaml` generated from installed batteries |
| OpenAPI / TS types | regenerated by `scripts/gen.sh` (generated, never merged) |
| `.env.example`, AGENTS.md, Dockerfile, CI, e2e required list | marked managed blocks `# gobatt:begin <battery>` … `end`; text outside blocks is the user's |
All managed files are stored in `.gobatt/base/` and 3-way merged on upgrade.

### 3.3 Migrations
Per-battery directories; goose runs them with a global version table in dependency order of
batteries (a battery's migrations always run after those of its `requires`). New battery
versions only append files; shipped files are never renumbered or edited. Cross-battery foreign
keys only point to `requires`. River's schema is migrated by River's migrator inside
`cmd/migrate`, not goose files.

### Core (always installed)
HTTP (stdlib ServeMux + Huma OpenAPI), config, slog JSON logs, Postgres (pgx, sqlc, goose),
sessions, workspaces with owned deny-by-default authorization, CSRF (CrossOriginProtection),
per-process rate limiting (x/time/rate), health/readiness, graceful shutdown, test DB helpers,
gate, compose, Dockerfile + CI running the gate.

## 4. Battery format

A battery ships hard-to-get-right, product-neutral infrastructure. Put application-specific features in recipes.

```
batteries/<name>/
  battery.toml   # name, version, status, summary, license notes, requires, conflicts,
                 # go deps (lockset keys), postgres extensions, compose fragment, env vars,
                 # managed blocks, e2e scenarios it adds
  files/         # copied into the project (templated only for module path/app name)
  migrations/    # appended per version
  tests/         # shipped tests that protect the battery's behaviour
  probes/        # gobatt's own acceptance: plant a defect, require the gate to fail
  recipes/       # agent docs to EXTEND the battery (≤ 60 lines each)
```
The composition root creates `cmd/server/app.go` once. It belongs to the adopter. Add, remove and upgrade preserve an existing copy. Put product dependency choices in `configure`, which runs before the batteries exist; its `options.Start` runs after they do, with the registries and a context that ends at shutdown, so one product value built in `configure` serves routes, battery handlers and jobs. `registerApp` is the older hook for registrations that share nothing with `configure`. The generated registries expose the core pool, sqlc queries, logger, auth service, configured workspace access and HTTP mux, plus the registries of installed batteries.

Guarantees live in shipped code + shipped tests. Example `chat`: a failed tool settles the turn
with `output-error`; stored parts reproduce the live UI after reload — verified in Go against
**golden streams** produced by the `ai-chat-ui` reducer and versioned in the lockset;
display-tool props validated server-side. Recipes teach extension only.
*Recipe-only* catalog entries have `recipes/` and lockset pins but no `files/`. One may name
`escalations`: packages curated for when its stdlib recipe stops fitting, pinned in the
lockset; adopting one at its pin is not drift.

## 5. Catalog
See §10. `requires` is a DAG; `add` installs requirements first; `conflicts` blocks.

## 6. Lockset and freshness
- A **lockset** (`2026.11.1`, calver) pins every Go module, tool (golangci-lint, NilAway
  pseudo-version, govulncheck, sqlc, goose), container image, Postgres extension version and
  the Go toolchain, plus the golden streams and gate checksums.
- Locksets are embedded in the gobatt release that tested them; `upgrade` only offers locksets
  the running binary contains.
- **Weekly bot** in the gobatt repo: bump to latest, run the matrix, release if green, else
  open an issue naming the failing combination. Security hits trigger an out-of-cycle release.
- **Matrix** (honest, bounded): core alone; each battery with its requirements; all
  batteries; declared interacting pairs (`battery.toml: interacts = [...]`); `upgrade` from
  the previous lockset with an edited battery file. Untested 3+ combinations are reported as
  such, not claimed.

## 7. Curation policy
Each catalog entry records: role, pick, version line, verdict (ADOPT/TRIAL/HOLD), license,
evidence (release cadence, maintainers, adoption, vuln history, Scorecard, Go floor),
alternatives with why-not, risks (pre-1.0, single maintainer, CGO, paid tier, service).
Criteria, in order: correctness and security; maintained (release in the last 6 months or
demonstrably complete); idiomatic, small surface; license; adoption. Stdlib wins ties.
**License rule:** permissive by default; MPL-2.0 allowed as an unmodified dependency (its
files are never copied into projects); GPL only inside a separate server/image (e.g. PostGIS
in the database image), never linked into the app; exceptions recorded per entry.
Reviewed quarterly by research agents with cited evidence; changes become records in
`docs/decisions/`.

## 8. Non-goals
Runtime framework, ORM, DI container, frontend generation, databases other than Postgres,
plugin marketplace, Windows-native dev (WSL/macOS/Linux only).

## 9. v0.1 scope and acceptance

**Code batteries in v0.1:** `auth-password`, `auth-oidc`, `jobs`, `mail`, `blobs`, `ai`,
`chat`, `rag` (the proven go-stack set), plus `payments` and `webhooks`. Everything else in §10 ships
as recipe-only entries or later.

Acceptance (scripted in `tests/` through v0.1.9, now run by hand outside the repository; the agent-validator is a script with pass criteria):
1. `new` core-only and `new --with ai,rag` produce green repos (gate + e2e). Warm-cache time
   ≤ 3 min each is asserted; fresh-cache time is recorded as a tracked number, not asserted.
2. Ported from go-stack: non-empty target refused; free ports/unique compose project; no
   commit before green; generated-code drift detected; untracked sentinel not shipped.
3. `add` then `remove` each code battery on a core project: gate green after each step.
4. `add` failure (planted failing gate) restores the exact previous tree (`git status` clean,
   same HEAD, same `go.mod`).
5. `remove` refused while required by another battery; `remove` + re-`add` with data keeps rows
   and resumes migrations.
6. `upgrade` from a synthetic previous lockset: a local edit in a battery file merges cleanly;
   a conflicting edit yields exit 4; `--abort` restores; `--continue` passes the gate.
7. Every battery's probes make the gate fail for the planted defect (incl. NilAway seed).
8. `doctor` detects a tampered `check.sh` with regenerated `SHA256SUMS`, a toolchain
   mismatch, and an older gobatt binary than `gobatt.toml`.
9. `chat` golden-stream test fails when a stored part diverges from the live stream.
10. Postgres decision D2 matrix (below) recorded.
11. Validator script: a fresh agent with only AGENTS.md + skill adds one feature via a recipe
    and one off-catalog need; pass = gate green, recipe followed, drift reported.

## 10. Catalog v0.1

Evidence: `research/CATALOG-core.md`, `research/CATALOG-batteries.md` (2026-11-30).
Versions are today's latest; the lockset is the source of truth after v0.1.

### Core
| Role | Pick | License | Notes |
|---|---|---|---|
| Toolchain | Go 1.27.5 | BSD | latest |
| HTTP / CSRF / logs | stdlib ServeMux, CrossOriginProtection, slog | BSD | stdlib is enough |
| Contract | Huma v2.41.0 (humago) | MIT | Go types → OpenAPI 3.1 |
| Postgres | PostgreSQL 18.7 image owned by core; pgx v5.13.0 | PostgreSQL/MIT | PG 19.0 per D2 |
| Queries / migrations | sqlc v1.31.1, goose v3.30.2 | MIT | explicit `cmd/migrate` |
| Config | caarlos0/env v11.4.2 | MIT | per-battery structs at boot |
| Sessions | scs v2.9.0 + pgxstore (pinned pseudo-version) | MIT | opaque cookie token |
| Authorization | owned deny-by-default policy funcs | — | cross-tenant table tests per endpoint |
| Rate limit | x/time/rate per process | BSD | shared quotas = `quota` battery |
| IDs | Postgres `uuidv7()`; gofrs/uuid v5.5.1 when needed before insert | MIT | google/uuid quiet since 2024 |
| Validation | Huma at the edge, explicit Go checks in services | — | no validator tags |
| Gate | golangci-lint v2.16.0, NilAway (pinned), govulncheck v1.11.0, go-cmp v0.7.0, Compose v5 | GPL-3 tool (not linked)/Apache/BSD | D1 |

### Batteries (code = in v0.1; recipe = recipe-only in v0.1)
| Battery | Pick | Status | License | Requires | v0.1 |
|---|---|---|---|---|---|
| auth-password | x/crypto v0.62.0 Argon2id; verification/recovery mail | ADOPT, default | BSD | jobs, mail | code |
| auth-code | owned code on crypto/hmac; mailed code and link | ADOPT (since 0.6) | MIT | jobs, mail | — |
| auth-passkey | go-webauthn v0.18.2 | ADOPT (since 0.6) | BSD | core | — |
| auth-oidc | go-oidc v3.22.0 + x/oauth2 v0.38.0; GitHub and Apple since 0.7 | ADOPT | Apache/BSD | core | code |
| jobs | River v0.51.2 (periodic = best effort) | ADOPT | MPL-2.0 (unmodified dep) | core | code |
| mail | go-mail v0.8.2 | ADOPT | MIT | core | code |
| blobs | gocloud.dev v0.50.0 (fileblob local, s3blob prod) | ADOPT | Apache | core | code |
| ai | Genkit Go v1.15.0 + googlegenai; genai at lockset latest | ADOPT | Apache | core | code |
| chat | Durable turns + AI SDK UI stream | ADOPT | MIT-0 | ai | code |
| rag | pgvector 1.0.0 + pgvector-go v0.4.1; Tika Server 4.3.0 | ADOPT | PostgreSQL/MIT/Apache | ai, blobs, jobs | code |
| webhooks | standard-webhooks `/libraries` v1.3.0; inbox + delivery tables | ADOPT | Apache | jobs | code |
| payments | stripe-go v87.3.0; Stripe's own signature verifier; event inbox | ADOPT | MIT | core | code |
| mcp | modelcontextprotocol/go-sdk v1.8.0 | ADOPT | Apache/MIT | core | recipe |
| workflows | DBOS Transact Go v1.11.0 | TRIAL | MIT | core | recipe |
| quota | Postgres buckets + cleanup job | ADOPT | — | jobs | recipe |
| realtime | stdlib SSE; coder/websocket v1.8.17 for duplex | ADOPT | BSD/ISC | core | recipe |
| cache | Otter v2.4.0; valkey-go only for shared invalidation | ADOPT | Apache | core | recipe |
| search | Postgres FTS (GIN, websearch_to_tsquery) | ADOPT | — | core | recipe |
| search-bm25 | ParadeDB pg_search | HOLD (license review) | AGPL? to verify | core | — |
| flags | OpenFeature go-sdk v1.20.1 (memprovider) | ADOPT | Apache | core | recipe |
| i18n | go-i18n/v2 v2.7.0 + x/text v0.45.0 | ADOPT | MIT/BSD | core | recipe |
| http-client | failsafe-go v0.9.8 | ADOPT | MIT | core | recipe |
| money | integer minor units + shopspring/decimal v1.6.0 | ADOPT | MIT | core | recipe |
| xlsx | excelize/v2 v2.11.1 | ADOPT | BSD | core | recipe |
| pdf | Gotenberg 9.16.0 (service) | ADOPT | MIT | core | recipe |
| images | stdlib image; govips TRIAL (CGO) | ADOPT | BSD | blobs | recipe |
| geo | PostGIS 3.7.0 (in DB image) + go-geom v1.7.0 + pgx-geom v1.0.0 | ADOPT | GPL-2 server only/BSD/MIT | core | recipe |
| otel | OTel SDK v1.48.0, exporter opt-in | ADOPT | Apache | core | recipe |
| sentry | sentry-go v0.50.1 | TRIAL | MIT | core | recipe |
| test-plus | rapid v1.3.0 (property), gremlins (mutation) | TRIAL | MPL-2.0/Apache | core | recipe |

### Decisions
- **D1 NilAway stays in the core gate.** Research suggested opt-in (untagged,
  toolchain-sensitive); the lockset pins the pseudo-version and the gate builds it with the
  project toolchain; production code only. Revisit if false positives exceed ~1/kLOC in
  battery code.
- **D2 Postgres:** v0.1 ships **18.7**. PostgreSQL 19.0 (2026-11-19) becomes the default in
  the first lockset whose matrix passes with pgvector, PostGIS and River on 19; until then the
  result is recorded in `docs/decisions/`.
- **D3 Authorization is core**: every battery depends on workspace scoping.
- **D4 OTel is a battery only**; core logs need no SDK.
- Deliberately absent: ORM, Redis in core, DI container, validator tags, Temporal.

## 11. Decisions on distribution and brand
- **License:** the gobatt toolkit is **MIT**. Battery and template files copied into user
  projects are additionally offered under **MIT-0** (no attribution required), so generated
  apps carry no license notice obligations. Third-party dependencies keep their own licenses.
- **Skill location:** project-local only. `new` and `add` install/refresh
  `.agents/skills/gobatt/` (+ symlinks for Claude Code, pi and Codex) and `AGENTS.md` managed
  blocks in the project; nothing is written to the user's home. The skill version follows the
  lockset and is upgraded with `gobatt upgrade`.
- **Mascot:** gopher derivative (Go Gopher by Renee French, CC BY 4.0; credit in README and
  brand files) wearing/holding a battery; never the Go logo. Tagline "batteries for Go
  backends" follows the "[name] for Go" naming convention. Final artwork in `brand/` (mascot-1, mascot-2).

## 12. Open questions
- Repo owner: resolved — published as `github.com/enzodevs/gobatt`.

## 13. v0.2 direction (decided 2026-12-01)

Settled in a design interview after v0.1.10. v0.2.0 breaks compatibility with v0.1 and ships
no migration path. Spike evidence (DBOS vs River, Laravel Rust 0.1.3) stays in the untracked
lab; this section records only the decisions.

### Purpose
- gobatt is the author's own tool, published as-is. CI stays minimal (gate on the gobatt
  repo itself); the heavy acceptance suite is a manual study in the lab, cited in the README.
- The core value is the **verified gate** for agent-written Go: Go ergonomics with
  compiler-like guarantees. The form sits between an agent skill and a framework (like Loco).

### What a battery is
- A battery = library + the wiring to the core + the conventions the gate enforces. It may
  ship a light example (one tool, one flow), never a finished product feature. Product
  features become recipes.
- New batteries arrive on demand, after studying the Rails, Laravel and Loco equivalents.
- No code generators beyond sqlc and the OpenAPI types.
- **Package admission:** a release in the last 12 months and an active maintainer;
  permissive license; no essential feature behind a paid tier; Postgres-backed over a new
  service. Recipes cite only packages that pass.
- **Stdlib first:** if the stdlib plus a few hundred tested lines solves it, no package.
  Exception: sessions, cryptography and OIDC keep mature packages.
- **Postgres first:** prefer Postgres extensions and Postgres-backed libraries over new
  services. Apache Tika is the accepted exception.

### Catalog changes
| Change | Detail |
|---|---|
| Dependency swaps | Drop `gofrs/uuid` (google/uuid `NewV7`), `standard-webhooks` (crypto/hmac), `caarlos0/env` (owned parser) and `pgvector-go` (owned codec), each with tests. `flags`, `http-client` and `money` recipes teach stdlib solutions. Cache recipe: stdlib first, otter only after measuring. `gocloud.dev` stays, flagged for review. |
| `ai` lighter | Genkit Go: provider config, fake model, one example tool, one example flow, the AI SDK UI stream adapter and a minimal streaming agent endpoint. Generative-UI display tools and grounding become recipes. |
| `chat` → recipe | Durable conversations, approvals, admission and daily turn limits move to a recipe. |
| `rag` → `extract` + `vector` + `retrieval` | `extract`: Tika service + bounded client. `vector`: pgvector. `retrieval`: one gateway, `Retrieve(ctx, workspace, query, opts)` → sources with citations, with pluggable strategies (Postgres FTS with `ai` alone; vector and hybrid via RRF in SQL with the optional `vector` battery), each also exposed as a Genkit tool. The app chooses. ParadeDB (AGPL, single-node community edition) is an optional strategy, never the default. |
| `jobs` → DBOS | DBOS Transact Go replaces River and absorbs the `workflows` recipe: jobs, durable cron, global concurrency and rate limits, durable workflows. No dashboard. Agent approvals are rebuilt on DBOS workflows. |
| New | API tokens as a light core template (prefix + random secret + hash, no library). Kamal deploy recipe. |
| Waiting | Notifications, social OAuth (goth lacks a maintainer), subscriptions (no mature Go Cashier). |

### Scaling and authorization
- Every battery declares its multi-instance behaviour and ships a Postgres-based
  horizontal exit: blobs require S3 with several instances; DBOS needs an explicit recovery
  path for a permanently lost executor; realtime and cache invalidation use LISTEN/NOTIFY;
  migrations run as a separate deploy step or under a lock. Multi-instance tests stay manual.
- Core accepts an optional read-replica URL (two pgx pools). A PgBouncer recipe covers
  transaction-mode caveats (LISTEN/NOTIFY, prepared statements). No sharding.
- Rate limits: a Postgres counter on sensitive routes (login, recovery, model calls); per
  process elsewhere.
- **Declared authorization:** the core route helper requires, through generics, that every
  input type implements `Authorize(ctx, session) error`. Public routes say so explicitly.
  A route without an authorization decision does not compile.

### Order of work
1. Dependency swaps. 2. Lighter `ai` + stream adapter. 3. `extract` / `vector` /
`retrieval`. 4. `chat` → recipe. 5. API tokens + Kamal recipe. 6. DBOS (`jobs`, approvals).
7. Horizontal exits, read replica, global rate limit, declared authorization.
Each step leaves `go test ./...`, the gobatt gate and a generated `--with` all project green.

### Outside scope
Re-evaluate Laravel Rust after its 1.0, including pairing it with rust-guardrails.

## 14. The gate alone (0.8)
`gobatt gate`, at the root of any Go module, installs the gate without the backend and
refreshes it after a new release. The files are rendered from the core's own gate templates:
lines between `# gobatt:only backend` and `# gobatt:end-only` (Compose, generated contracts,
the API smoke test, the acceptance-case list, per-package minimums of core packages, the
`huma` and `http.Error` lint rules) are left out, lines marked `gate` come in. One source, so
the two gates cannot drift apart.

- `gobatt.toml` records `kind = "gate"`. `check` verifies the same checksums and runs the
  gate; `doctor` reports integrity, vulnerabilities, a `go.mod` version other than the
  lockset's and gate tools on PATH that are not the pinned ones. `add`, `remove` and
  `upgrade` refuse: they belong to a backend.
- It commits nothing and runs no gate: a module that never met the gate rarely passes at once.
- It refuses to overwrite a file of the owner's on first install. The paragraph it keeps in
  `AGENTS.md` sits in a `gobatt:begin gate` block; the rest of the file is the owner's.
- Not there, on purpose: a way to switch off a rule, exemptions for generated code, and files
  for other operating systems. Add them when a real module needs one.
