# Curation review, 2026-11-30

## Mail — ADOPT go-mail · transactional-mail battery

- [`github.com/wneessen/go-mail v0.8.2`](https://proxy.golang.org/github.com/wneessen/go-mail/@v/v0.8.2.info) · 2026-11-08 · Go ≥1.26.10 · MIT. [Repo](https://github.com/wneessen/go-mail): 1515 stars; commit 2026-11-23; issues 4/120 open/closed, 2 closed since Oct 31. [Scorecard](https://api.securityscorecards.dev/projects/github.com/wneessen/go-mail): 8.1 (2026-11-23).

Context-aware SMTP and MIME composition behind a small send interface. Require TLS and explicit timeouts; test against a local SMTP sink. A successful SMTP submission is not delivery. Retry asynchronously and tolerate duplicate transactional messages. Pre-1.0 and relay-dependent.

[`net/smtp`](https://pkg.go.dev/net/smtp) is frozen and does not compose MIME; a vendor HTTP SDK is better only when delivery events/templates justify provider lock-in.
