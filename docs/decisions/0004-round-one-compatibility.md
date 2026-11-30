# Fix round one upgrade compatibility

Lockset 2026.11.2 introduces separate model and chat installations, per-session grants and an additional gate analyzer. The lockset retains PostgreSQL 18.7 and the proven dependency pins.

Older projects must pass their original trusted gate integrity check before an upgrade. The release archives the original catalog inputs from commit 60431ae. Reproduce the archive with `git archive --format=zip -o internal/catalog/locksets/2026.11.1/templates.zip 60431ae:internal/catalog core batteries`. The synthetic 2026.10.0 fixture uses the same inputs with its historical overlays.

An existing AI installation retains chat on upgrade. Goose keeps the original migration numbers and their contents. Migration 312 preserves populated notes and instructions in legacy tables for application-owned recipes. Empty installations finish without either table. Existing sessions must sign in again to obtain a hashed token and a per-session database grant.

The pinned SCS constructor starts a memory cleanup worker before allowing store replacement. The server constructs one manager with an explicit cookie, codec and error handler. Its database store uses a cancellable expiry job so shutdown can respect a deadline.

## Pre-release schema baseline

The pre-release cleanup supersedes the migration and legacy-data policy above. Append-only migration history starts at the first published v0.1.0 tag. The current catalog and the synthetic upgrade fixture start with one migration per schema-owning component. The fixture differs by its lockset pins and password-policy overlay. A developer with an earlier disposable database can recreate it. A developer keeping data needs an application-specific conversion before running the squashed baseline against it.

Lockset 2026.11.4 archives 2026.11.3 from commit e5e162e. Its synthetic fixture renders the revised squashed migrations directly. Existing installations that keep their database need a schema conversion and a persistent ACCOUNT_EMAIL_KEY before enabling the revised password worker. Fresh local projects generate the key in their private .env.
