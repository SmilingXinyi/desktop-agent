#!/usr/bin/env bash
# macOS post-download setup for desktop-agent (agent + mcp).
#
# What this CAN automate:
#   - (Optional) Download mcp / agent binaries into the current directory
#   - Remove Gatekeeper quarantine (com.apple.quarantine)
#   - Ad-hoc codesign (reduces some "damaged/blocked" prompts)
#   - Open System Settings → Privacy panes (Accessibility / Screen Recording)
#   - Optionally run ./agent inspect
#   - Self-delete when run as a file with --ephemeral (pipe mode never lands on disk)
#
# What macOS will NOT allow without a human click:
#   - Actually granting Accessibility / Screen Recording (TCC). You must toggle
#     the app on in System Settings after the panes open.
#
# Usage:
#   # Recommended — pipe (script never saved to disk):
#   curl -fsSL <release>/setup-macos.sh | bash -s -- --download mcp
#   curl -fsSL <release>/setup-macos.sh | bash -s -- --download agent
#   curl -fsSL <release>/setup-macos.sh | bash -s -- --download all
#
#   # Or download then self-delete:
#   curl -fsSL <release>/setup-macos.sh -o setup-macos.sh
#   bash setup-macos.sh --download mcp --ephemeral
#
#   ./setup-macos.sh                 # binaries already in current / script dir
#   ./setup-macos.sh /path/to/dir    # directory that contains agent / mcp
#   ./setup-macos.sh --no-open       # skip opening System Settings
#   ./setup-macos.sh --inspect       # run ./agent inspect at the end
set -euo pipefail

OPEN_SETTINGS=1
RUN_INSPECT=0
EPHEMERAL=0
DOWNLOAD="" # mcp | agent | all
TARGET_DIR=""
REPO="${DESKTOP_AGENT_REPO:-SmilingXinyi/desktop-agent}"
VERSION="${DESKTOP_AGENT_VERSION:-v0.2.5}"

usage() {
  sed -n '2,35p' "$0" 2>/dev/null | sed 's/^# \{0,1\}//' || true
  exit 0
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -h|--help) usage ;;
    --no-open) OPEN_SETTINGS=0; shift ;;
    --inspect) RUN_INSPECT=1; shift ;;
    --ephemeral) EPHEMERAL=1; shift ;;
    --download)
      DOWNLOAD="${2:-}"
      if [[ -z "${DOWNLOAD}" ]]; then
        echo "error: --download requires mcp|agent|all" >&2
        exit 2
      fi
      shift 2
      ;;
    --download=*)
      DOWNLOAD="${1#*=}"
      shift
      ;;
    --version)
      VERSION="${2:-}"
      shift 2
      ;;
    --version=*)
      VERSION="${1#*=}"
      shift
      ;;
    --*) echo "unknown flag: $1" >&2; exit 2 ;;
    *)
      if [[ -n "${TARGET_DIR}" ]]; then
        echo "unexpected argument: $1" >&2
        exit 2
      fi
      TARGET_DIR="$1"
      shift
      ;;
  esac
done

if [[ "$(uname -s)" != "Darwin" ]]; then
  echo "error: this script is for macOS only (uname=$(uname -s))" >&2
  exit 1
fi

# When piped via curl|bash, $0 is not a real file — use the current working directory.
if [[ -z "${TARGET_DIR}" ]]; then
  if [[ -n "${BASH_SOURCE[0]:-}" && -f "${BASH_SOURCE[0]}" ]]; then
    TARGET_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
  elif [[ -f "$0" ]]; then
    TARGET_DIR="$(cd "$(dirname "$0")" && pwd)"
  else
    TARGET_DIR="$(pwd)"
  fi
else
  TARGET_DIR="$(cd "${TARGET_DIR}" && pwd)"
fi

arch_raw="$(uname -m)"
case "${arch_raw}" in
  arm64|aarch64) ARCH="arm64" ;;
  x86_64|amd64) ARCH="amd64" ;;
  *)
    echo "error: unsupported macOS arch: ${arch_raw}" >&2
    exit 1
    ;;
esac

echo "==> desktop-agent macOS setup"
echo "    dir: ${TARGET_DIR}"
echo "    arch: ${ARCH}"
echo "    version: ${VERSION}"

download_asset() {
  local asset="$1"
  local out="$2"
  local url="https://github.com/${REPO}/releases/download/${VERSION}/${asset}"
  echo "    downloading ${asset} -> ${out}"
  local curl_args=(-fsSL --location --output "${out}")
  if [[ -n "${GITHUB_TOKEN:-}${GH_TOKEN:-}" ]]; then
    local token="${GITHUB_TOKEN:-${GH_TOKEN}}"
    curl_args+=(-H "Authorization: Bearer ${token}" -H "Accept: application/octet-stream")
  fi
  if ! curl "${curl_args[@]}" "${url}"; then
    echo "error: failed to download ${url}" >&2
    echo "       set DESKTOP_AGENT_VERSION / GITHUB_TOKEN if the release is private or renamed" >&2
    exit 1
  fi
  chmod +x "${out}"
}

maybe_download() {
  local kind="$1"
  case "${kind}" in
    mcp)
      if [[ -f "${TARGET_DIR}/mcp" ]]; then
        echo "    mcp already present, skip download"
        return 0
      fi
      download_asset "mcp-darwin-${ARCH}" "${TARGET_DIR}/mcp"
      ;;
    agent)
      if [[ -f "${TARGET_DIR}/agent" ]]; then
        echo "    agent already present, skip download"
        return 0
      fi
      download_asset "agent-darwin-${ARCH}" "${TARGET_DIR}/agent"
      ;;
    *)
      echo "error: unknown download kind: ${kind}" >&2
      exit 2
      ;;
  esac
}

