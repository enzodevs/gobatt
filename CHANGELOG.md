# Changelog

## 0.3.0

Breaking for API tokens. Upgrading revokes every existing token; mint new ones.

- **API tokens are scoped.** A token is bound to one workspace and an explicit list of scopes (`POST /api/auth/tokens` takes `workspace` and `scopes`; `GET /api/auth/scopes` lists what the app allows). It is refused on every operation that does not name a scope: return `s.Scope(ctx, "reports:read")` from the input's `Authorize`, or call `accounts.Scope` first in a raw handler, and list the scope in `accounts.AllowScopes` at startup. `auth.SignedIn` now means a browser session. A token cannot reach its user's other workspaces, and it dies when the user leaves the workspace. Before, any token could do everything its user could, in every workspace.
- **Workspaces have roles.** `memberships.role` is `owner`, `admin` or `member`; `tenancy.Scope.Member` returns it. Core serves `GET /api/workspaces/{workspace}/members` (owners and admins), `PUT .../members/{user}` (owners set roles) and `DELETE .../members/{user}` (owners remove anyone, admins remove ordinary members, anyone may leave). A workspace never loses its last owner, also under concurrent requests. Roles govern the workspace itself; product permissions stay in product policies (see the project guide).
- Migration `core/00004`: the only member of a workspace becomes its owner; workspaces that already have several members keep them as `member` until you name the owner (`UPDATE memberships SET role='owner' WHERE ...`). `AddMember` takes an optional role.
- The `ai` agent ends a turn that reaches the step limit with an answer instead of an error: on the last step the model is told to stop calling tools and say where it got to. Before, the client saw a failed turn after 24 steps of saved work.
- The `mcp` recipe uses a scope and the token's workspace instead of a workspace header. The `chat` recipe says the `remember` tool must refuse questions.
- Lockset 2026.12.11; pins and core gate hashes are unchanged.

## 0.2.9

- Products can register typed HTTP operations: set `options.Routes` in `configure` (`cmd/server/app.go`). It runs with the live registries when serving and with zero registries when `server openapi` writes the contract, so product routes now reach `api/openapi.json` and the generated TypeScript client. Before, `registerApp` received only the raw mux and product routes were missing from the contract. Existing projects are unaffected until they set the hook.
- Lockset 2026.12.10; pins and core gate hashes are unchanged.

## 0.2.8

