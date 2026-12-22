# Changelog

## 0.8.3

Connections for the job worker on small machines, and tests that depend on neither the clock nor the load. Lockset 2026.12.25 keeps the Go modules, tools and images from 0.8.2. No migration is needed.

- **Fixed:** the tests of `jobs` could hang until the ten-minute timeout on a machine with four CPUs or fewer. pgxpool gives such a machine 4 connections, and DBOS keeps one for each started instance plus one for the instance that runs its background jobs: the three instances of `TestScheduleAcrossInstances` took all four.
- **Changed:** `db.Open` opens a pool of at least 10 connections (before, the CPU count and at least 4) unless the URL sets `pool_max_conns`. Connections open on demand. If you run many server instances on small machines, check instances × 10 against the `max_connections` of Postgres, or set `pool_max_conns`.
- **Changed, `jobs`:** a server with `WORKER_IN_SERVER=true` and a pool under 3 refuses to start and says why. Before, `pool_max_conns=2` started and then every request and job waited forever. A server without the worker accepts any size.
- **Fixed:** tests that count up to a rate limit failed when a window ended in the middle: `TestAccountLifecycle` around every quarter of an hour. `ratelimit.At(ctx, now)` gives a test the instant its limits read, for `Allow`, `AllowIn` and `Return`; the tests of `auth-password` and `auth-code` use it. If a test of yours expects a 429, wrap its handler the same way. The server still reads the clock of the database.
- **Fixed:** on an overloaded machine every package could fail at once with `system database startup timed out after 2m0s`. The real bound was one minute in `internal/testdb` for creating and migrating the database, work that each package repeats. It is now five minutes, and the error says how long it took. A server that is down or refuses the credentials still fails at once. `jobs.Migrate` follows the deadline of its context instead of DBOS's two minutes; `cmd/migrate` sets none and keeps those.
- **Changed:** the gate prints the seconds each step took. The database is ready sooner: it is probed every 200 ms while it starts, not every 2 s. This needs Docker Engine 25 or newer.
- **Changed:** while `new`, `add`, `remove` and `upgrade` run their gate, and in the generated CI, the database is one that goes away and does not wait for the disk (`POSTGRES_FSYNC=off`), which matters when several gates share one. `new` takes the line out of `.env` before it publishes the project, so your own database keeps its safety; set it yourself if you can lose the data. In a CI workflow you copied, add `--disposable` to `scripts/local-services.py`.
- **Changed:** the gate and `scripts/gen.sh` compile with `-trimpath`, so every checkout of a project shares one set of entries in the Go build cache. Before, each directory added its own copy of every package, and the generated-code step, which works in a new temporary directory, added one on each run. The gate sets `GOFLAGS` itself: neither your shell nor `go env -w` reaches it, where `-skip` could hide a failing test. Code that finds its files with `runtime.Caller` gets an import path instead of a directory under this flag: a test already runs in the directory of its package, so open `testdata/...` directly. Old entries leave the cache on their own after some days without use.
- A `pool_max_conns` you added to `internal/testdb/testdb.go` for this can go; it does no harm if it stays.

## 0.8.2

A gobatt project can live in a subdirectory of a larger Git repository. Lockset 2026.12.24 keeps the Go modules, tools and images from 0.8.1. No migration is needed.

