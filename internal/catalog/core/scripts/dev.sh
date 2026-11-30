#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env.example; source .env; set +a
docker compose up -d --wait
go run ./cmd/migrate
exec go run ./cmd/server
