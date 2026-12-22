#!/usr/bin/env bash
# Quality gate for agent-written Go. Exit 0 = nothing blocking.
# gobatt:only backend
#   check.sh        full gate: drift, services, generated code, coverage, format, lint, nolint reasons, suppressions, nilaway, tests, API smoke test, govulncheck
# gobatt:end-only
# gobatt:only gate
#   check.sh        full gate: drift, coverage, format, lint, nolint reasons, suppressions, nilaway, tests, govulncheck
# gobatt:end-only
#   check.sh fast   excludes govulncheck and labels the partial run.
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
# A step lasts from the end of the previous one; extra adds work that ran earlier.
extra=0
lap() { local now=${EPOCHREALTIME:-${SECONDS}.000000}; now=${now/[.,]/}; took=$(((now - last) / 1000)); last=$now; }
last=0; lap
step() {
  lap
  printf '%s %s %s %s\n' "$(wc -c < "$GOBATT_GATE_LOG")" "$1" "$2" "$((took + extra))" >> "$GOBATT_GATE_STEPS"
  extra=0
  printf '%-12s %s\n' "$1" "$2"; [ "$2" = pass ] || fail=1; }

if cmp -s "$G/golangci.yml" .golangci.yml; then step drift pass; else
  step drift fail; echo "  .golangci.yml differs from $G/golangci.yml: fix the code, do not change the lint config"; fi

# gobatt:only backend
if out=$(docker compose --env-file /dev/null up -d --wait 2>&1); then step compose pass; else
  step compose fail; echo "$out"; docker compose --env-file /dev/null logs; exit 1; fi
if out=$(scripts/generated-drift.sh 2>&1); then step generated pass; else step generated fail; echo "$out"; fi
echo "$out"
# gobatt:end-only

# Every first-party .go file must be part of a package the gate builds (build tags,
# go.mod ignore directives or nested modules can hide files from lint and tests).
# shellcheck disable=SC2016 # Go template, not shell
listed="$(go list -e -f '{{$d := .Dir}}{{range .GoFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}{{range .TestGoFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}{{range .XTestGoFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}' ./... 2>&1)"; lrc=$?
# Relative paths: a dot directory above the project must not hide every file.
present="$(find . -name '*.go' -not -path '*/node_modules/*' -not -path '*/vendor/*' -not -path '*/testdata/*' -not -path '*/.*/*' | sed "s|^\.|$PWD|" | sort)"
hidden="$(comm -23 <(echo "$present") <(echo "$listed" | sort -u))"
if [ $lrc -ne 0 ]; then step coverage fail; echo "$listed"
elif [ -n "$hidden" ]; then step coverage fail; echo "  files outside the build (build tags, ignore directives, nested modules):"; printf '%s\n' "${hidden//"$PWD"\//  }"
else step coverage pass; fi

out="$(golangci-lint fmt --diff -c .golangci.yml ./... 2>&1)"; rc=$?
if [ $rc -eq 0 ] && [ -z "$out" ]; then step fmt pass
elif [ $rc -le 1 ] && rg -q '^\+\+\+ ' <<<"$out"; then step fmt fail; echo "$out"; echo "  run: golangci-lint fmt"
else step fmt fail; echo "  formatter error (exit $rc):"; echo "$out"; fi

# Lint with the root copy (identical, checked above) so paths are relative to the module.
out="$(golangci-lint run -c .golangci.yml --allow-parallel-runners ./... 2>&1)"; rc=$?
if [ $rc -eq 0 ]; then step lint pass; else step lint fail; echo "$out"; fi
# nolintlint findings on a line that also carries a used //nolint are dropped in a
# full run, so check the directives in their own pass.
out="$(golangci-lint run -c .golangci.yml --allow-parallel-runners --enable-only nolintlint ./... 2>&1)"; rc=$?
if [ $rc -eq 0 ]; then step nolint pass; else step nolint fail; echo "$out"; fi
# Only //nolint:<linter> // <reason> is accepted; other suppression syntaxes bypass nolintlint.
other="$(rg -n --glob '*.go' '#nosec|//\s*revive:disable|//\s*lint:(ignore|file-ignore)|//\s*golangci-lint:disable' . 2>&1)"; rrc=$?
if [ $rrc -eq 1 ]; then step suppress pass
elif [ $rrc -eq 0 ]; then step suppress fail; echo "  use //nolint:<linter> // <reason> instead:"; echo "$other"
else step suppress fail; echo "  search error: $other"; fi
# NilAway: nil flows the compiler accepts (unchecked map/return/field reads). Production
# code only; it has no suppression syntax, so guard the value (v, ok := m[k]; if v == nil).
# Built per Go version: a binary from an older toolchain cannot load newer standard library source.
nilaway_bin="${XDG_CACHE_HOME:-$HOME/.cache}/gobatt/nilaway-@@nilaway@@-$(go env GOVERSION)"
if [ -x "$nilaway_bin/nilaway" ] || GOBIN="$nilaway_bin" go install go.uber.org/nilaway/cmd/nilaway@@@nilaway@@; then
  out="$("$nilaway_bin/nilaway" -pretty-print=false -test=false -include-pkgs="$(go list -m)" ./... 2>&1)"; rc=$?
else out="could not install nilaway"; rc=1; fi
if [ $rc -eq 0 ]; then step nilaway pass
elif [ $rc -eq 3 ]; then step nilaway fail; echo "$out"
else step nilaway fail; echo "  nilaway error (exit $rc):"; echo "$out"; fi

profile=$(mktemp) || exit 2
events=$GOBATT_TEST_EVENTS
trap 'rm -f "$profile"' EXIT
# gobatt:only backend
owned=$(go list ./... | rg -v '/internal/db/sqlc$' | paste -sd, -) || exit 2
# gobatt:end-only
# gobatt:only gate
owned=$(go list ./... | paste -sd, -) || exit 2
# gobatt:end-only
out="$(go test -race -count=1 -coverpkg="$owned" -coverprofile="$profile" -json ./... 2>&1)"; rc=$?
lap; testing=$took
printf '%s\n' "$out" >"$events"
if policy=$(python3 scripts/test-policy.py "$profile" "$events" 2>&1); then step critical pass; else step critical fail; fi
echo "$policy"
pct=$(go tool cover -func="$profile" | awk '/^total:/ {gsub(/%/,"",$3); print $3}')
if awk -v pct="$pct" 'BEGIN{exit !(pct >= 50)}'; then step statements pass; else step statements fail; fi
echo "  owned statement coverage: ${pct:-unavailable}% (minimum 50%)"
ran="$(jq -Rn '[inputs | fromjson? | select(.Test != null and .Action == "pass")] | length' <<<"$out")"
extra=$testing
if [ $rc -eq 0 ] && [ "${ran:-0}" -gt 0 ]; then step test pass
elif [ $rc -eq 0 ]; then step test fail; echo "  no tests ran: write tests"
else step test fail; jq -Rr 'fromjson? // {Output: (. + "\n")} | select(.Output != null) | .Output' <<<"$out" | rg -v '^=== (RUN|PAUSE|CONT)'; fi

# gobatt:only backend
# API smoke test: boots the server on a free local port and sends it a few HTTP
# requests (go test ./tests/e2e). No browser, no deployed environment, no load.
if out=$(scripts/e2e.sh 2>&1); then step api-smoke pass; else step api-smoke fail; fi
echo "$out"
# gobatt:end-only
if [ "$MODE" != fast ]; then
  out="$(scripts/vuln.sh 2>&1)"; rc=$?
  if [ $rc -eq 0 ]; then step vuln pass; else step vuln fail; echo "$out"; fi
fi
exit "$fail"
