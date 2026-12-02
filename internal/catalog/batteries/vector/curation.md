# Curation review, 2026-12-01

## Vector — ADOPT · pgvector storage

**pgvector** inside the project's Postgres image; vectors travel as text through the owned `HalfVec` valuer instead of `pgvector-go`.
- **Evidence:** [pgvector 0.8.7](https://github.com/pgvector/pgvector/blob/v0.8.7/CHANGELOG.md) (PostgreSQL license; active, widely packaged). Postgres-first: no separate vector service.
- Alternatives: dedicated vector databases add a service and a second source of truth; ParadeDB is an optional `retrieval` strategy, not a replacement.
- Risk: filtered HNSW recall and model changes; see the recipe.
