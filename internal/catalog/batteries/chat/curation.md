# Curation review, 2026-12-01

## Chat — ADOPT · recipe on the ai battery

Durable conversations, standing instructions, admission and daily limits are product decisions (retention, sharing, which few effects need a hard confirmation). The default is autonomy: tools run when the model calls them, as in current coding agents. v0.1 shipped them as a 2,800-line battery; v0.2 keeps only the stream adapter and a stateless agent endpoint in `ai` and teaches the rest as a recipe.
- No package: storage is Postgres through sqlc; the wire format is the AI SDK UI message stream already pinned by the `ai` battery's reducer check.
- Risk: replayed POSTs starting duplicate turns, cross-workspace IDs, a hard-confirmation tool executed without an authenticated decision, and standing instructions that survive revocation. The recipe's verification list covers each.