- The `ai` agent tells the model why a tool failed when it is safe to: a message the tool returned with `status.PublicErrorf` (Genkit's public errors), or Genkit's report that the model's input broke the tool's schema. Other errors still read "tool failed" and are logged. Before, every failure read "tool failed", so the model could not correct an invalid argument. `ai.ToolErrorText` is exported for product handlers such as a `chat` turn or an MCP endpoint.
- The `ai` tool recipe warns that Genkit describes a `uuid.UUID` tool input as a byte array; take IDs as strings.
- Lockset 2026.12.9; pins and core gate hashes are unchanged.

## 0.2.7

- The `ai` tool recipe warns that a `jsonschema:"description=..."` struct tag ends at the first unescaped comma, silently cutting the description the model reads, and asks for a test that each served description is whole. Lockset 2026.12.8; pins and core gate hashes are unchanged.

## 0.2.6

- Autonomy is the default for agents. Tools, writes included, run when the model calls them, as in coding agents' auto mode; the guidance no longer asks for a human approval on every write. The `chat` recipe replaces "Approvals" with "Autonomy": one judgment rule in the system prompt, standing instructions stored with the user's words and source message (listable, revocable, quoted when the agent explains an action), and hard confirmation only for the few effects a product or the law demands. The `mcp` recipe exposes the product's tools, reads and writes, behind bearer tokens and workspace membership, and leaves permission prompts to the client's mode.
- The `ai` agent allows 24 tool steps per turn (was 4), a 5-minute turn (was 90 s) and 8,192 output tokens per step (was 2,048), so one turn can read, write and check its work. Projects with `ai` get the new limits on upgrade.
- Lockset 2026.12.7; pins and core gate hashes are unchanged.

## 0.2.5

- The lint configuration really drops `misspell` (0.2.4 shipped without the change). Lockset 2026.12.6 updates the trusted hashes of `.golangci.yml` and `.guardrails/golangci.yml`; pins are unchanged.

## 0.2.4

- No effect: the configuration change below was missing from the release; use 0.2.5. Intended: the lint configuration drops `misspell`. It only flags English typos in comments and strings, and in products written in other languages it rejected correct words, forcing `//nolint` on every one. Lockset 2026.12.5 updates the trusted hashes of `.golangci.yml` and `.guardrails/golangci.yml`; pins are unchanged.

## 0.2.3

- The gate's `generated` step fails when `go.mod` is not tidy (`go mod tidy -diff`, offline), so a package imported directly but recorded as `// indirect` no longer passes. The step now prints its diff and the fix.
- `jobs` starts DBOS whenever `WORKER_IN_SERVER` is true, not only when a job is registered: a project whose only DBOS work is a workflow or schedule from the `workflow` recipe ran nothing before.
- Lockset 2026.12.4 updates the trusted hashes of `scripts/gate-check.sh` and `scripts/generated-drift.sh`; pins are unchanged.

## 0.2.2

- `retrieval` now requires only `ai`. Without `vector`, indexing and full-text search use plain Postgres and boot rejects vector or hybrid strategies. Install `vector` for embeddings and the existing hybrid default. Re-index existing passages after adding `vector`.
- Lockset 2026.12.3 adds the lexical-only and vector-enabled retrieval selections to the acceptance matrix. Dependency pins and core gate hashes are unchanged.

## 0.2.1

- Lockset 2026.12.2 pins curated escalations for four recipe-only entries: failsafe-go (`http-client`: circuit breakers, bulkheads, hedging), Otter (`cache`), OpenFeature go-sdk (`flags`: percentage rollouts, providers) and shopspring/decimal (`money`). Each recipe still starts with the stdlib; adopting its escalation at the pin `gobatt show` prints needs no dependency trailers, and `doctor` does not report it as drift. A different version still is.
- Projects on lockset 2026.12.1 upgrade with `gobatt upgrade`; no generated code changes.

## 0.2.0

Breaking release; projects generated by 0.1.x stay on their gobatt binary. Direction in `docs/SPEC.md` §13.

- Lockset 2026.12.1 drops nine modules. Configuration is read by an owned `internal/platform/env` package (explicit typed lookups, errors name every bad variable without echoing values) instead of `caarlos0/env`. IDs use `google/uuid` `NewV7` instead of `gofrs/uuid`. Webhooks sign and verify Standard Webhooks v1 with `crypto/hmac`, pinned to the reference test vector, instead of `standard-webhooks`. Embeddings travel as `halfvec` text parameters instead of registering the `pgvector-go` codec.
- The `cache`, `flags`, `http-client` and `money` recipes teach stdlib solutions; Otter, Valkey, OpenFeature, failsafe-go and shopspring/decimal left the lockset.

- `ai` is now small: provider config, the deterministic fake model, `DefineScoped` workspace tools, one example tool (`echo`) and flow (`summarize`), a stateless streaming agent endpoint (`POST /api/agent`, AI SDK `useChat` body, up to four tool steps) and the AI SDK UI stream adapter `internal/uistream`, checked against the pinned reducer. Model variables are `AI_MODEL`, `AI_MODELS` and `AI_SYSTEM_PROMPT`.
- `chat` is a recipe: durable conversations, approvals, admission and daily limits. Display tools and grounding are `ai` recipes.

- `rag` is split into three batteries. `extract`: Tika on an internal network and a bounded client returning text and citation spans. `vector`: pgvector in the Postgres image and the codec-free `HalfVec`. `retrieval`: one `Retrieve(ctx, workspace, query, opts)` gateway over a `passages` table with full-text, vector and hybrid (reciprocal rank fusion in SQL) strategies, each registrable as a Genkit tool; `RETRIEVAL_STRATEGY` picks the default. The upload-and-ingest pipeline is the `documents` recipe.

- Core API tokens: `POST/GET/DELETE /api/auth/tokens` (browser session only) mint `tok_<prefix>_<secret>` tokens stored as SHA-256 hashes; `Authorization: Bearer` requests act as the token's user until revocation, expiry or a credential change. No library.
- New `deploy` recipe: Kamal 2 with Postgres as an accessory and migrations in a pre-deploy hook.

- `jobs` runs on DBOS Transact Go instead of River. `jobs.Register(service, name, fn)` binds a retried job (ten attempts with backoff; `jobs.Permanent` stops retrying), `jobs.EnqueueTx` enqueues inside the caller's transaction with an optional idempotent ID, and the DBOS schema is created by `cmd/migrate`. `auth-password`, `payments` and `webhooks` use it; account email ordering moved from River job IDs to UUIDv7 delivery IDs. Durable workflows, approvals, schedules and global limits are the `jobs` `workflow` recipe; the separate `workflows` recipe is gone. River left the lockset.

- Every code battery declares `scaling`: its behaviour with several server instances and the horizontal exit (`gobatt show` prints it). Core reads an optional `DATABASE_REPLICA_URL` into `registries.Replica` (the primary pool when unset); the `deploy` battery gains a PgBouncer and read-replica recipe.
- Global rate limits: `ratelimit.Limiter` counts fixed windows in an UNLOGGED Postgres table keyed by SHA-256, shared by every instance. Password login (10 per address per 15 minutes), reset requests (5 per address per hour) and agent turns (20 per user per minute) use it; `httpx.LimitAPI` stays per process.
- Declared authorization: routes register through `auth.Get`/`Post`/`Put`/`Patch`/`Delete`/`Register`, whose input type must implement `Authorize(ctx, auth.Session) error`. Embed `auth.Public`, `auth.SignedIn` or `auth.SessionOnly`, or write the method. An input without a decision does not compile, and a direct `huma.Get`/`Post`/… call fails lint. Core and `auth-password` routes use it.
- gobatt 0.2 refuses projects generated by 0.1.x (every command, including `upgrade`) and names the 0.1 binary to keep using. Lockset 2026.12.1 is gated core-only and with all eleven code batteries.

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
