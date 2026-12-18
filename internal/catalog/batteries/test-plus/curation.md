# Curation review, 2026-11-30

## Test helpers — ADOPT testing + go-cmp and Compose · core gate; TRIAL rapid · test battery

- [`github.com/google/go-cmp v0.7.0`](https://proxy.golang.org/github.com/google/go-cmp/@v/v0.7.0.info) · 2025-02-21 · Go ≥1.21 · BSD-3-Clause. [Repo](https://github.com/google/go-cmp): 4685 stars; commit 2026-11-13; issues 44/136 open/closed, 0 closed since Oct 31. [Scorecard](https://api.securityscorecards.dev/projects/github.com/google/go-cmp): 8.3 (2026-11-02).
- [`github.com/docker/compose/v5 v5.8.1`](https://proxy.golang.org/github.com/docker/compose/v5/@v/v5.8.1.info) · 2026-11-27 · Go ≥1.26.11 · Apache-2.0. [Repo](https://github.com/docker/compose): 39091 stars; commit 2026-11-27; issues 62/8403 open/closed, 22 closed since Oct 31. [Scorecard](https://api.securityscorecards.dev/projects/github.com/docker/compose): 7.9 (2026-11-27).
- [`pgregory.net/rapid v1.3.0`](https://proxy.golang.org/pgregory.net/rapid/@v/v1.3.0.info) · 2026-04-30 · Go ≥1.23 · MPL-2.0. [Repo](https://github.com/flyingmutant/rapid): 931 stars; commit 2026-09-04; issues 16/58 open/closed, 0 closed since Oct 31. [Scorecard](https://api.securityscorecards.dev/projects/github.com/flyingmutant/rapid): 5.1 (2026-11-23).

Use `testing`/`httptest` for behavior and `cmp.Diff` for structured outputs (also used by sqlc and Compose). Native [fuzz tests](https://go.dev/doc/security/fuzz/) suit parsers. [rapid](https://pkg.go.dev/pgregory.net/rapid) is useful when constrained generators, shrinking and state-machine invariants make failures reproducible; not mandatory for example-driven tests.

Run one pinned real Postgres service per CI run; create an isolated migrated DB per test package/run, wait for health, tear down. Compose is an external CLI, **not linked into Go**. [testcontainers-go](https://golang.testcontainers.org/) wins for per-test topology/version matrices; using both for the same default PG suite duplicates lifecycle ownership. Both require a container runtime.

## Mutation testing — TRIAL gremlins · optional test-quality battery

- [`github.com/go-gremlins/gremlins v0.9.2`](https://proxy.golang.org/github.com/go-gremlins/gremlins/@v/v0.9.2.info) · 2026-12-17 · Go ≥1.27.0 · Apache-2.0. [Repo](https://github.com/go-gremlins/gremlins): 484 stars; commit 2026-11-30; issues 18/80 open/closed, 15 closed since Oct 31. [Scorecard](https://api.securityscorecards.dev/projects/github.com/go-gremlins/gremlins): unavailable.

Run on bounded, deterministic packages (authorization decisions, config validation, state transitions) to find assertions that stay green after a meaningful code change. Review surviving mutants rather than requiring a universal score; equivalent mutants and repeated test execution make a full mandatory gate expensive. Pre-1.0; verify compiler compatibility on the generated fixture.

[zimmski/go-mutesting](https://github.com/zimmski/go-mutesting) has a much older upstream push (2024-07-04); prefer the active gremlins tree. Coverage alone is cheaper but cannot tell whether assertions detect changed behavior.
