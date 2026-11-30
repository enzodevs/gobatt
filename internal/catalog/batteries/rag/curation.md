# Curation review, 2026-11-30

## 3. Vector search — ADOPT · retrieval battery

Use **pgvector + pgvector-go**, including the separate pgx codec registered on each pool connection. Keep tenant filters in SQL. For the inherited 3,072-dimensional embeddings, `halfvec(3072)` with `halfvec_cosine_ops` fits HNSW; `vector(3072)` does not. Measure filtered recall before choosing index settings.
- **Evidence:** [pgvector 0.8.7](https://github.com/pgvector/pgvector/blob/v0.8.7/CHANGELOG.md) (tag 2026-10-01; SQL extension; no Go minimum). [PostgreSQL; 23,869 stars; last commit 2026-11-29](https://github.com/pgvector/pgvector); [issues 12 open / 9 closed](https://github.com/pgvector/pgvector/issues). OSV 0; [Scorecard 4.4](https://api.securityscorecards.dev/projects/github.com/pgvector/pgvector).
- **Evidence:** [`github.com/pgvector/pgvector-go` v0.4.1](https://proxy.golang.org/github.com/pgvector/pgvector-go/@v/v0.4.1.info) (tag 2026-07-30; Go ≥1.25.0). [MIT; 359 stars; last commit 2026-11-05](https://github.com/pgvector/pgvector-go); [issues 0 open / 0 closed](https://github.com/pgvector/pgvector-go/issues). OSV 0; [Scorecard 3.9](https://api.securityscorecards.dev/projects/github.com/pgvector/pgvector-go).
- **Evidence:** [`github.com/pgvector/pgvector-go/pgx` v0.4.1](https://proxy.golang.org/github.com/pgvector/pgvector-go/pgx/@v/v0.4.1.info) (tag 2026-07-30; Go ≥1.25.0). [MIT; 359 stars; last commit 2026-11-05](https://github.com/pgvector/pgvector-go); [issues 0 open / 0 closed](https://github.com/pgvector/pgvector-go/issues). OSV 0; [Scorecard 3.9](https://api.securityscorecards.dev/projects/github.com/pgvector/pgvector-go).
- [Qdrant](https://qdrant.tech/documentation/overview/): consider for independently scaled vector serving, not as a second source of tenant state by default. Exact Postgres scans are enough for small corpora; defer ANN until measured.
- Risk: native extension availability and index memory; extension and Go binding are pre-1.0 and version independently.

## 4. Document extraction — ADOPT · ingestion battery

Use **Apache Tika Server** over private HTTP (`net/http`, no Go wrapper). One parser service handles mixed PDFs and Office documents; preserve page/section boundaries only when supplied by the parser.
- **Evidence:** [Apache Tika Server 4.2.0](https://tika.apache.org/) (2026-10-28; HTTP; no Go minimum). [Apache-2.0; 4,169 stars; last commit 2026-11-25](https://github.com/apache/tika); [issues 0 open / 0 closed](https://github.com/apache/tika/issues). OSV 0; [Scorecard 6.4](https://api.securityscorecards.dev/projects/github.com/apache/tika).
- [Poppler](https://poppler.freedesktop.org/): adequate for text PDFs, not mixed Office uploads. [Docling](https://github.com/docling-project/docling): trial for layout/tables when a fixture corpus justifies heavier inference.
- Risk: JVM, native helpers/OCR and hostile uploads. Isolate workers, disable outbound fetches, limit input, expanded data and runtime. OSV below is for `org.apache.tika:tika-core`, **not** the server image; [Tika issues](https://issues.apache.org/jira/browse/TIKA).
