#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
sqlc generate
mkdir -p api
go run ./cmd/server openapi | jq -S . >api/openapi.json
pnpm --dir tools/schema exec openapi-typescript ../../api/openapi.json -o ../../api/schema.d.ts
