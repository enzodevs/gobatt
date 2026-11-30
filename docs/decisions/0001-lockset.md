# Initial release inputs

The toolkit module path is a distribution placeholder. The Go toolchain is 1.27.4. The 2026.11.1 lockset records the results of `go list -m <module>@latest` for the catalog modules. The MCP SDK resolved to v1.9.0, GenAI to v1.79.1, and the OIDC test dependency go-jose to v4.1.9. The predecessor's SQL bindings use google/uuid as the Go representation of PostgreSQL UUID columns.

The first release uses a synthetic 2026.10.0 lockset to exercise upgrade behavior before a historical release exists. The synthetic release carries an earlier password-policy comment and MCP SDK pin. Production installs select the current release.

The generated backend retains two small, development-only Node tools. OpenAPI TypeScript emits the requested contract, and the pinned AI SDK reducer checks the actual HTTP stream against persisted messages. The echo golden contains reducer-produced parts. The corresponding Go test normalizes the per-turn tool call UUID after validating its format. Neither Node tool runs in the server image.

A non-empty target is rejected before staging. New projects are published with a same-filesystem rename after the complete gate and first commit. Tests allocate ports on loopback and use unique Compose project names. Upgrade and battery changes run in detached worktrees with disposable services. The deployment migrator remains an explicit operation against application data. Removed migration files stay in their original directories. A requested down migration is emitted in .gobatt/review for manual review.

The release includes no earlier UI project, browser runner, or live model requirement. Acceptance uses the deterministic fake model. Cold-cache timing isolates the Go module, Go build, and pnpm caches while reusing pre-pulled container images.

The required-test inventory belongs to both the managed-block system and the trusted gate. Doctor checks the complete inventory against the release. Project-specific tests run through the ordinary Go test suite. Other managed documents preserve owner text outside battery blocks.

Database IDs allocated by Go use gofrs UUIDv7 and convert to the UUID representation expected by the existing sqlc bindings. The appended conversation migration switches the PostgreSQL default for new rows. The password battery has no environment settings and retains its shipped Argon2id policy.
