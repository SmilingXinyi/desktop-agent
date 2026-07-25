#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="${ROOT}/bin"
mkdir -p "${OUT}"

VERSION="${VERSION:-dev}"
LDFLAGS="-s -w -X github.com/SmilingXinyi/desktop-agent/pkg/cli.Version=${VERSION}"

build_one() {
  local goos="$1"
  local goarch="$2"
  local ext=""
  if [[ "${goos}" == "windows" ]]; then
    ext=".exe"
  fi
  local name="agent-${goos}-${goarch}${ext}"
  echo "building ${name} (CGO_ENABLED=${CGO_ENABLED:-0})"
  GOOS="${goos}" GOARCH="${goarch}" CGO_ENABLED="${CGO_ENABLED:-0}" \
    go build -ldflags "${LDFLAGS}" -o "${OUT}/${name}" "${ROOT}/cmd/agent"
}

# Default: produce stub-capable binaries without CGO for CI artifacts.
# For production desktop builds, set CGO_ENABLED=1 on the target OS.
CGO_ENABLED="${CGO_ENABLED:-0}" build_one windows amd64
CGO_ENABLED="${CGO_ENABLED:-0}" build_one windows arm64
CGO_ENABLED="${CGO_ENABLED:-0}" build_one darwin amd64
CGO_ENABLED="${CGO_ENABLED:-0}" build_one darwin arm64
CGO_ENABLED="${CGO_ENABLED:-0}" build_one linux amd64

echo "artifacts in ${OUT}"
ls -la "${OUT}"
