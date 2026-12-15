# Curation review, 2026-12-15

## WebAuthn — ADOPT go-webauthn · auth-passkey battery

- [`github.com/go-webauthn/webauthn v0.18.2`](https://proxy.golang.org/github.com/go-webauthn/webauthn/@v/v0.18.2.info) · Go ≥1.26.0 · BSD-3-Clause. [Repo](https://github.com/go-webauthn/webauthn). It parses the browser's answers, checks challenge, origin, domain, flags and signature, and follows WebAuthn Level 3. The battery keeps the ceremony in the session and the credential in Postgres.

The credential is stored as the library's own JSON record, which it migrates when its fields change. Only the credential ID and the owner are columns, because those are the lookups. Discoverable credentials and user verification are required: the passkey is the only factor. A counter that goes back is refused.

- Risk: before 1.0, so its API changes between minor versions; only `internal/passkey` imports it. Pending ceremonies do not survive such an upgrade: people press the button again.
- Writing the protocol by hand is not an option: CBOR, COSE keys and attestation formats are where the mistakes are.
