# Curation review, 2026-12-01

## Extract — ADOPT · document text extraction

**Apache Tika Server** behind a loopback-only HAProxy ingress on an internal network, plus a bounded Go client (2-minute timeout, 8 MiB XHTML, 4,096 spans) that keeps exact byte spans for citations.
- **Why a service:** Tika covers PDF, Office and HTML with one maintained parser stack (Apache-2.0). Go-native PDF parsers cover fewer formats and less layout. This is the accepted exception to the Postgres-first rule.
- Risk: parser vulnerabilities on hostile input. The container runs without new privileges on an internal network, limited to 2 GiB and 2 CPUs; keep extraction in background jobs.