- `new` uses the enclosing repository instead of creating a nested one. If Git would omit scaffold files, it names them and stops before publishing. Run `check`, `add`, `remove` and `upgrade` from the project directory. Changes outside it, including staged changes, stay out of gobatt commits and conflict recovery.
- `cmd/server/batteries_gen.go` is formatted when rendered. Earlier releases keep their original merge bases.
- `jobs`: the short-job test waits for each of 24 jobs to start instead of requiring all of them to start within three seconds. The queue still polls every 100 ms.
- Limits: temporary worktree commits skip Git hooks; `new` runs them and a rejected commit leaves the scaffold staged. `upgrade --continue` needs the original HEAD; `--abort` also works after an unrelated commit if the project tree did not change. GitHub Actions needs a root workflow. See [monorepo setup and recovery](README.md#inside-a-monorepo).

## 0.8.1

PostgreSQL 19, sign-in at the product's other hosts, and a test that kills a process in the middle of a workflow. Nothing breaking in Go code. One migration, with `auth-oidc`.

**Action required**
- The local database moves to PostgreSQL 19.0 and starts empty, in a new volume (`<project>_pg19`): the image of one major version refuses the data of another. `scripts/dev.sh` migrates it; load your seed again. The old data stays in the volume `<project>_pgdata`: dump it with the old image if you want it, then `docker volume rm` it.
- A database in production is not touched and keeps the image it runs. Nothing in the code needs 19. To move it, see the `deploy` recipe `shared-host`.
- With `deploy` and Kamal: the recipe mounted the database at `/var/lib/postgresql/data`, where the images of PostgreSQL 18 and 19 refuse to start. If your `deploy.yml` has that line and the database runs, it is an older image: keep it. A new one mounts `/var/lib/postgresql`.

Sign-in at other hosts (for products that answer at one host per customer, recipe `verified-host`)
- `auth-oidc`: **Fixed:** a sign-in with Google, GitHub or Apple begun at a host other than `PUBLIC_URL`'s always failed: the provider returns to one address and the session cookie belongs to one host. The callback now sends the browser back to the host the flow began at, which finishes it, when the product verified that host with `httpx.WithOrigin` and it lies under a domain you serve yourself: set `options.SignInDomain = "example.com"` (default: the host of `PUBLIC_URL`). Only the browser that began the flow can finish it there. At a customer's own domain a provider sign-in still fails, on purpose: whoever controls that DNS could begin a flow, hand the provider's link to someone else and sign in as them. One callback address at the provider serves every host. Migration `00203`.
- `auth-passkey`: a verified host at the passkeys' domain or under it is accepted without being listed in `passkey.Config.Origins`, so hosts registered while the server runs work without a restart.

jobs
- New test `TestWorkflowResumesAfterTheProcessDies`, required by the gate: it kills a process inside the second of three steps and starts another. The finished step does not run again, the interrupted one runs again from its start, and the workflow ends once.
- Recipe `workflow`: a step that pays or sends needs an idempotency key the provider honours, one effect a step, and a temporary file name for each attempt.

Core
- Lockset 2026.12.23: PostgreSQL 19.0 (`postgres:19.0-alpine3.25`, pgvector 1.0.0 and PostGIS 3.7 images for 19). No Go module changed.

## 0.8.0

The gate for any Go module, and every pin moved to its newest release. Nothing breaking in Go code. Existing projects get no migration.

**Action required**
- Install the gate tools this lockset pins; `gobatt doctor` now names the ones on your PATH that differ: `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0` and `go install golang.org/x/vuln/cmd/govulncheck@v1.11.0`.
- With `web`: pnpm moves to 12.30.1 and Node to 26. Run pnpm inside `web/` (`cd web && pnpm dev`), where the launcher runs the release `package.json` pins; `pnpm --dir web` from the project root runs your machine's default pnpm, which refuses a package pinned to another release.
- With `vector`: the database image carries pgvector 1.0.0. After the image is replaced, run `ALTER EXTENSION vector UPDATE` once in each database that has the extension; HNSW index scans are now iterative by default: a query of yours that filters by distance and orders by it should move the filter outside a materialized CTE first ([upgrade notes](https://github.com/pgvector/pgvector#10)). The battery's own queries have no distance filter.

The gate alone
- New `gobatt gate`: at the root of any Go module it installs the quality gate without the backend, and refreshes it after a release. Same lint rules (minus the two about `huma` and `http.Error`), NilAway, race tests with the coverage minimums and govulncheck, in 11 steps that need no Docker, database or Node. `gobatt check` and `gobatt doctor` work there; `add`, `remove` and `upgrade` do not.
- It commits nothing, refuses to replace a `.golangci.yml` or script of yours, and keeps one paragraph for agents in `AGENTS.md`.

Core
- **Changed:** a rule left the gate. A package no longer needs a passing test of its own. It pushed agents to write small unit tests to satisfy the rule. Half of the statements must still be covered, counting every test together, so integration tests that cross packages are enough; a skipped test still fails, and so does a run with no test.
- **Fixed:** the generated CI workflow and the gate ran pnpm from the project root, so the pnpm that ran was the machine's default and not the pinned one. They now run it inside each package. The workflow also installs the `web` packages, which it did not.
- **Fixed:** the gate step that finds Go files outside the build found none when a directory above the project started with a dot, as agent worktrees do.
- `gobatt doctor` reports a golangci-lint or govulncheck on PATH that is not the lockset's.
- The image stage of `web` installs corepack itself: Node 26 images no longer bring it.
- Lockset 2026.12.22: golangci-lint 2.16.0, govulncheck 1.11.0, NilAway of 2026-12-18; DBOS 1.11.0, Genkit 1.15.0, genai 1.85.0, go-oidc 3.22.0, stripe-go 87.3.0, gocloud 0.50.0, AWS SDK 1.51.1 and S3 1.119.2, x/crypto 0.62.0, x/net 0.65.0, x/text 0.45.0; recipe pins for OpenTelemetry 1.48.0, sentry-go 0.50.1, coder/websocket 1.8.17, gremlins 0.9.2, the MCP SDK 1.9.1 and OpenFeature 1.20.1. Images: pgvector 1.0.0, Tika 4.3.0, HAProxy 3.4.9, Mailpit 1.35.1, Gotenberg 9.16.0, Node 26.15.1, distroless Debian 13. Actions `checkout`, `setup-go` and `setup-node` v7. Go stays at 1.27.5 and PostgreSQL at 18.7, the newest of their lines; PostgreSQL 19.0 is out and not adopted here, because a deployed database needs a planned major upgrade.

## 0.7.0

One account, many ways in. A person can start with Google, add a password, a passkey and GitHub, and enter with any of them. What may happen at a sign-in is now the product's decision. Two migrations in core and sign-in batteries, and some breaking changes.

**Action required**
- **Breaking:** `users.email` may be NULL, so an account can exist without an address. In Go `User.Email` is a `pgtype.Text`: read `.String`, and check `.Valid` before mailing. Your own queries that select `u.email` change type too. `Queries.CreateUser(ctx, "")` opens such an account. In the API `email` is absent from `/api/auth/me` and the member list when there is none.
- **Breaking:** adding or removing a passkey needs a proof from the last ten minutes, and signing in counts. Otherwise it answers 403 `auth.proof_required`: ask for a method that `GET /api/auth/methods` lists. The last way to sign in cannot be removed (409 `auth.last_method`).
- **Breaking, `auth-oidc`:** when a provider does not confirm a person, the browser now returns to `next` with `?auth_error=<code>` instead of showing a JSON error. An address the provider does not vouch for no longer stops the sign-in: the account opens without it. If you edited `internal/oidcauth/google.go`, move the change to `options.Identity`.
- Sign-in code of your own that calls `Establish` should call `Enter(ctx, id, epoch, "your-method")`: it asks `options.SignIn` and records the proof. `Establish` stays, for support staff entering as a customer and for tests.
- With `web`: copy the second-step branch and the account link from `.gobatt/base/web/src/routes/__root.tsx` to yours. If your `web/src/lib/api.ts` is older than 0.5, export `isCode` from `./error-code` there.

Core
- **Fixed:** what one sign-in left in the session served the next person at the same browser who signed in without signing out. A mark such as "passed the second step" could carry over. A sign-in now clears it; what a visitor had before signing in stays.
- `Service.Change` runs a change of how someone signs in with their account locked, so a password reset that finished meanwhile wins. Every battery uses it.
- `options.SignIn` refuses, audits or asks for a second step, in the transaction that accepts the sign-in. `auth.HalfSignedIn` marks the operations of that step.
- `auth.Proved` marks an operation that needs a recent proof; `options.ProofWindow` sets how recent.
- `options.Bearer` recognises tokens of callers that are not users: devices, a customer's server. They never fall back to the cookie.
- `options.RequestLimit` replaces the fixed 5 a second and 30 at once. `Unlimited` accepts patterns such as `POST /api/hooks/{shop}`. `CrossSite` lets another site post to a route, without cookies.
- New recipes: `sign-in`, `access-code`, `callers`, `business-customers`.

Batteries
- `auth-oidc`: GitHub and Apple beside Google and any OpenID provider; connect several to one account, list and disconnect them; ID tokens from Android and iOS apps (recipe `native`). A first visit joins the account that has the address only when the provider runs that mailbox. `options.Identity` decides otherwise, with the verified claims.
- `auth-password`: set a first password or change it while signed in; `verify` is now the public `password.Verify`; a reset gives a first password to an account that signs in another way.
- `auth-code`: codes that prove who is there, and adding or changing the account's address. `options.CodeNoticeMail` writes those mails.
- `auth-passkey`: a passkey as a proof or second step. An account without an address may have one.
- A password reset also disconnects providers whose address is not the account's.
- `web`: `/account/security` shows every installed way in behind a fresh proof, and `ProviderLinks` draws the "Continue with" links.
- Lockset 2026.12.21: same pins.

## 0.6.0

Sign-in without passwords, and large uploads straight from the browser. Nothing breaking. Existing projects get a migration only with a battery they add.

Batteries
- New `auth-code`: one mail carries a six-digit code and a link, either signs in once. The first sign-in opens the account. Guesses are limited per request and per address, and using them up never disables the link. With `web`, the form and the link's page come along.
- New `auth-passkey`: passkeys through go-webauthn, added by a signed-in account with a confirmed address. Choose `options.Passkeys.Domain` before the first one exists: changing it makes them useless. With `web`, the browser steps come along.
- `blobs`: `r.Uploads` signs uploads in parts that go from the browser to an S3 bucket, checks with the bucket that all bytes arrived, and can resume. Recipe `direct-upload`. It is nil for a local folder.
- `auth-password`: when another battery proves an address that was never confirmed, the password typed at registration stops working, because a stranger may have chosen it. Its owner sets a new one with a reset. A reset also removes the account's passkeys.

Core
- `auth.Service.ProveEmail` records that the person signing in reads the account's mail; the first time, it ends the account's sessions and API tokens. `OnReclaim` lets a battery drop its own credentials then, and on a password reset.
- Lockset 2026.12.20 adds `go-webauthn` v0.18.2 and makes the AWS SDK that `blobs` already brought in a direct dependency.

## 0.5.2

Fixes from a load test of one product on a small server. Nothing breaking. No migration.

**Action required**
- The `request` log line is now written when the request ends, not when it starts, and has `path`, `status` and `duration_ms`. Change log queries or alerts that expected one line before the handler ran. The query string is not logged.
- If you raised `JOB_CONCURRENCY` only to start more short jobs a second, you can lower it again: it now bounds how many run together, nothing else.

Core
- Each `request` log line has the path, the status answered and the duration in milliseconds.
- `slog` calls that do not go through the server's logger (product code, some batteries) now write JSON like the rest, instead of text among the JSON lines.
- `ratelimit`: the comment on `Allow` says that windows start on the clock, so a burst across a boundary passes up to twice the limit.

Batteries
- `jobs`: **Fixed:** a worker started at most `JOB_CONCURRENCY` jobs a second, with the machine idle, because the queue was polled once a second. Free slots are now refilled ten times a second: with the default of 4, short jobs start at up to 40 a second instead of 4.
- `auth-password`: a sign-in, registration or reset that finds both hash slots taken waits up to two seconds for one before answering 429, so a burst of honest sign-ins is served late instead of refused. `gobatt show auth-password` states the cost: about four sign-ins a second per CPU.

## 0.5.1

Fixes from deploying a public demonstration of one product and writing account mail for several hosts in another. One breaking change, in lint. No migration.

**Action required**
- **Breaking:** lint refuses `http.Error` outside `_test.go` files: it answers plain text without a `code`. Answer with `problem.Write`, or add `//nolint:forbidigo // <reason>` where the handler serves pages or files to people, or is a test double kept in an ordinary file. Until then the upgrade waits for `gobatt upgrade --continue`.
- Projects without `web` had no `.dockerignore`, so `docker build` sent `.env` to the builder. If you used a remote or shared builder, or pushed a build cache, change the secrets in that `.env`.
- If you wrote your own `.dockerignore`, the upgrade keeps it: check that it lists `**/.env`, `.env.*`, `**/.var` and `.git`.
- Request logs now hold the client's network address, which is personal data: check how long you keep logs and what your privacy notice says.

Core
- `.dockerignore` ships in every project, not only with `web`, and also covers `.env` and `.var` in subfolders.
- Each `request` log line has `client`, the address rate limits count. Behind a proxy it must be the visitor's address, or `TRUSTED_PROXIES` is wrong.
- **Fixed:** a `TRUSTED_PROXIES` that no longer listed the proxy was silent, and all visitors shared one rate limit. The server now logs the same warning as when it is empty.

Batteries
- `auth-password`: `options.AccountEmailFor` replaces `AccountEmail` in a product with several hosts. It also receives a context: `httpx.Origin(ctx)` is the verified host the mail was asked from, to name the tenant or pick the language. `AccountEmail` still works. If you changed `EmailRenderer` in `internal/password/tokens.go` for this, take the release's file and use the new option.
- `deploy`: the shared-host recipe pins the Compose network, so `TRUSTED_PROXIES` survives `docker compose down`. New recipe `demo`: a mail catcher for a public demonstration, with a certificate the app trusts.
- `jobs`: the recipe has the statement that removes a `dbos.ApplySchedules` schedule when you move to `jobs.Schedule`.
- `web`: recipe `account.md` lists the starter's words to translate. The core recipe `verified-host` keeps the domains in memory instead of one query per request.

CLI and gate
- **Fixed:** `gobatt remove web` failed with "No package.json was found".
- Lockset 2026.12.18: new trusted hashes for `.golangci.yml` and `.guardrails/golangci.yml`; pins are unchanged.

## 0.5.0

Fixes from building, deploying and attacking two products (one multi-school with the web app, one selling tickets under load). Breaking where noted; `gobatt upgrade` accepts 0.2, 0.3 and 0.4 projects.

**Action required**
- Migrations `auth-password/00102` and `payments/00603`, if those batteries are installed.
- Sign-up pages: `POST /api/auth/register` now answers 204 with no body, also for a taken address. Post the same credentials to login next.
- Pages that load anything from another origin (Stripe.js, remote images, presigned uploads): extend `options.ContentPolicy`.
- Tests that set `STRIPE_*` and call `payments.NewWithOptions`: pass `Config: &payments.Config{...}`.
- Web apps with `auth-password`: if you edited `web/src/routes/__root.tsx`, let public routes through, or mailed links open behind your sign-in; if you edited `web/src/index.css`, add the color token `--color-control`. The new account pages are in English. Recipe `web/account.md`.
- Privacy notices of products with `auth-password`: the new table `login_clients` remembers the networks each account signed in from, as keyed digests, for 30 days. Recipe `auth-password/limits.md`.
- Scripts that look for the gate step `e2e`: it is now `api-smoke`.

Security
- Lockset 2026.12.17: Go 1.27.5, `golang.org/x/net` v0.64.0 and `golang.org/x/crypto` v0.60.0 clear GO-2026-7038, GO-2026-7051 and GO-2026-7052. New trusted hashes for `scripts/gate-check.sh` and `scripts/e2e.sh`. The upgrade moves the project's Dockerfile and CI to Go 1.27.5.
- **Fixed: login and registration told who has an account.** Login hashes once whether or not the address exists; registration answers the same for every address and tells the owner by mail. By default one leak remains: registering and then signing in. `options.RequireVerifiedEmail` closes it: a new account then has no password until whoever opens its mailed link chooses one, so a stranger who registers someone's address never knows it.
- **Fixed:** the time to answer a password reset request told who has an account. One network may ask for 300 an hour.
- **Fixed: ten wrong passwords locked the owner out.** Attempts count per address and network, with a ceiling per address that does not stop a network the owner used in the last 30 days. `options.LoginLimits` changes the numbers. One network may also send 300 wrong passwords in 15 minutes over all addresses (`AnyAddress`; correct ones do not count), then every sign-in from it waits: raise it for a large office or school, and set `TRUSTED_PROXIES` behind a proxy, or all visitors are that one network.
- **Fixed:** a NUL or invalid UTF-8 in text input answered 500; it is now 422 `invalid_text`.
- **Breaking:** responses carry a Content-Security-Policy: pages load only from their own origin, API answers load nothing. Recipe `http`.
- A client has 30 seconds to take each 64 KB of a response; a stalled one is dropped, a moving stream or download is not.
- Deploy recipes set `SESSION_COOKIE_NAME=__Host-session` for new deployments. Changing it in an existing one signs everyone out.

Core
- **Breaking:** every API error is a problem document with a stable `code`, which the contract lists; match on it, not on the text. Define your own with `problem.Define` (recipe `errors`). Errors that were plain text (rate limit, cross-origin, panic, readiness, webhooks, payments) are JSON too. Code that asserted `*huma.ErrorModel` uses `*problem.ErrorModel`.
- `appOptions.Start func(ctx, registries) error` runs after the batteries are built and before routes and workers; its `ctx` ends when the server stops. Build the product's service once in `configure` and let battery handlers, `Routes` and `Start` share it, with no package variable. `registerApp` still runs.
- **Breaking:** a route whose input embeds an unexported struct with path, query, header, cookie or form fields stops the server at startup with a message: those fields were silently empty. Export the embedded type.
- `testdb.Address()` gives each simulated client of a test its own address, so rate limits do not leak between tests.
- `httpx.WithOrigin` names the verified host of a request for links in mail; `ratelimit.Limiter.Clear` forgets counters.
- New recipes: `errors`, `http`, `product-roles` (a team table and typed roles) and `bulk-sql` (the multi-array insert sqlc accepts).

auth-password
- **Breaking:** `POST /api/auth/register` answers 204 without a body, instead of the account or 409.
- **Breaking:** `options.AccountEmail` is also called with the purpose `registered`, when someone registers an address that has an account.
- `options.ClosedRegistration` turns public registration off; `auth-oidc` honours it for first logins.
- `options.AccountLimits` sets the registration, reset and account mail limits and how long links work, and can turn the `registered` notice off. Confirmation links now last a day (they lasted 20 minutes).
- With `RequireVerifiedEmail`, `POST /api/auth/verify` answers 422 `auth.password_required` until the body carries the new `password`. The `web` page asks for it.
- Invitations are a recipe with code to copy (`invitations`), not routes.

payments
- Refunds: `Service.QueueRefund` refunds all or part of a payment in the caller's transaction, and `payments.Options.HandleRefund` hears the result. Subscribe the Stripe endpoint to `refund.created`, `refund.updated` and `refund.failed`. Recipe `refund`.
- Refund events and `charge.refunded` go to the workspace of the payment they are about and must fit its amount and currency, instead of going to `STRIPE_WORKSPACE_ID`.
- **Fixed: a payment intent Stripe refused could never be created,** because every retry reused the idempotency key. The refusal is stored; calling `QueueIntent` again retries with a new key.
- `Service.ClientSecret` reads the buyer's client secret from Stripe; nothing is stored.
- **Breaking:** `payments.NewWithOptions` does not read the environment and fails without `Options.Config`; `payments.New` is removed. The server still reads `STRIPE_*`.

jobs and realtime
- `jobs.Schedule(r.Jobs, name, "30s" or "0 3 * * *", run)` runs recurring work once per due time, across restarts and instances; a schedule removed from the code stops. Intervals follow the clock, cron has five fields in UTC. A product that called `dbos.ApplySchedules` keeps working; when it moves to `jobs.Schedule`, delete the old schedule (`dbos.DeleteSchedule`) or both run.
- `realtime` is now a code battery (`gobatt add realtime`): `realtime.Notify(ctx, tx, topic)` wakes the subscribers of a topic on every instance when the transaction commits, over one connection per instance that reconnects and recovers missed changes. Its recipe holds the event stream; projects lose the recipe file until they add the battery.

web
- With `auth-password`, the starter has pages for the mailed links: confirm email, forgotten password and new password. A route with `staticData: { public: true }` renders without the sign-in shell.
- Offline requests fail at once with a message. New starter controls, skip link, focus on navigation, page titles and error page. `isCode(error, "...")` is checked against the contract's codes by `tsc`.
- New recipes `craft` and `craft-rules` on building pages that match the starter.

CLI and gate
- `gobatt add`, `remove` and `upgrade` report the commit they made, and a refusal in a dirty tree names the files. `gobatt <command> --help` says what each commits.
- **Breaking:** `gobatt upgrade --continue` refuses untracked files that the upgrade did not create; `git add` the ones that belong to it.
- `new`, `add`, `remove` and `upgrade` regenerate the web route tree, and an upgrade keeps a file you already wrote under `web/src` at a path the release adds.
- The gate's `e2e` step is named `api-smoke`: it sends HTTP requests to a local server and never drives a browser.

Known and not changed: during a rolling deploy, an old instance that restarts removes the schedules only the new version has, until a new instance starts. An old instance can also take a due time of a schedule, or a job, that only the new version registers; that run is lost. Recipe `jobs/job.md`.

## 0.4.1

Fixes from deploying, load testing and security testing the same product behind a reverse proxy. No code change is needed in products. **Action required when the server runs behind a reverse proxy (Kamal included): set `TRUSTED_PROXIES`.** Without it all visitors still count as one caller, and they now also share one registration limit; the server logs a warning when it sees this.

Core
- **Fixed: behind a reverse proxy every anonymous visitor shared one rate limit.** Set `TRUSTED_PROXIES` (addresses or CIDR ranges) and the client is the last forwarded hop that is not a trusted proxy. Without it nothing forwarded is read, as before. `httpx.Client(ctx)` gives that address to product limits; one IPv6 /64 counts as one caller.
- **Fixed: the API limiter refused every new caller once it tracked 10,000.** It now forgets one arbitrary caller instead.
- `accounts.Unlimited("POST /api/path")` keeps a signature-verified provider webhook out of the API limit.
- `ratelimit.AllowIn` counts on the caller's transaction; use it instead of `Limits.Allow` inside one, where a second connection can stall the pool.
- `Strict-Transport-Security` is sent whenever cookies are secure.
- The image contains every command under `cmd/` (a product console no longer needs a Dockerfile edit).
- `httpx.Wrap` and `httpx.LimitAPI` take the new arguments; products call them only through `accounts.Handler`, which is unchanged.

Batteries
- `auth-password`: **fixed: public registration could keep login busy.** Registration is limited per network address (300 an hour) and refuses a taken address before hashing. Verification mail can be resent five times a day. `ACCOUNT_EMAIL_KEY` is named in `.env.example`.
- `payments`: the Stripe webhook is outside the API limit; a burst of events was answered 429.
- `jobs`: `.env.example` and `gobatt show jobs` say that at most `JOB_CONCURRENCY` jobs start per second per instance.
- `deploy`: the Kamal recipe sets `TRUSTED_PROXIES`; new `shared-host` recipe for Compose behind a proxy that already exists (volume ownership, console, demonstration without real providers).
- `web`: `.dockerignore` excludes `.var` and `.git`.

Known and not changed: login timing and the registration answer still tell whether an address has an account, and ten wrong passwords lock that address's login for the window. Both wait for the switch that closes public registration.

## 0.4.0

Fixes from building a real product (two tenants by host, paid credits, private files, notifications, webhooks, web app) on 0.3.3. Breaking where noted; `gobatt upgrade` accepts 0.2 and 0.3 projects.

Core
- `appOptions.Middleware` wraps the mux inside the production handler chain, so a product can select the workspace from the request (its host) for every route, battery routes included. The `verified-host` recipe shows the wiring.
- `registries` exposes what batteries already build: `Mail`, `Bucket` and `SignedLinks`. Remove product code that built a second mailer or bucket.
- **Breaking:** `configure(*appOptions)` returns an error; add `return nil`.
- `accounts.Handler` and `testdb.SignIn` give product tests the production handler chain and a real session cookie.
- List responses are non-null arrays in the contract; TypeScript mocks can no longer pass `null` for them.

Payments
- **Fixed: a multi-workspace app refused every real payment event.** Events are routed to the workspace through the intent the battery persisted, and must match its account, amount and currency. One platform account can sell to many workspaces; with connected accounts the intent is created on that account. Platform and Connect destinations can share one URL (`STRIPE_CONNECT_WEBHOOK_SECRET`). Connect events no longer fall back to `STRIPE_WORKSPACE_ID`. **Breaking:** a product that set `Options.Workspace` and created intents on the platform account now has its events answered 503. Choose one: drop `Options.Workspace` and send platform events (schools are tenants of your service), or set `IntentArgs.Account` so intents are created on the connected account (schools collect the money).
- An event for an unmapped account is acknowledged and logged instead of answering 503 for days.
- `payments.Options.HTTPClient` isolates the Stripe transport; `Service.CreateIntent` and `Service.ProcessEvent` run the real handlers directly in tests. **Breaking:** they replace `EventWorker`/`IntentWorker`; apply migration `payments/00602`.

Webhooks
- **Breaking:** `QueueTo` and `QueueDelivery` take a stable occurrence key before the body: a replayed command delivers once. Apply migration `webhooks/00503`.
- `webhooks.Options.Transport` for tests and local sinks, `webhooks.NewSigner` for receivers, `Service.ProcessEvent` for tests (replaces `EventWorker`). The recipe says where a tenant's signing secret lives.

Other batteries
- `blobs`: the default local `BLOB_URL` stages writes beside the destination; before, every write failed where `/tmp` is another filesystem. Add `no_tmp_dir=true` to an explicit local override.
- `notifications`: unread count, and an optional `resource_id` per row (migration 00902).
- `auth-password`: `password.Encode` for seeds and provisioning.
- `web`: `gobatt doctor` and `gobatt upgrade` treat edited or deleted starter pages under `web/src` as the product's.

CLI and gate
- `gobatt upgrade` no longer gives up when the new release breaks product code. If regeneration or the gate fails on the merged project, the upgrade stays pending with the merged project in the working copy: fix the product code, then `gobatt upgrade --continue` runs the gate again and commits the upgrade together with your fixes (`--abort` restores the release files and leaves your edits). Before, only file conflicts were resumable and product fixes were ignored.
- After an upgrade, gobatt names the settings whose default changed in `.env.example` while your `.env` still sets them (names only), since the old value keeps overriding the new default.
- A failed acceptance case is reported as failed, with its first error line, not as missing. `gobatt doctor` names the untested battery pairs. `gobatt list` and `show` include the core recipes.
- Lockset 2026.12.15: new trusted hashes for `scripts/gate-env.py` and `scripts/test-policy.py`; pins are unchanged.

## 0.3.3

- The `web` battery uses TanStack Router with file-based routes instead of React Router: a link to a route that does not exist, a missing path parameter or one of the wrong type fails `tsc`, as a wrong API path already did. A page is a file under `web/src/routes`; the route tree is generated and committed, and the gate fails when it is stale. Projects that installed `web` in 0.3.2 must move their pages to route files.
- New core recipe `secrets`: settings are declared in `.env.example` with synthetic values, real values live outside the checkout and reach only the deployed process, and the agent verifies by status, never by reading a value.
- Lockset 2026.12.14; pins and core gate hashes are unchanged.

## 0.3.2

- New battery `web`: the app frontend, served by the Go binary from the API origin. It generates `web/` (Vite, React, TypeScript, Tailwind, TanStack Query, React Router) with an API client typed from the project's OpenAPI contract, and `internal/web`, which serves the build from `WEB_DIR`: client routes survive a reload, hashed assets are cached, and a missing chunk or an unknown `/api` path never gets the app shell. The Dockerfile builds the app in a Node stage and ships only `dist`; the gate type-checks, tests and builds the app and serves the real build. Recipes cover pages and data fetching, and streamed AI chat when `ai` is installed. Projects without `web` need no Node step beyond what they had.
- The core Dockerfile has a build-stage slot for batteries; base output is unchanged.
- Lockset 2026.12.13; pins and core gate hashes are unchanged.

## 0.3.1

- `gobatt upgrade` accepts projects generated by 0.2.x. 0.3.0 refused them, although its changes have a migration path; use 0.3.1 to upgrade. After upgrading, give every operation that API tokens must reach a scope: product tests that stub the caller keep passing while real tokens are refused.
- New battery `signed-links`: expiring HMAC links to one workspace resource (`internal/platform/signedlink`), with a key ring that rotates, and recipes for download links and blob presigning.
- New battery `notifications`: a per-user inbox in each workspace, written in the caller's transaction and deduplicated by event, with a paged list and mark-read. Recipes cover mail, Slack and SMS channels and web push (trial).
- New `jobs` recipe `domain-event`: an event is one transactional enqueue per listener; there is no event bus.
- New core recipes, in every project under `.agents/skills/gobatt/recipes/core/`: app commands, demo seeds and test factories, cursor pagination, product policies, and selecting a workspace by verified host.
- Lockset 2026.12.12; pins and core gate hashes are unchanged.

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
