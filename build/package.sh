#!/usr/bin/env bash
# Package bin/agent-* (+ matching mcp-*) into dist/ archives + checksums.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="${ROOT}/bin"
DIST="${ROOT}/dist"
VERSION="${VERSION:-dev}"

rm -rf "${DIST}"
mkdir -p "${DIST}"

if [[ ! -d "${BIN}" ]] || [[ -z "$(ls -A "${BIN}" 2>/dev/null || true)" ]]; then
  echo "error: no binaries in ${BIN}; run build/build.sh first" >&2
  exit 1
fi

shopt -s nullglob
packaged=0
for bin in "${BIN}"/agent-*; do
  base="$(basename "${bin}")"
  # Only package release-style names: agent-<os>-<arch>[.exe|-nocgo]
  if [[ ! "${base}" =~ ^agent-[a-z0-9]+-[a-z0-9]+(-nocgo)?(\.exe)?$ ]]; then
    echo "skip non-release binary: ${base}"
    continue
  fi
  # Strip .exe for archive stem.
  stem="${base%.exe}"
  staging="${DIST}/staging-${stem}"
  rm -rf "${staging}"
  mkdir -p "${staging}"
  # Normalize binary name inside archive to agent[.exe]
  if [[ "${base}" == *.exe ]]; then
    cp "${bin}" "${staging}/agent.exe"
  else
    cp "${bin}" "${staging}/agent"
    chmod +x "${staging}/agent"
  fi

  # Pair mcp binary for the same os/arch when present.
  mcp_base="${base/agent-/mcp-}"
  mcp_bin="${BIN}/${mcp_base}"
  if [[ -f "${mcp_bin}" ]]; then
    if [[ "${mcp_base}" == *.exe ]]; then
      cp "${mcp_bin}" "${staging}/mcp.exe"
    else
      cp "${mcp_bin}" "${staging}/mcp"
      chmod +x "${staging}/mcp"
    fi
  else
    echo "warning: missing companion binary ${mcp_base}" >&2
  fi

  # User-facing quick start first (corrects how to enable the full pipeline).
  if [[ -f "${ROOT}/build/packaging/README.txt" ]]; then
    cp "${ROOT}/build/packaging/README.txt" "${staging}/README.txt"
  fi
  cp "${ROOT}/LICENSE" "${staging}/" 2>/dev/null || true
  cp "${ROOT}/AGENTS.md" "${staging}/" 2>/dev/null || true
  if [[ -f "${ROOT}/config/config.example.yaml" ]]; then
    cp "${ROOT}/config/config.example.yaml" "${staging}/config.example.yaml"
  fi

  if [[ "${base}" == *.exe ]]; then
    archive="${DIST}/${stem}-${VERSION}.zip"
    (cd "${staging}" && zip -qr "${archive}" .)
  else
    archive="${DIST}/${stem}-${VERSION}.tar.gz"
    tar -C "${staging}" -czf "${archive}" .
  fi
  rm -rf "${staging}"
  echo "packaged ${archive}"
  packaged=$((packaged + 1))
done

if [[ "${packaged}" -eq 0 ]]; then
  echo "error: no release binaries matched agent-<os>-<arch> in ${BIN}" >&2
  exit 1
fi

(
  cd "${DIST}"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum agent-*-"${VERSION}".* > checksums.txt
  else
    shasum -a 256 agent-*-"${VERSION}".* > checksums.txt
  fi
)

echo "dist contents:"
ls -la "${DIST}"
cat "${DIST}/checksums.txt"
