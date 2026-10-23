#!/usr/bin/env bash
# Package bin/agent-* (+ matching mcp-*) into dist/:
#   - full archives (agent + mcp + README) for complete installs
#   - standalone binaries for one-file downloads (esp. Cursor MCP)
#   - checksums covering every file this run published
#     (CHECKSUMS_FILE, default checksums.txt)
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

# Zip the current directory to $1.
# Info-ZIP when it is installed. windows-latest does not ship zip; it does
# ship 7-Zip. PowerShell Compress-Archive is the last resort.
make_zip() {
  local archive="$1"
  if command -v zip >/dev/null 2>&1; then
    zip -qr "${archive}" .
    return
  fi

  local seven=""
  if command -v 7z >/dev/null 2>&1; then
    seven="$(command -v 7z)"
  elif command -v 7zz >/dev/null 2>&1; then
    seven="$(command -v 7zz)"
  elif [[ -x "/c/Program Files/7-Zip/7z.exe" ]]; then
    seven="/c/Program Files/7-Zip/7z.exe"
  fi
  if [[ -n "${seven}" ]]; then
    local out="${archive}"
    if command -v cygpath >/dev/null 2>&1; then
      out="$(cygpath -w "${archive}")"
    fi
    local -a inputs=()
    local entry had_dotglob=0 had_nullglob=0
    shopt -q dotglob && had_dotglob=1
    shopt -q nullglob && had_nullglob=1
    shopt -s nullglob dotglob
    for entry in *; do
      inputs+=("${entry}")
    done
    if [[ "${had_dotglob}" -eq 0 ]]; then
      shopt -u dotglob
    fi
    if [[ "${had_nullglob}" -eq 0 ]]; then
      shopt -u nullglob
    fi
    if [[ ${#inputs[@]} -eq 0 ]]; then
      echo "error: nothing to zip in ${PWD}" >&2
      exit 1
    fi
    "${seven}" a -tzip -bd "${out}" "${inputs[@]}" >/dev/null
    return
  fi

  if command -v powershell.exe >/dev/null 2>&1; then
    local out="${archive}"
    if command -v cygpath >/dev/null 2>&1; then
      out="$(cygpath -w "${archive}")"
    fi
    local ps_out="${out//\'/\'\'}"
    powershell.exe -NoProfile -NonInteractive -Command "Compress-Archive -Path (Get-ChildItem -Force -Name) -DestinationPath '${ps_out}' -Force"
    return
  fi

  echo "error: zip is not available and neither 7z nor PowerShell Compress-Archive was found" >&2
  exit 1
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
    (cd "${staging}" && make_zip "${archive}")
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
# Parallel release jobs set INCLUDE_SETUP_MACOS=0 on every platform but one
# so they do not upload the same asset name twice.
if [[ "${INCLUDE_SETUP_MACOS:-1}" != "0" && -f "${ROOT}/scripts/macos/setup.sh" ]]; then
  cp "${ROOT}/scripts/macos/setup.sh" "${DIST}/setup-macos.sh"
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
