#!/usr/bin/env bash
set -euo pipefail
cache="${XDG_CACHE_HOME:-$HOME/.cache}/gobatt/vulndb"
if [[ ${GOBATT_OFFLINE:-0} == 1 ]]; then
  [[ -f "$cache/index/db.json" ]] || { echo 'Offline vulnerability database missing. Run gobatt prefetch.' >&2; exit 1; }
  exec govulncheck -db "file://$cache" ./...
fi
exec govulncheck ./...
