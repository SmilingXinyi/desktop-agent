#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="${ROOT}/bin"
mkdir -p "${OUT}"

VERSION="${VERSION:-dev}"
CGO_ENABLED="${CGO_ENABLED:-0}"
LDFLAGS="-s -w -X github.com/SmilingXinyi/desktop-agent/pkg/cli.Version=${VERSION} -X github.com/SmilingXinyi/desktop-agent/pkg/server/mcp.Version=${VERSION}"

# Optional: BUILD_TARGETS="windows/amd64,darwin/arm64,linux/amd64"
BUILD_TARGETS="${BUILD_TARGETS:-windows/amd64,windows/arm64,darwin/amd64,darwin/arm64,linux/amd64,linux/arm64}"

build_one() {
  local goos="$1"
  local goarch="$2"
  local cmd="$3"
  local ext=""
  if [[ "${goos}" == "windows" ]]; then
    ext=".exe"
  fi
  local prefix="desktop-agent"
  if [[ "${cmd}" == "mcp" ]]; then
    prefix="desktop-agent-mcp"
  fi
  local name="${prefix}-${goos}-${goarch}${ext}"
  echo "building ${name} (CGO_ENABLED=${CGO_ENABLED} VERSION=${VERSION})"
  GOOS="${goos}" GOARCH="${goarch}" CGO_ENABLED="${CGO_ENABLED}" \
    go build -trimpath -ldflags "${LDFLAGS}" -o "${OUT}/${name}" "${ROOT}/cmd/${cmd}"
}

IFS=',' read -r -a targets <<< "${BUILD_TARGETS}"
for target in "${targets[@]}"; do
  target="$(echo "${target}" | xargs)"
  [[ -z "${target}" ]] && continue
  goos="${target%/*}"
  goarch="${target#*/}"
  build_one "${goos}" "${goarch}" agent
  build_one "${goos}" "${goarch}" mcp
done

echo "artifacts in ${OUT}"
ls -la "${OUT}"
