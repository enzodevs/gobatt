#!/usr/bin/env bash
# Measure empty Go build/module and pnpm caches without evicting shared host images.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
export TMPDIR="$HOME/.cache/gobatt-tmp"
mkdir -p "$TMPDIR"
scratch=$(mktemp -d)
cleanup() {
  chmod -R u+w "$scratch"
  rm -rf -- "$scratch"
}
trap cleanup EXIT
(cd "$root" && go build -o "$scratch/gobatt" ./cmd/gobatt)
go_root=$(cd "$root" && go env GOROOT)
export PATH="$go_root/bin:$PATH"
for project in core rich; do
  export GOMODCACHE="$scratch/$project-modules" GOCACHE="$scratch/$project-build"
  export npm_config_store_dir="$scratch/$project-pnpm" PNPM_CONFIG_STORE_DIR="$scratch/$project-pnpm"
  args=(--core-only)
  if [[ $project == rich ]]; then args=(--with 'ai,rag'); fi
  start=$SECONDS
  "$scratch/gobatt" new "$scratch/$project" --module example.test/cold "${args[@]}"
  echo "$project with empty dependency/build caches: $((SECONDS - start)) seconds"
done
