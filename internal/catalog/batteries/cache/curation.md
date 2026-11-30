# Curation review, 2026-11-30

## 8. Cache — ADOPT · optional local cache battery

**Start Postgres-only**: index the authoritative query first. For repeated expensive reads with tolerable staleness, adopt **Otter v2** with bounded capacity, TTL and workspace-scoped keys. A local cache is not a session or revocation store.
- **Evidence:** [`github.com/maypok86/otter/v2` v2.4.0](https://proxy.golang.org/github.com/maypok86/otter/v2/@v/v2.4.0.info) (2026-10-19; Go ≥1.24.0). [Apache-2.0; 2,715 stars; last commit 2026-11-25](https://github.com/maypok86/otter); [issues 3 open / 0 closed](https://github.com/maypok86/otter/issues). OSV 0; [Scorecard 5.2](https://api.securityscorecards.dev/projects/github.com/maypok86/otter).
- [valkey-go](https://github.com/valkey-io/valkey-go) / [rueidis](https://github.com/redis/rueidis): shared cache when replicas need shared invalidation; otherwise an extra network hop and operated service. A plain map is enough for immutable startup data, not bounded concurrent eviction.
- Risk: per-process memory multiplies with replicas; tenant permissions must not outlive revocation.
