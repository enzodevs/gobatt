# Curation review, 2026-11-30

## Password hashing — ADOPT x/crypto Argon2id · password-auth battery

- [`golang.org/x/crypto v0.59.0`](https://proxy.golang.org/golang.org/x/crypto/@v/v0.59.0.info) · 2026-11-11 · Go ≥1.26.0 · BSD-3-Clause. [Repo](https://github.com/golang/crypto): 3361 stars; commit 2026-11-23; issues 0/0 open/closed, 0 closed since Oct 31. [Scorecard](https://api.securityscorecards.dev/projects/github.com/golang/crypto): 5 (2026-11-23).

Use [`argon2.IDKey`](https://pkg.go.dev/golang.org/x/crypto/argon2#IDKey) with unique random salt and versioned, parameterized encoding. Bound decoded costs before verification, compare in constant time, benchmark under concurrent logins, rehash after successful login when settings change. The primitive does not supply a password-record parser or abuse limits.

[bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt) is reasonable for legacy hashes; its 72-byte input limit complicates a new password policy. [OWASP guidance](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html).
