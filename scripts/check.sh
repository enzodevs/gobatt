#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export TMPDIR="${HOME}/.cache/gobatt-tmp" GOWORK=off
mkdir -p "$TMPDIR"
go_root=$(go env GOROOT)
export PATH="$go_root/bin:$PATH"
cmp .golangci.yml internal/catalog/core/.golangci.yml
cmp .golangci.yml internal/catalog/core/.guardrails/golangci.yml
# shellcheck disable=SC2016 # The Go template evaluates $d.
listed=$(go list -f '{{ $d := .Dir }}{{range .GoFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}{{range .TestGoFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}{{range .XTestGoFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}' ./...)
unbuilt=$(comm -23 <(rg --files --hidden -g '*.go' -g '!.git/' | awk -v root="$PWD/" '{print root $0}' | sort) <(echo "$listed" | sort -u))
[[ -z "$unbuilt" ]] || { echo "Files outside the build: $unbuilt"; exit 1; }
if rg -n --glob '*.go' '#nosec|//\s*revive:disable|//\s*lint:(ignore|file-ignore)|//\s*golangci-lint:disable' .; then exit 1; fi
[[ -z "$(golangci-lint fmt --diff -c .golangci.yml ./...)" ]]
golangci-lint run -c .golangci.yml ./...
golangci-lint run -c .golangci.yml --enable-only nolintlint ./...
nilaway -pretty-print=false -test=false -include-pkgs="$(go list -m)" ./...
profile=$(mktemp); events=$(mktemp); trap 'rm -f "$profile" "$events"' EXIT
if ! go test -race -count=1 -coverpkg=./... -coverprofile="$profile" -json ./... >"$events"; then
  jq -r 'select(.Action=="output") | .Output' "$events" | tail -60; exit 1
fi
python3 - "$events" <<'PYTEST'
import json, subprocess, sys
events = [json.loads(line) for line in open(sys.argv[1])]
passed = {e["Package"] for e in events if e["Action"] == "pass" and "Test" in e}
missing = set(subprocess.check_output(["go","list","./..."],text=True).splitlines()) - passed
if missing or any(e["Action"] == "skip" for e in events):
    sys.exit(f"Missing or skipped tests: {missing}")
PYTEST
go tool cover -func="$profile" | awk '/^total:/ {print; if ($NF+0 < 50) exit 1}' 
govulncheck ./...
