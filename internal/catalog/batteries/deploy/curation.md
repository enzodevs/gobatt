# Curation review, 2026-12-01

## Deploy — ADOPT · Kamal recipe

**Kamal 2** (37signals, MIT) deploys the generated Docker image to plain servers with zero-downtime swaps through kamal-proxy, TLS included. It is a deploy-time tool, not a dependency of the Go module.
- Alternatives: managed platforms (Fly, Render, Cloud Run) need no recipe beyond the Dockerfile; Kubernetes is heavier than a single-team backend needs.
- Risk: the Postgres accessory has no backups or failover; the recipe recommends managed Postgres for production data.
