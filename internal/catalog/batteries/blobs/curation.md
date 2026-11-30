# Curation review, 2026-11-30

## 5. Object storage — ADOPT · blobs battery

Use **Go Cloud `gocloud.dev/blob`**, importing only the selected drivers. Local `fileblob` and production `s3blob` share the reader/writer contract. Check writer `Close` before committing a ready row; use idempotent keys and cleanup because SQL and blob writes are not atomic.
- **Evidence:** [`gocloud.dev` v0.49.0](https://proxy.golang.org/gocloud.dev/@v/v0.49.0.info) (2026-11-12; Go ≥1.26.0). [Apache-2.0; 9,937 stars; last commit 2026-11-28](https://github.com/google/go-cloud); [issues 1 open / 9 closed](https://github.com/google/go-cloud/issues). OSV 0; [Scorecard 7.9](https://api.securityscorecards.dev/projects/github.com/google/go-cloud).
- [aws-sdk-go-v2](https://github.com/aws/aws-sdk-go-v2): prefer its S3 client for S3-specific features not in `blob`. [minio-go](https://github.com/minio/minio-go): good S3-compatible client but no shared local filesystem driver.
- Risk: pre-1.0 API, provider drivers and credentials, egress costs. Use opaque keys and authorize reads before issuing short-lived URLs.
