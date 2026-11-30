#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env.example; source .env; set +a
export AI_FAKE=1
unset GEMINI_API_KEY GEMINI_API_KEY_FILE
go test -count=1 ./tests/e2e
