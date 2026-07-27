#!/usr/bin/env bash
# macOS post-download setup for desktop-agent (agent + mcp).
#
# What this CAN automate:
#   - Remove Gatekeeper quarantine (com.apple.quarantine)
#   - Ad-hoc codesign (reduces some "damaged/blocked" prompts)
#   - Open System Settings → Privacy panes (Accessibility / Screen Recording)
#   - Optionally run ./agent inspect
#
# What macOS will NOT allow without a human click:
#   - Actually granting Accessibility / Screen Recording (TCC). You must toggle
#     the app on in System Settings after the panes open.
#
# Usage:
#   ./setup-macos.sh                 # binaries in current directory
#   ./setup-macos.sh /path/to/dir    # directory that contains agent / mcp
#   ./setup-macos.sh --no-open       # skip opening System Settings
#   ./setup-macos.sh --inspect       # run ./agent inspect at the end
set -euo pipefail

OPEN_SETTINGS=1
RUN_INSPECT=0
TARGET_DIR=""

usage() {
  sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//'
  exit 0
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -h|--help) usage ;;
    --no-open) OPEN_SETTINGS=0; shift ;;
    --inspect) RUN_INSPECT=1; shift ;;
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

if [[ -z "${TARGET_DIR}" ]]; then
  TARGET_DIR="$(cd "$(dirname "$0")" && pwd)"
else
  TARGET_DIR="$(cd "${TARGET_DIR}" && pwd)"
fi

echo "==> desktop-agent macOS setup"
echo "    dir: ${TARGET_DIR}"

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
  echo "       put agent and/or mcp here, or pass the directory as an argument" >&2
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
