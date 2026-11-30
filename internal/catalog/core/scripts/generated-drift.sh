#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf -- "$tmp"' EXIT
tar -cf - --exclude=internal/db/sqlc cmd internal go.mod go.sum sqlc.yaml scripts/gen.sh tools/schema/package.json | tar -xf - -C "$tmp"
ln -s "$PWD/tools/schema/node_modules" "$tmp/tools/schema/node_modules"
(cd "$tmp" && scripts/gen.sh)
for path in internal/db/sqlc api; do diff -qr "$tmp/$path" "$path"; done
