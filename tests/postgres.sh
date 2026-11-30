#!/usr/bin/env bash
set -euo pipefail
project=${1:?Pass a generated project containing jobs and rag}
root=$(cd "$(dirname "$0")/.." && pwd)
lockset=$(awk '/^lockset =/ {gsub(/[^0-9.]/,"",$3);print $3}' "$project/gobatt.toml")
lock="$root/internal/catalog/locksets/$lockset.json"
vector=$(jq -r '.extensions.vector' "$lock")
postgis=$(jq -r '.extensions.postgis' "$lock")
export TMPDIR="$HOME/.cache/gobatt-tmp"
tmp=$(mktemp -d)
name="gobatt-d2-${tmp##*/}"
name=${name,,}
image=""
cid=""
cleanup() {
  if [[ -n $cid ]]; then docker rm -fv "$cid" >/dev/null; fi
  if [[ -n $image ]]; then docker image rm "$image" >/dev/null; fi
  rm -rf -- "$tmp"
}
trap cleanup EXIT
for major in 18 19; do
  image="$name:$major"
  cat >"$tmp/Dockerfile" <<DOCKER
FROM pgvector/pgvector:${vector}-pg${major}-bookworm AS vec
FROM postgis/postgis:${major}-${postgis%.*}
COPY --from=vec /usr/lib/postgresql/${major}/lib/vector.so /usr/lib/postgresql/${major}/lib/vector.so
COPY --from=vec /usr/share/postgresql/${major}/extension/vector* /usr/share/postgresql/${major}/extension/
DOCKER
  docker build -q -t "$image" "$tmp"
  cid=$(docker run -d --name "$name-$major" -p 127.0.0.1::5432 -e POSTGRES_PASSWORD=d2-local "$image")
  ready=0
  for _ in {1..60}; do
    if docker exec "$cid" pg_isready -h 127.0.0.1 -U postgres >/dev/null 2>&1; then
      ready=1
      break
    fi
    sleep 1
  done
  test "$ready" = 1
  port=$(docker port "$cid" 5432/tcp | cut -d: -f2)
  docker exec "$cid" psql -v ON_ERROR_STOP=1 -U postgres -c 'CREATE EXTENSION IF NOT EXISTS postgis'
  (cd "$project" && DATABASE_URL="postgres://postgres:d2-local@127.0.0.1:$port/postgres?sslmode=disable" go run ./cmd/migrate)
  row=$(docker exec "$cid" psql -v ON_ERROR_STOP=1 -U postgres -Atc "SELECT current_setting('server_version'),(SELECT extversion FROM pg_extension WHERE extname='vector'),postgis_lib_version(), to_regclass('river_job') IS NOT NULL, '[1,0]'::halfvec <=> '[1,0]'::halfvec = 0, ST_Intersects(ST_Point(1,1),ST_Point(1,1))")
  echo "$row"
  [[ $row == "$major."*"|$vector|$postgis|t|t|t" ]]
  docker rm -fv "$cid" >/dev/null
  cid=""
  docker image rm "$image" >/dev/null
  image=""
done
