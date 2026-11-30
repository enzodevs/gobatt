#!/usr/bin/env bash
# Install the catalog's host tools into a CI-owned directory.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
id=$(awk '/Current[[:space:]]*=[[:space:]]*"/ {gsub(/"/,"",$3);print $3}' "$root/internal/catalog/catalog.go")
lock="$root/internal/catalog/locksets/$id.json"
toolchain=$(jq -r '.go' "$lock")
export GOTOOLCHAIN="go$toolchain"
tools_dir=${1:?Pass a directory for CI tools}
mkdir -p "$tools_dir/bin"
export GOBIN="$tools_dir/bin" PATH="$tools_dir/bin:$PATH"
install_go() { go install "$2@$(jq -r --arg mod "$1" '.modules[$mod]' "$lock")"; }
install_go github.com/golangci/golangci-lint/v2 github.com/golangci/golangci-lint/v2/cmd/golangci-lint
install_go golang.org/x/vuln golang.org/x/vuln/cmd/govulncheck
install_go go.uber.org/nilaway go.uber.org/nilaway/cmd/nilaway
if [[ -n ${GITHUB_PATH:-} ]]; then echo "$GOBIN" >>"$GITHUB_PATH"; fi
if [[ ${2:-} == --check-only ]]; then exit 0; fi

install_go github.com/sqlc-dev/sqlc github.com/sqlc-dev/sqlc/cmd/sqlc
mkdir -p "$tools_dir/docker/cli-plugins"
version=$(jq -r '.modules["github.com/docker/compose/v5"]' "$lock")
(
  cd "$tools_dir/docker/cli-plugins"
  artifact=docker-compose-linux-x86_64
  curl -fsSLo "$artifact" "https://github.com/docker/compose/releases/download/$version/$artifact"
  curl -fsSLo "$artifact.sha256" "https://github.com/docker/compose/releases/download/$version/$artifact.sha256"
  sha256sum -c "$artifact.sha256"
  chmod 700 "$artifact"
  mv "$artifact" docker-compose
)
if [[ -n ${GITHUB_ENV:-} ]]; then echo "DOCKER_CONFIG=$tools_dir/docker" >>"$GITHUB_ENV"; fi
