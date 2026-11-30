# Curation review, 2026-11-30

## Observability — ADOPT OTel SDK; TRIAL Sentry · separate opt-in batteries

- [`go.opentelemetry.io/otel/sdk v1.47.0`](https://proxy.golang.org/go.opentelemetry.io/otel/sdk/@v/v1.47.0.info) · 2026-10-02 · Go ≥1.26.0 · Apache-2.0. [Repo](https://github.com/open-telemetry/opentelemetry-go): 6622 stars; commit 2026-11-27; issues 202/2272 open/closed, 39 closed since Oct 31. [Scorecard](https://api.securityscorecards.dev/projects/github.com/open-telemetry/opentelemetry-go): 9.4 (2026-11-27).
- [`github.com/getsentry/sentry-go v0.50.0`](https://proxy.golang.org/github.com/getsentry/sentry-go/@v/v0.50.0.info) · 2026-10-08 · Go ≥1.25.0 · MIT. [Repo](https://github.com/getsentry/sentry-go): 1109 stars; commit 2026-11-26; issues 28/490 open/closed, 8 closed since Oct 31. [Scorecard](https://api.securityscorecards.dev/projects/github.com/getsentry/sentry-go): 6.7 (2026-11-23).

OTel for vendor-neutral instrumentation and OTLP export (also used by [Docker Compose](https://github.com/docker/compose/blob/v5.8.1/go.mod)). No SDK/exporter required for core JSON logs. Bound batching and shutdown; disable export when no endpoint is configured. Align SDK/exporter versions. Metrics SDK is a separate module.

[Sentry Go](https://docs.sentry.io/platforms/go/) earns a separate battery for grouped errors and release tracking; not a mandatory second trace pipeline. Scrub PII before export, set sampling, and account for hosted cost or self-hosting. SDK is pre-1.0. `slog` alone is enough for single-service logs, not distributed traces.
