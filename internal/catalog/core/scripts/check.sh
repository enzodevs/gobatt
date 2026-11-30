#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."
exec python3 -I scripts/gate-env.py python3 -I scripts/gate-report.py "$@"
