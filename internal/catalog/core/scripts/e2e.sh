#!/usr/bin/env bash
# The gate's API smoke test: Go tests that send HTTP requests to a local server.
# Not a browser run, so a rule against end-to-end browser tests does not cover it.
set -eu
cd "$(dirname "$0")/.."
exec python3 -I scripts/gate-env.py go test -count=1 ./tests/e2e
