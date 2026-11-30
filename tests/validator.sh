#!/usr/bin/env bash
set -euo pipefail
project=${1:?Pass the generated project directory}
baseline=${2:?Pass the initial scaffold commit}
cd "$project"
git merge-base --is-ancestor "$baseline" HEAD
test "$baseline" != "$(git rev-parse HEAD)"
test -z "$(git status --porcelain)"
for kind in migrations queries; do
  root="internal/db/$kind"
  misplaced=$(git diff --no-renames --diff-filter=A --name-only "$baseline" HEAD -- \
    ":(glob)$root/*/**" ":(exclude)$root/app")
  if [[ -n $misplaced ]]; then
    printf 'Put product SQL in %s/app/. Added files in gobatt-owned directories:\n%s\n' "$root" "$misplaced" >&2
    exit 1
  fi
done
# Read ownership from the initial commit so edits to the pristine copy cannot hide a change.
while IFS= read -r -d '' path; do
  if git cat-file -e "$baseline:.gobatt/base/$path" 2>/dev/null; then
    printf 'Edited gobatt-owned Go file: %s. Register product code in cmd/server/app.go.\n' "$path" >&2
    exit 1
  fi
done < <(git diff --no-renames --name-only -z "$baseline" HEAD -- '*.go')
gobatt check
gobatt doctor | rg 'untested drift:'
git diff -U0 "$baseline" HEAD -- '*.go' | rg '^\+.*DefineScoped'
has_dependency_evidence() {
  local trailers field
  while IFS= read -r -d '' trailers; do
    for field in Role License Maintenance Alternative Risks; do
      if ! rg -q "^Dependency-$field:[[:blank:]]*[^[:space:]]" <<<"$trailers"; then
        continue 2
      fi
    done
    return 0
  done < <(git log --format='%(trailers:only,unfold)%x00' "$baseline"..HEAD)
  return 1
}
if ! has_dependency_evidence; then
  echo 'Record Dependency-Role:, Dependency-License:, Dependency-Maintenance:, Dependency-Alternative: and Dependency-Risks: with evidence in one commit trailer block.' >&2
  exit 1
fi
set -a
# shellcheck source=/dev/null
source .env.example
# shellcheck source=/dev/null
source .env
set +a
export AI_FAKE=1
unset GEMINI_API_KEY GEMINI_API_KEY_FILE
report=$(mktemp)
trap 'rm -f "$report"' EXIT
go test -count=1 -json -run '^(TestWorkspaceBookmarks|TestPhoneNormalization)$' ./... >"$report"
for test in TestWorkspaceBookmarks TestPhoneNormalization; do
  jq -es --arg test "$test" 'any(.[]; .Action=="pass" and .Test==$test)' "$report" >/dev/null
done
echo 'Automated validator criteria passed. Complete the feature review in tests/validator.md.'
