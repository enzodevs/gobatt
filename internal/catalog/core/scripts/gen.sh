#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
sqlc generate
mkdir -p api
go run -trimpath ./cmd/server openapi | jq -S . >api/openapi.json
# Inside the package, so the launcher runs the pnpm its package.json pins.
(cd tools/schema && pnpm exec openapi-typescript ../../api/openapi.json -o ../../api/schema.d.ts)
