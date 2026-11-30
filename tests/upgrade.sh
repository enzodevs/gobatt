#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
export TMPDIR="$HOME/.cache/gobatt-tmp"
mkdir -p "$TMPDIR"
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
(cd "$root" && go build -o "$scratch/gobatt" ./cmd/gobatt)
# Build a fixture CLI from the same release source, selecting the embedded
# historical lockset. All base files, checksums and module pins come from it.
git clone -q --local "$root" "$scratch/old-source"
git -C "$root" diff --binary HEAD >"$scratch/candidate.patch"
if [[ -s "$scratch/candidate.patch" ]]; then git -C "$scratch/old-source" apply "$scratch/candidate.patch"; fi
python3 - "$scratch/old-source/internal/catalog/catalog.go" <<'PYFIXTURE'
from pathlib import Path
import re,sys
p=Path(sys.argv[1]);p.write_text(re.sub(r'(Current\s*=\s*")[^"]+', r'\g<1>2026.10.0',p.read_text()))
PYFIXTURE
(cd "$scratch/old-source" && go build -o "$scratch/previous" ./cmd/gobatt)
"$scratch/previous" new "$scratch/app" --module example.test/upgrade
cd "$scratch/app"
path=internal/password/password.go
git clone -q --local . "$scratch/conflict"
echo '// Application-owned password policy documentation.' >>"$path"
printf '\n// Local product registration.\n' >>cmd/server/app.go
hook=$(git hash-object cmd/server/app.go)
git add . && git -c user.name=acceptance -c user.email=test@localhost commit -qm 'Document password policy locally'
"$scratch/gobatt" upgrade --check | rg -F "$path"
"$scratch/gobatt" upgrade
rg -F 'Application-owned' "$path"
test "$(git hash-object cmd/server/app.go)" = "$hook"
test ! -e .gobatt/base/cmd/server/app.go
test -z "$(git status --porcelain)"
cd "$scratch/conflict"
python3 - "$path" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);p.write_text(p.read_text().replace('Previous lockset policy.', 'Owner lockset policy.'))
PY
git add . && git -c user.name=acceptance -c user.email=test@localhost commit -qm 'Edit shared policy line'
head=$(git rev-parse HEAD)
for action in abort continue; do
  rc=0
  "$scratch/gobatt" upgrade || rc=$?
  test "$rc" = 4
  rg '^<<<<<<< ' "$path"
  if [[ $action == abort ]]; then
    "$scratch/gobatt" upgrade --abort
    test "$head" = "$(git rev-parse HEAD)"
    test -z "$(git status --porcelain)"
  else
    git show "HEAD:$path" >"$path"
    "$scratch/gobatt" upgrade --continue
    rg -F 'Owner lockset policy' "$path"
    test "$(git show HEAD:gobatt.toml | awk '/^lockset =/ {print $3}')" != "'2026.10.0'"
    test -z "$(git status --porcelain)"
  fi
done
previous_lock=${GOBATT_PREVIOUS_LOCKSET:-2026.11.1}
if [[ $previous_lock != '2026.10.0' ]]; then
  python3 - "$scratch/old-source/internal/catalog/catalog.go" "$previous_lock" <<'PYFIXTURE'
from pathlib import Path
import sys
p=Path(sys.argv[1]);p.write_text(p.read_text().replace('"2026.10.0"', '"'+sys.argv[2]+'"',1))
PYFIXTURE
  (cd "$scratch/old-source" && go build -o "$scratch/previous" ./cmd/gobatt)
  prior_selection=ai,chat
  if [[ $previous_lock == 2026.11.1 ]]; then prior_selection=ai; fi
  "$scratch/previous" new "$scratch/prior" --module example.test/prior --with "$prior_selection"
  cd "$scratch/prior"
  echo '// Application-owned password policy documentation.' >>"$path"
  git add "$path" && git -c user.name=acceptance -c user.email=test@localhost commit -qm 'Extend previous release'
  "$scratch/gobatt" upgrade
  rg 'Application-owned' "$path"
  test -f internal/chat/service.go
  rg -F "'chat'" gobatt.toml
  test -z "$(git status --porcelain)"
fi
echo 'Upgrade acceptance passed'