if [[ -n "${DOWNLOAD}" ]]; then
  echo "==> download binaries from GitHub Releases"
  case "${DOWNLOAD}" in
    mcp) maybe_download mcp ;;
    agent|server) maybe_download agent ;;
    all|both)
      maybe_download mcp
      maybe_download agent
      ;;
    *)
      echo "error: --download must be mcp|agent|all (got: ${DOWNLOAD})" >&2
      exit 2
      ;;
  esac
fi

bins=()
for name in agent mcp; do
  p="${TARGET_DIR}/${name}"
  if [[ -f "${p}" ]]; then
    bins+=("${p}")
  fi
done

if [[ "${#bins[@]}" -eq 0 ]]; then
  # Also accept standalone release names dropped into the folder.
  shopt -s nullglob
  for p in "${TARGET_DIR}"/agent-darwin-* "${TARGET_DIR}"/mcp-darwin-*; do
    [[ -f "${p}" ]] || continue
    bins+=("${p}")
  done
  shopt -u nullglob
fi

if [[ "${#bins[@]}" -eq 0 ]]; then
  echo "error: no agent/mcp binaries found in ${TARGET_DIR}" >&2
  echo "       put agent and/or mcp here, or re-run with --download mcp|agent|all" >&2
  exit 1
fi

echo "==> binaries"
for b in "${bins[@]}"; do
  echo "    - ${b}"
  chmod +x "${b}" || true
done

echo "==> remove quarantine attributes (Gatekeeper download flag)"
for b in "${bins[@]}"; do
  if xattr -p com.apple.quarantine "${b}" >/dev/null 2>&1; then
    xattr -d com.apple.quarantine "${b}" 2>/dev/null || xattr -dr com.apple.quarantine "${b}" || true
    echo "    cleared quarantine: $(basename "${b}")"
  else
    echo "    no quarantine: $(basename "${b}")"
  fi
done
# Clear quarantine on the directory tree as well (archives extract with xattrs).
xattr -dr com.apple.quarantine "${TARGET_DIR}" 2>/dev/null || true

if command -v codesign >/dev/null 2>&1; then
  echo "==> ad-hoc codesign (optional; helps some blocked-app prompts)"
  for b in "${bins[@]}"; do
    if codesign --force --sign - "${b}" 2>/dev/null; then
      echo "    signed: $(basename "${b}")"
    else
      echo "    codesign skipped/failed: $(basename "${b}")"
    fi
  done
else
  echo "==> codesign not found; skip ad-hoc signing"
fi

open_privacy_pane() {
  local label="$1"
  shift
  local url
  for url in "$@"; do
    if open "${url}" 2>/dev/null; then
      echo "    opened ${label}"
      return 0
    fi
  done
  echo "    could not open ${label} automatically; open System Settings manually" >&2
  return 1
}

if [[ "${OPEN_SETTINGS}" -eq 1 ]]; then
  echo "==> open Privacy & Security panes (you must enable the toggles yourself)"
  # Try modern Settings URLs first, then legacy Preference Pane URLs.
  open_privacy_pane "Accessibility" \
    "x-apple.systempreferences:com.apple.settings.PrivacySecurity.extension?Privacy_Accessibility" \
    "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility" \
    || true
  sleep 1
  open_privacy_pane "Screen Recording" \
    "x-apple.systempreferences:com.apple.settings.PrivacySecurity.extension?Privacy_ScreenCapture" \
    "x-apple.systempreferences:com.apple.preference.security?Privacy_ScreenCapture" \
    || true

  echo
  echo "In System Settings, enable BOTH for each binary you will run:"
  for b in "${bins[@]}"; do
    echo "    [ ] $(basename "${b}")   ($(basename "${b}") path: ${b})"
  done
  echo "    Privacy & Security → Accessibility"
  echo "    Privacy & Security → Screen Recording"
  echo
  echo "If the app is missing from the list: click +, select the binary, then toggle ON."
  echo "After granting Screen Recording, quit and relaunch the app (required by macOS)."
fi

if [[ "${RUN_INSPECT}" -eq 1 ]]; then
  agent_bin=""
  if [[ -x "${TARGET_DIR}/agent" ]]; then
    agent_bin="${TARGET_DIR}/agent"
  else
    shopt -s nullglob
    for p in "${TARGET_DIR}"/agent-darwin-*; do
      [[ -x "${p}" ]] || continue
      agent_bin="${p}"
      break
    done
    shopt -u nullglob
  fi
  if [[ -n "${agent_bin}" ]]; then
    echo "==> running: ${agent_bin} inspect"
    "${agent_bin}" inspect || true
  else
    echo "==> no agent binary to inspect; skip"
  fi
fi

echo "==> done"
echo "Tips:"
echo "  Local MCP:     ${TARGET_DIR}/mcp"
echo "  Remote MCP:    ${TARGET_DIR}/mcp --remote http://HOST:8080 --token TOKEN"
echo "  Verify agent:  ${TARGET_DIR}/agent inspect"

# Self-delete only when we were executed as a real file (not curl|bash).
if [[ "${EPHEMERAL}" -eq 1 ]]; then
  self=""
  if [[ -n "${BASH_SOURCE[0]:-}" && -f "${BASH_SOURCE[0]}" ]]; then
    self="${BASH_SOURCE[0]}"
  elif [[ -f "$0" ]]; then
    self="$0"
  fi
  if [[ -n "${self}" ]]; then
    echo "==> ephemeral: removing ${self}"
    rm -f "${self}" || true
  fi
fi
