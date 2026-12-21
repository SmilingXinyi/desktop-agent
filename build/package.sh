#!/usr/bin/env bash
# Package bin/desktop-agent-* (+ matching desktop-agent-mcp-*) into dist/
# as standalone binaries. Release assets are one file per binary (no archives).
# Also publishes the macOS install helper and checksums for every file this
# run produced (CHECKSUMS_FILE, default checksums.txt).
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="${ROOT}/bin"
DIST="${ROOT}/dist"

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
for bin in "${BIN}"/desktop-agent-*; do
  base="$(basename "${bin}")"
  # Skip the MCP companion; it is published next to the matching CLI binary.
  if [[ "${base}" == desktop-agent-mcp-* ]]; then
    continue
  fi
  # Only package release-style names: desktop-agent-<os>-<arch>[.exe|-nocgo]
  if [[ ! "${base}" =~ ^desktop-agent-[a-z0-9]+-[a-z0-9]+(-nocgo)?(\.exe)?$ ]]; then
    echo "skip non-release binary: ${base}"
    continue
  fi

  publish_standalone "${bin}"

  mcp_base="${base/desktop-agent-/desktop-agent-mcp-}"
  mcp_bin="${BIN}/${mcp_base}"
  if [[ -f "${mcp_bin}" ]]; then
    publish_standalone "${mcp_bin}"
  else
    echo "warning: missing companion binary ${mcp_base}" >&2
  fi

  packaged=$((packaged + 1))
done

if [[ "${packaged}" -eq 0 ]]; then
  echo "error: no release binaries matched desktop-agent-<os>-<arch> in ${BIN}" >&2
  exit 1
fi

# Publish the macOS installer as a release asset. Parallel release jobs set
# INCLUDE_SETUP_MACOS=0 on every platform but one so they do not upload the
# same asset name twice. install.sh and setup-macos.sh are the same script;
# setup-macos.sh keeps existing download URLs working.
if [[ "${INCLUDE_SETUP_MACOS:-1}" != "0" && -f "${ROOT}/scripts/macos/install.sh" ]]; then
  cp "${ROOT}/scripts/macos/install.sh" "${DIST}/install.sh"
  chmod +x "${DIST}/install.sh"
  echo "standalone ${DIST}/install.sh"
  cp "${ROOT}/scripts/macos/install.sh" "${DIST}/setup-macos.sh"
  chmod +x "${DIST}/setup-macos.sh"
  echo "standalone ${DIST}/setup-macos.sh"
fi

# CHECKSUMS_FILE is a file name inside dist/, not a path. Release jobs pass
# checksums-<os>-<arch>.txt so parallel uploads do not replace one another.
checksums_name="$(basename "${CHECKSUMS_FILE:-checksums.txt}")"
(
  cd "${DIST}"
  files=()
  while IFS= read -r f; do
    [[ -z "${f}" ]] && continue
    files+=("${f}")
  done < <(find . -maxdepth 1 -type f ! -name 'checksums.txt' ! -name "${checksums_name}" ! -name 'staging-*' | sed 's|^\./||' | sort)
  if [[ "${#files[@]}" -eq 0 ]]; then
    echo "error: nothing to checksum in ${DIST}" >&2
    exit 1
  fi
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "${files[@]}" > "${checksums_name}"
  else
    shasum -a 256 "${files[@]}" > "${checksums_name}"
  fi
)

echo "dist contents:"
ls -la "${DIST}"
cat "${DIST}/${checksums_name}"
