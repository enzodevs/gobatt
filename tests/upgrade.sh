#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
export TMPDIR="$HOME/.cache/gobatt-tmp"
mkdir -p "$TMPDIR"
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
(cd "$root" && go build -o "$scratch/gobatt" ./cmd/gobatt)
"$scratch/gobatt" new "$scratch/app" --module example.test/upgrade
cd "$scratch/app"
path=internal/password/password.go
base=.gobatt/base/$path
cp "$root/internal/catalog/locksets/2026.10.0/overlays/$path.tmpl" "$path"
golangci-lint fmt "$path"
cp "$path" "$base"
python3 - <<'PY'
from pathlib import Path
p=Path('gobatt.toml');p.write_text(p.read_text().replace('2026.11.1','2026.10.0'))
PY
git add . && git -c user.name=acceptance -c user.email=test@localhost commit -qm 'Synthetic earlier release'
git clone -q --local . "$scratch/conflict"
echo '// Application-owned password policy documentation.' >>"$path"
git add . && git -c user.name=acceptance -c user.email=test@localhost commit -qm 'Document password policy locally'
"$scratch/gobatt" upgrade --check | rg -F "$path"
"$scratch/gobatt" upgrade
rg -F 'Application-owned' "$path"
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
  rc=0; "$scratch/gobatt" upgrade || rc=$?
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
    rg '2026.11.1' gobatt.toml
    test -z "$(git status --porcelain)"
  fi
done
echo 'Upgrade acceptance passed'
