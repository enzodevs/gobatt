# Curation review, 2026-11-30

## 9. Full-text search — ADOPT · SQL search battery

Use **[PostgreSQL FTS](https://www.postgresql.org/docs/current/textsearch.html)**, no new Go module. Index language-appropriate `tsvector` with GIN; use `websearch_to_tsquery` for user input. Search and authorization remain in the same transaction and tenant predicate.
- **Evidence:** [PostgreSQL 19.0](https://www.postgresql.org/versions.json) (2026-11-19; SQL; no Go minimum). [PostgreSQL; 23,007 stars; last commit 2026-11-30](https://github.com/postgres/postgres); [issues 0 open / 0 closed](https://github.com/postgres/postgres/issues). OSV 0; [Scorecard 6.1](https://api.securityscorecards.dev/projects/github.com/postgres/postgres).
- [ParadeDB pg_search](https://github.com/paradedb/paradedb): trial for BM25/relevance requirements, subject to managed-extension availability and license review. [Meilisearch + Go client](https://github.com/meilisearch/meilisearch-go): good for typo tolerance/facets; introduces sync lag, deletion propagation and another service.
- Risk: FTS is not typo-tolerant by default; measure relevance on real languages and tenant-filtered queries. [Postgres bug reporting](https://www.postgresql.org/support/submitbug/).
