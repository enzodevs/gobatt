# Curation review, 2026-12-01

## 16. Flags — ADOPT · stdlib recipe

Typed `Config` fields read with `internal/platform/env` cover boot-time switches; a `feature_flags` table with a workspace override covers runtime rollout. Both stay inside Postgres and the stdlib.
- **Why no package:** OpenFeature's value is provider portability and vendor dashboards. Without a vendor, its in-memory provider is a map behind an interface (v0.2 stdlib-first rule).
- Upgrade path: [OpenFeature go-sdk](https://github.com/open-feature/go-sdk) (Apache-2.0) is the curated escalation, pinned in the lockset. Adopt it at that pin when percentage rollouts, audit history or a hosted provider become requirements; `doctor` does not report it as drift.
- Risk: flags that never get removed. Give each flag an owner and a removal date in its migration comment.
