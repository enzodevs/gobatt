# Curation review, 2026-12-01

## 8. Cache — ADOPT · optional local cache recipe

**Start Postgres-only**: index the authoritative query first. When a cache pays off, an owned bounded TTL map with workspace-scoped keys covers one process; Postgres `LISTEN/NOTIFY` invalidates across instances.
- **Why no package by default:** [Otter v2](https://github.com/maypok86/otter) (Apache-2.0) earns its place under measured contention or hit-ratio problems, not before. Valkey/Redis add an operated service for something Postgres already signals.
- Upgrade path: Otter is the curated escalation, pinned in the lockset. Adopt it at that pin after profiling; `doctor` does not report it as drift.
- Risk: per-process memory multiplies with replicas; tenant permissions must not outlive revocation; a missed notification is bounded only by the TTL.
