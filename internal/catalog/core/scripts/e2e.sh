#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."
exec python3 -I scripts/gate-env.py go test -count=1 ./tests/e2e
