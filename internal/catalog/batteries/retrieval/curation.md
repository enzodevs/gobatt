# Curation review, 2026-12-01

## Retrieval — ADOPT · retrieval gateway

One `Retrieve(ctx, workspace, query, opts)` over a `passages` table uses Postgres full-text search without embeddings. Installing `vector` adds pgvector similarity and hybrid reciprocal rank fusion. Each strategy can be registered as a Genkit tool.
- **Why no package:** the strategies are three SQL statements on Postgres features (tsvector, pgvector). Retrieval frameworks add abstraction over exactly these queries.
- Alternatives: ParadeDB `pg_search` for BM25 (AGPL-3.0, community edition single-node; replicas need the paid edition) is documented as an optional strategy. Graph RAG and entity resolution are product-specific and stay out of the battery.
- Risk: the exact per-workspace vector scan is linear in workspace size; the strategies recipe covers the HNSW path. Embedding model changes need re-indexing.
