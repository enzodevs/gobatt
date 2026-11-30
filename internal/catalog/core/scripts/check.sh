#!/usr/bin/env bash
# Quality gate for agent-written Go. Exit 0 = nothing blocking.
#   check.sh        full gate: drift, coverage, format, lint, nolint reasons, suppressions, nilaway, tests, govulncheck
#   check.sh fast   the same without govulncheck; reports "check: partial", never "pass"
# This local gate gives feedback. A CI or evaluator should run its own trusted copy
# of this script and config, not the one inside the repository.
set -uo pipefail
cd "$(dirname "$0")/.." || exit 2
G=.guardrails
MODE="${1:-full}"
export GOWORK=off
# Use the toolchain go.mod asks for as the first go on PATH: govulncheck and other
# analyzers break when the system go only switches toolchains through GOTOOLCHAIN.
root="$(go env GOROOT 2>/dev/null)" && PATH="$root/bin:$PATH"
fail=0
step() { printf '%-12s %s\n' "$1" "$2"; [ "$2" = pass ] || fail=1; }

if cmp -s "$G/golangci.yml" .golangci.yml; then step drift pass; else
  step drift fail; echo "  .golangci.yml differs from $G/golangci.yml: fix the code, do not change the lint config"; fi

set -a; source .env.example; source .env; set +a
export AI_FAKE=1
unset GEMINI_API_KEY GEMINI_API_KEY_FILE
if ! docker compose up -d --wait; then step compose fail; docker compose logs --tail 30; exit 1; fi
if scripts/generated-drift.sh; then step generated pass; else step generated fail; fi

# Every first-party .go file must be part of a package the gate builds (build tags,
# go.mod ignore directives or nested modules can hide files from lint and tests).
# shellcheck disable=SC2016 # Go template, not shell
listed="$(go list -e -f '{{$d := .Dir}}{{range .GoFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}{{range .TestGoFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}{{range .XTestGoFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}' ./... 2>&1)"; lrc=$?
present="$(find "$PWD" -name '*.go' -not -path '*/node_modules/*' -not -path '*/vendor/*' -not -path '*/testdata/*' -not -path '*/.*/*' | sort)"
hidden="$(comm -23 <(echo "$present") <(echo "$listed" | sort -u))"
if [ $lrc -ne 0 ]; then step coverage fail; echo "$listed" | head -5
elif [ -n "$hidden" ]; then step coverage fail; echo "  files outside the build (build tags, ignore directives, nested modules):"; echo "$hidden" | sed "s|$PWD/|  |" | head -20
else step coverage pass; fi

out="$(golangci-lint fmt --diff -c .golangci.yml ./... 2>&1)"; rc=$?
if [ $rc -eq 0 ] && [ -z "$out" ]; then step fmt pass
elif [ $rc -le 1 ] && rg -q '^\+\+\+ ' <<<"$out"; then step fmt fail; echo "$out" | head -20; echo "  run: golangci-lint fmt"
else step fmt fail; echo "  formatter error (exit $rc):"; echo "$out" | head -10; fi

# Lint with the root copy (identical, checked above) so paths are relative to the module.
out="$(golangci-lint run -c .golangci.yml --allow-parallel-runners ./... 2>&1)"; rc=$?
if [ $rc -eq 0 ]; then step lint pass; else step lint fail; echo "$out" | head -60; fi
# nolintlint findings on a line that also carries a used //nolint are dropped in a
# full run, so check the directives in their own pass.
out="$(golangci-lint run -c .golangci.yml --allow-parallel-runners --enable-only nolintlint ./... 2>&1)"; rc=$?
if [ $rc -eq 0 ]; then step nolint pass; else step nolint fail; echo "$out" | head -20; fi
# Only //nolint:<linter> // <reason> is accepted; other suppression syntaxes bypass nolintlint.
other="$(rg -n --glob '*.go' '#nosec|//\s*revive:disable|//\s*lint:(ignore|file-ignore)|//\s*golangci-lint:disable' . 2>&1)"; rrc=$?
if [ $rrc -eq 1 ]; then step suppress pass
elif [ $rrc -eq 0 ]; then step suppress fail; echo "  use //nolint:<linter> // <reason> instead:"; echo "$other" | head -10
else step suppress fail; echo "  search error: $other" | head -3; fi
# NilAway: nil flows the compiler accepts (unchecked map/return/field reads). Production
# code only; it has no suppression syntax, so guard the value (v, ok := m[k]; if v == nil).
# Built per Go version: a binary from an older toolchain cannot load newer standard library source.
nilaway_bin="${XDG_CACHE_HOME:-$HOME/.cache}/gobatt/nilaway-v0.0.0-20261130002130-cadf3902e013-$(go env GOVERSION)"
if [ -x "$nilaway_bin/nilaway" ] || GOBIN="$nilaway_bin" go install go.uber.org/nilaway/cmd/nilaway@v0.0.0-20261130002130-cadf3902e013; then
  out="$("$nilaway_bin/nilaway" -pretty-print=false -test=false -include-pkgs="$(go list -m)" ./... 2>&1)"; rc=$?
else out="could not install nilaway"; rc=1; fi
if [ $rc -eq 0 ]; then step nilaway pass
elif [ $rc -eq 3 ]; then step nilaway fail; echo "$out" | head -40
else step nilaway fail; echo "  nilaway error (exit $rc):"; echo "$out" | head -10; fi

profile=$(mktemp) || exit 2
events=$(mktemp) || exit 2
trap 'rm -f "$profile" "$events"' EXIT
owned=$(go list ./... | rg -v '/internal/db/sqlc$' | paste -sd, -) || exit 2
out="$(go test -race -count=1 -coverpkg="$owned" -coverprofile="$profile" -json ./... 2>&1)"; rc=$?
printf '%s\n' "$out" >"$events"
if python3 scripts/test-policy.py "$profile" "$events"; then step critical pass; else step critical fail; fi
pct=$(go tool cover -func="$profile" | awk '/^total:/ {gsub(/%/,"",$3); print $3}')
if awk -v pct="$pct" 'BEGIN{exit !(pct >= 50)}'; then step statements pass; else step statements fail; fi
echo "  owned statement coverage: ${pct:-unavailable}% (minimum 50%)"
ran="$(jq -Rn '[inputs | fromjson? | select(.Test != null and .Action == "pass")] | length' <<<"$out")"
if [ $rc -eq 0 ] && [ "${ran:-0}" -gt 0 ]; then step test pass
elif [ $rc -eq 0 ]; then step test fail; echo "  no tests ran: write tests"
else step test fail; jq -Rr 'fromjson? // {Output: (. + "\n")} | select(.Output != null) | .Output' <<<"$out" | rg -v '^=== (RUN|PAUSE|CONT)' | tail -40; fi

if ! scripts/e2e.sh; then step e2e fail; else step e2e pass; fi
if [ "$MODE" != fast ]; then
  out="$(scripts/vuln.sh 2>&1)"; rc=$?
  if [ $rc -eq 0 ]; then step vuln pass; else step vuln fail; echo "$out" | tail -20; fi
fi
if [ $fail -ne 0 ]; then echo "check: fail"; exit 1; fi
if [ "$MODE" = fast ]; then echo "check: partial (fast: govulncheck skipped)"; else echo "check: pass"; fi
exit 0
