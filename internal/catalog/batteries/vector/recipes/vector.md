# Store and query embeddings

Add a `halfvec(N)` column in an app migration, where N matches `ai.Dimensions` (set with `gobatt new --embedding-dimensions`). `halfvec` keeps 3,072-wide embeddings indexable by HNSW; `vector(3072)` is not. Pass values as `vector.HalfVec(embedding)`; no pgx codec is registered.

Always filter by workspace. HNSW applies the filter after the index scan, so a small workspace in a large table can return too few rows: either scan the workspace exactly with a `MATERIALIZED` CTE (correct, fine up to tens of thousands of rows per workspace) or `SET LOCAL hnsw.iterative_scan = relaxed_order` and measure recall. Record the embedding model next to each vector and query only rows from the current model.

For most search needs install `retrieval`, which owns a passages table, full-text, vector and hybrid strategies on top of this battery.
