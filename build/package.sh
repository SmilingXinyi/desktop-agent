#!/usr/bin/env bash
# Package bin/agent-* (+ matching mcp-*) into dist/:
#   - full archives (agent + mcp + README) for complete installs
#   - standalone binaries for one-file downloads (esp. Cursor MCP)
#   - checksums.txt covering every published artifact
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

publish_standalone() {
  local src="$1"
  local base
  base="$(basename "${src}")"
  local dest="${DIST}/${base}"
  cp "${src}" "${dest}"
  if [[ "${dest}" != *.exe ]]; then
    chmod +x "${dest}"
  fi
  echo "standalone ${dest}"
}

shopt -s nullglob
packaged=0
for bin in "${BIN}"/agent-*; do
  base="$(basename "${bin}")"
  # Only package release-style names: agent-<os>-<arch>[.exe|-nocgo]
  if [[ ! "${base}" =~ ^agent-[a-z0-9]+-[a-z0-9]+(-nocgo)?(\.exe)?$ ]]; then
    echo "skip non-release binary: ${base}"
    continue
  fi

  publish_standalone "${bin}"

  stem="${base%.exe}"
  staging="${DIST}/staging-${stem}"
  rm -rf "${staging}"
  mkdir -p "${staging}"

  if [[ "${base}" == *.exe ]]; then
    cp "${bin}" "${staging}/agent.exe"
  else
    cp "${bin}" "${staging}/agent"
    chmod +x "${staging}/agent"
  fi

  mcp_base="${base/agent-/mcp-}"
  mcp_bin="${BIN}/${mcp_base}"
  if [[ -f "${mcp_bin}" ]]; then
    publish_standalone "${mcp_bin}"
    if [[ "${mcp_base}" == *.exe ]]; then
      cp "${mcp_bin}" "${staging}/mcp.exe"
    else
      cp "${mcp_bin}" "${staging}/mcp"
      chmod +x "${staging}/mcp"
    fi
  else
    echo "warning: missing companion binary ${mcp_base}" >&2
  fi

  if [[ -f "${ROOT}/build/packaging/README.txt" ]]; then
    cp "${ROOT}/build/packaging/README.txt" "${staging}/README.txt"
  fi
  if [[ -f "${ROOT}/scripts/macos/setup.sh" ]]; then
    cp "${ROOT}/scripts/macos/setup.sh" "${staging}/setup-macos.sh"
    chmod +x "${staging}/setup-macos.sh"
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

  # Also publish the macOS setup helper as a standalone release asset.
  if [[ -f "${ROOT}/scripts/macos/setup.sh" ]]; then
    cp "${ROOT}/scripts/macos/setup.sh" "${DIST}/setup-macos.sh"
    chmod +x "${DIST}/setup-macos.sh"
    echo "standalone ${DIST}/setup-macos.sh"
  fi

(
  cd "${DIST}"
  mapfile -t files < <(find . -maxdepth 1 -type f ! -name 'checksums.txt' ! -name 'staging-*' | sed 's|^\./||' | sort)
  if [[ "${#files[@]}" -eq 0 ]]; then
    echo "error: nothing to checksum in ${DIST}" >&2
    exit 1
  fi
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "${files[@]}" > checksums.txt
  else
    shasum -a 256 "${files[@]}" > checksums.txt
  fi
)

echo "dist contents:"
ls -la "${DIST}"
cat "${DIST}/checksums.txt"
