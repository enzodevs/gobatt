# Choose and extend retrieval strategies

`RETRIEVAL_STRATEGY` sets the default for `Retrieve` and the `search_sources` tool: `fulltext` (Postgres `websearch_to_tsquery`, no model needed), `vector` (pgvector cosine on the current embedding model) or `hybrid` (reciprocal rank fusion of both lists in one SQL statement, k = 60). Without the `vector` battery, only `fulltext` is available and indexing never calls an embedding model. With `vector`, all three are available and `hybrid` is the default. After adding `vector` to an existing corpus, re-index it to populate embeddings. Set `RETRIEVAL_LANGUAGE` to a Postgres text search configuration such as `english` or `portuguese` for stemming; passages are indexed with the configuration active when they were written.

Structured data (prices, dates, IDs) belongs in SQL tools, not embeddings: register a `DefineScoped` tool that runs a typed sqlc query and let the model call it next to search.

To expose more than one strategy, call `r.Retrieval.RegisterTool(r.Models, "search_exact", retrieval.FullText)` in `registerApp`. To add a strategy (BM25 with ParadeDB `pg_search`, a reranker), add a `Strategy` constant and a SQL branch in `Retrieve`; ParadeDB is AGPL-3.0 and single-node in its community edition, so keep it optional.

Large workspaces: the vector branch scans a workspace exactly. Above tens of thousands of passages per workspace add `CREATE INDEX ... USING hnsw (embedding halfvec_cosine_ops)` and `SET LOCAL hnsw.iterative_scan = relaxed_order`, then measure recall against the exact scan.
