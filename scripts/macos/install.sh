#!/bin/sh
# macOS installer for desktop-agent (CLI + MCP).
#
# Private repo one-liner (script is not saved to disk):
#   export GITHUB_TOKEN=...   # repo read access
#   curl -fsSL \
#     -H "Authorization: Bearer ${GITHUB_TOKEN}" \
#     -H "Accept: application/vnd.github.raw" \
#     "https://api.github.com/repos/SmilingXinyi/desktop-agent/contents/scripts/macos/install.sh?ref=main" | sh
#
# Re-run the same command to update. Installs into ~/.local/bin by default so
# `desktop-agent` and `desktop-agent-mcp` can be started from any directory
# once that folder is on PATH.
#
# Environment:
#   DESKTOP_AGENT_VERSION       Pin a tag (default: latest GitHub Release)
#   DESKTOP_AGENT_INSTALL_DIR   Install directory (default: ~/.local/bin)
#   DESKTOP_AGENT_REPO          GitHub repo (default: SmilingXinyi/desktop-agent)
#   GITHUB_TOKEN / GH_TOKEN     Required while the GitHub repo is private
#
# Flags:
#   --version TAG
#   --prefix DIR
#   --no-open          Do not open Privacy & Security panes
#   --no-modify-path   Do not append the install dir to the shell rc file
#   --inspect          Run `desktop-agent inspect` after install
#   -h, --help
set -eu

OPEN_SETTINGS=1
MODIFY_PATH=1
RUN_INSPECT=0
REPO="${DESKTOP_AGENT_REPO:-SmilingXinyi/desktop-agent}"
VERSION="${DESKTOP_AGENT_VERSION:-latest}"
INSTALL_DIR="${DESKTOP_AGENT_INSTALL_DIR:-${HOME}/.local/bin}"
TOKEN="${GITHUB_TOKEN:-${GH_TOKEN:-}}"

usage() {
  cat <<'EOF'
macOS installer for desktop-agent (CLI + MCP).

Private repo one-liner:
  export GITHUB_TOKEN=...
  curl -fsSL \
    -H "Authorization: Bearer ${GITHUB_TOKEN}" \
    -H "Accept: application/vnd.github.raw" \
    "https://api.github.com/repos/SmilingXinyi/desktop-agent/contents/scripts/macos/install.sh?ref=main" | sh

Re-run the same command to update. Default install dir: ~/.local/bin

Flags:
  --version TAG
  --prefix DIR
  --no-open
  --no-modify-path
  --inspect
  -h, --help
EOF
  exit 0
}

while [ $# -gt 0 ]; do
  case "$1" in
    -h|--help) usage ;;
    --no-open) OPEN_SETTINGS=0; shift ;;
    --no-modify-path) MODIFY_PATH=0; shift ;;
    --inspect) RUN_INSPECT=1; shift ;;
    --version)
      VERSION="${2:-}"
      if [ -z "${VERSION}" ]; then
        echo "error: --version requires a tag" >&2
        exit 2
      fi
      shift 2
      ;;
    --version=*)
      VERSION="${1#*=}"
      shift
      ;;
    --prefix)
      INSTALL_DIR="${2:-}"
      if [ -z "${INSTALL_DIR}" ]; then
        echo "error: --prefix requires a directory" >&2
        exit 2
      fi
      shift 2
      ;;
    --prefix=*)
      INSTALL_DIR="${1#*=}"
      shift
      ;;
    --download)
      # Compatibility with older setup-macos.sh invocations. Always installs
      # both agent and mcp; the kind argument is accepted and ignored.
      if [ -z "${2:-}" ]; then
        echo "error: --download requires mcp|agent|all" >&2
        exit 2
      fi
      shift 2
      ;;
    --download=*)
      shift
      ;;
    --ephemeral)
      # Older setup-macos.sh deleted itself after a file-based run. Pipe mode
      # never writes the script to disk, so this flag is a no-op.
      shift
      ;;
    --*)
      echo "unknown flag: $1" >&2
      exit 2
      ;;
    *)
      echo "unexpected argument: $1" >&2
      exit 2
      ;;
  esac
done

if [ "$(uname -s)" != "Darwin" ]; then
  echo "error: this installer is for macOS only (uname=$(uname -s))" >&2
  exit 1
fi

if ! command -v curl >/dev/null 2>&1; then
  echo "error: curl is required" >&2
  exit 1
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

github_api() {
  # Usage: github_api URL [curl args...]
  _url="$1"
  shift
  if [ -n "${TOKEN}" ]; then
    curl -fsSL \
      -H "Authorization: Bearer ${TOKEN}" \
      -H "Accept: application/vnd.github+json" \
      -H "X-GitHub-Api-Version: 2022-11-28" \
      "$@" "${_url}"
  else
    curl -fsSL \
      -H "Accept: application/vnd.github+json" \
      -H "X-GitHub-Api-Version: 2022-11-28" \
      "$@" "${_url}"
  fi
}

json_tag_name() {
  _file="$1"
  if command -v python3 >/dev/null 2>&1; then
    python3 - "${_file}" <<'PY'
import json, sys
with open(sys.argv[1], encoding="utf-8") as f:
    data = json.load(f)
tag = data.get("tag_name") or ""
if not tag:
    sys.exit(1)
print(tag)
PY
    return
  fi
  if command -v perl >/dev/null 2>&1; then
    perl -MJSON::PP -e '
      local $/;
      open my $fh, "<", $ARGV[0] or die $!;
      my $data = decode_json(<$fh>);
      my $tag = $data->{tag_name} || "";
      die "missing tag_name\n" unless $tag;
      print $tag;
    ' "${_file}"
    return
  fi
  echo "error: python3 or perl is required to parse the GitHub release JSON" >&2
  exit 1
}

json_asset_url() {
  _file="$1"
  _name="$2"
  if command -v python3 >/dev/null 2>&1; then
    python3 - "${_file}" "${_name}" <<'PY'
import json, sys
with open(sys.argv[1], encoding="utf-8") as f:
    data = json.load(f)
name = sys.argv[2]
for asset in data.get("assets") or []:
    if asset.get("name") == name:
        print(asset["url"])
        sys.exit(0)
sys.exit(1)
PY
    return
  fi
  if command -v perl >/dev/null 2>&1; then
    perl -MJSON::PP -e '
      local $/;
      open my $fh, "<", $ARGV[0] or die $!;
      my $data = decode_json(<$fh>);
      my $name = $ARGV[1];
      for my $asset (@{$data->{assets} || []}) {
        if (($asset->{name} || "") eq $name) {
          print $asset->{url};
          exit 0;
        }
      }
      exit 1;
    ' "${_file}" "${_name}"
    return
  fi
  echo "error: python3 or perl is required to parse the GitHub release JSON" >&2
  exit 1
}

json_browser_url() {
  _file="$1"
  _name="$2"
  if command -v python3 >/dev/null 2>&1; then
    python3 - "${_file}" "${_name}" <<'PY'
import json, sys
with open(sys.argv[1], encoding="utf-8") as f:
    data = json.load(f)
name = sys.argv[2]
for asset in data.get("assets") or []:
    if asset.get("name") == name:
        print(asset.get("browser_download_url") or "")
        sys.exit(0)
sys.exit(1)
PY
    return
  fi
  perl -MJSON::PP -e '
    local $/;
    open my $fh, "<", $ARGV[0] or die $!;
    my $data = decode_json(<$fh>);
    my $name = $ARGV[1];
    for my $asset (@{$data->{assets} || []}) {
      if (($asset->{name} || "") eq $name) {
        print $asset->{browser_download_url} || "";
        exit 0;
      }
    }
    exit 1;
  ' "${_file}" "${_name}"
}

fetch_release_json() {
  _out="$1"
  if [ "${VERSION}" = "latest" ] || [ -z "${VERSION}" ]; then
    _api="https://api.github.com/repos/${REPO}/releases/latest"
  else
    case "${VERSION}" in
      v*) ;;
      *) VERSION="v${VERSION}" ;;
    esac
    _api="https://api.github.com/repos/${REPO}/releases/tags/${VERSION}"
  fi
  if ! github_api "${_api}" --output "${_out}"; then
    echo "error: failed to read GitHub Release metadata from ${_api}" >&2
    if [ -z "${TOKEN}" ]; then
      echo "       this repository is private; export GITHUB_TOKEN with repo read access" >&2
    else
      echo "       check GITHUB_TOKEN, DESKTOP_AGENT_VERSION, and that the release exists" >&2
    fi
    exit 1
  fi
}

download_asset() {
  _asset="$1"
  _out="$2"
  _api_url="$(json_asset_url "${RELEASE_JSON}" "${_asset}" || true)"
  if [ -z "${_api_url}" ]; then
    echo "error: release ${VERSION} has no asset named ${_asset}" >&2
    exit 1
  fi
  echo "    downloading ${_asset}"
  if [ -n "${TOKEN}" ]; then
    if curl -fsSL \
      -H "Authorization: Bearer ${TOKEN}" \
      -H "Accept: application/octet-stream" \
      -H "X-GitHub-Api-Version: 2022-11-28" \
      --output "${_out}" "${_api_url}"; then
      return 0
    fi
  else
    _browser="$(json_browser_url "${RELEASE_JSON}" "${_asset}" || true)"
    if [ -n "${_browser}" ] && curl -fsSL --output "${_out}" "${_browser}"; then
      return 0
    fi
  fi
  echo "error: failed to download ${_asset} from release ${VERSION}" >&2
  if [ -z "${TOKEN}" ]; then
    echo "       this repository is private; export GITHUB_TOKEN with repo read access" >&2
  fi
  exit 1
}

TMPDIR_INSTALL="$(mktemp -d "${TMPDIR:-/tmp}/desktop-agent-install.XXXXXX")"
cleanup() {
  rm -rf "${TMPDIR_INSTALL}"
}
trap cleanup EXIT INT HUP TERM

RELEASE_JSON="${TMPDIR_INSTALL}/release.json"
fetch_release_json "${RELEASE_JSON}"
VERSION="$(json_tag_name "${RELEASE_JSON}")"

echo "==> desktop-agent macOS install"
echo "    repo: ${REPO}"
echo "    version: ${VERSION}"
echo "    arch: ${ARCH}"
echo "    prefix: ${INSTALL_DIR}"

if [ -x "${INSTALL_DIR}/desktop-agent" ]; then
  _current="$("${INSTALL_DIR}/desktop-agent" version 2>/dev/null || true)"
  if [ -n "${_current}" ]; then
    echo "    current: ${_current}"
  fi
elif [ -x "${INSTALL_DIR}/agent" ]; then
  _current="$("${INSTALL_DIR}/agent" version 2>/dev/null || true)"
  if [ -n "${_current}" ]; then
    echo "    current: ${_current}"
  fi
fi

pick_asset() {
  _preferred="$1"
  _fallback="$2"
  if json_asset_url "${RELEASE_JSON}" "${_preferred}" >/dev/null 2>&1; then
    printf '%s\n' "${_preferred}"
    return 0
  fi
  if json_asset_url "${RELEASE_JSON}" "${_fallback}" >/dev/null 2>&1; then
    printf '%s\n' "${_fallback}"
    return 0
  fi
  echo "error: release ${VERSION} has neither ${_preferred} nor ${_fallback}" >&2
  exit 1
}

CHECKSUM_ASSET="checksums-darwin-${ARCH}.txt"
CLI_ASSET="$(pick_asset "desktop-agent-darwin-${ARCH}" "agent-darwin-${ARCH}")"
MCP_ASSET="$(pick_asset "desktop-agent-mcp-darwin-${ARCH}" "mcp-darwin-${ARCH}")"
download_asset "${CHECKSUM_ASSET}" "${TMPDIR_INSTALL}/${CHECKSUM_ASSET}"
download_asset "${CLI_ASSET}" "${TMPDIR_INSTALL}/desktop-agent"
download_asset "${MCP_ASSET}" "${TMPDIR_INSTALL}/desktop-agent-mcp"

checksum_of() {
  _file="$1"
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "${_file}" | awk '{print $1}'
  elif command -v sha256sum >/dev/null 2>&1; then
    sha256sum "${_file}" | awk '{print $1}'
  else
    echo "error: shasum or sha256sum is required to verify downloads" >&2
    exit 1
  fi
}

expected_checksum() {
  _name="$1"
  awk -v n="${_name}" '$2 == n || $2 == "*" n { print $1; exit }' "${TMPDIR_INSTALL}/${CHECKSUM_ASSET}"
}

verify_asset() {
  _file="$1"
  _name="$2"
  _expected="$(expected_checksum "${_name}")"
  if [ -z "${_expected}" ]; then
    echo "error: ${CHECKSUM_ASSET} has no entry for ${_name}" >&2
    exit 1
  fi
  _actual="$(checksum_of "${_file}")"
  if [ "${_actual}" != "${_expected}" ]; then
    echo "error: checksum mismatch for ${_name}" >&2
    echo "       expected ${_expected}" >&2
    echo "       actual   ${_actual}" >&2
    exit 1
  fi
  echo "    checksum ok: ${_name}"
}

echo "==> verify checksums"
verify_asset "${TMPDIR_INSTALL}/desktop-agent" "${CLI_ASSET}"
verify_asset "${TMPDIR_INSTALL}/desktop-agent-mcp" "${MCP_ASSET}"

mkdir -p "${INSTALL_DIR}"
# Replace via a temp name in the destination dir so a running binary is not
# overwritten in place on filesystems that lock executing files.
install_bin() {
  _src="$1"
  _dest="$2"
  _tmp="${_dest}.tmp.$$"
  cp "${_src}" "${_tmp}"
  chmod +x "${_tmp}"
  mv -f "${_tmp}" "${_dest}"
}

echo "==> install binaries"
install_bin "${TMPDIR_INSTALL}/desktop-agent" "${INSTALL_DIR}/desktop-agent"
install_bin "${TMPDIR_INSTALL}/desktop-agent-mcp" "${INSTALL_DIR}/desktop-agent-mcp"
echo "    ${INSTALL_DIR}/desktop-agent"
echo "    ${INSTALL_DIR}/desktop-agent-mcp"

# Drop older generic command names from a previous install of this product.
# Identify the CLI via `version`. Do not execute a leftover `mcp` binary:
# that process speaks MCP on stdio and would hang the installer.
_legacy_cli=0
if [ -x "${INSTALL_DIR}/agent" ]; then
  _ver="$("${INSTALL_DIR}/agent" version 2>/dev/null || true)"
  case "${_ver}" in
    desktop-agent*)
      rm -f "${INSTALL_DIR}/agent"
      echo "    removed legacy agent"
      _legacy_cli=1
      ;;
  esac
fi
if [ "${_legacy_cli}" -eq 1 ] && [ -e "${INSTALL_DIR}/mcp" ]; then
  rm -f "${INSTALL_DIR}/mcp"
  echo "    removed legacy mcp"
fi

echo "==> remove quarantine attributes (Gatekeeper download flag)"
for _bin in "${INSTALL_DIR}/desktop-agent" "${INSTALL_DIR}/desktop-agent-mcp"; do
  if xattr -p com.apple.quarantine "${_bin}" >/dev/null 2>&1; then
    xattr -d com.apple.quarantine "${_bin}" 2>/dev/null || xattr -dr com.apple.quarantine "${_bin}" || true
    echo "    cleared quarantine: $(basename "${_bin}")"
  else
    echo "    no quarantine: $(basename "${_bin}")"
  fi
done

if command -v codesign >/dev/null 2>&1; then
  echo "==> ad-hoc codesign (optional; helps some blocked-app prompts)"
  for _bin in "${INSTALL_DIR}/desktop-agent" "${INSTALL_DIR}/desktop-agent-mcp"; do
    if codesign --force --sign - "${_bin}" >/dev/null 2>&1; then
      echo "    signed: $(basename "${_bin}")"
    else
      echo "    codesign skipped/failed: $(basename "${_bin}")"
    fi
  done
else
  echo "==> codesign not found; skip ad-hoc signing"
fi

path_contains() {
  case ":${PATH}:" in
    *:"$1":*) return 0 ;;
    *) return 1 ;;
  esac
}

shell_rc_file() {
  _shell="$(basename "${SHELL:-/bin/zsh}")"
  case "${_shell}" in
    zsh) printf '%s\n' "${HOME}/.zshrc" ;;
    bash)
      if [ -f "${HOME}/.bash_profile" ]; then
        printf '%s\n' "${HOME}/.bash_profile"
      else
        printf '%s\n' "${HOME}/.bashrc"
      fi
      ;;
    *) printf '%s\n' "${HOME}/.profile" ;;
  esac
}

PATH_READY=0
if path_contains "${INSTALL_DIR}"; then
  PATH_READY=1
  echo "==> ${INSTALL_DIR} is already on PATH"
elif [ "${MODIFY_PATH}" -eq 1 ]; then
  _rc="$(shell_rc_file)"
  _line="export PATH=\"${INSTALL_DIR}:\$PATH\""
  _marker="# desktop-agent PATH"
  echo "==> add ${INSTALL_DIR} to PATH"
  if [ -f "${_rc}" ] && grep -F "${INSTALL_DIR}" "${_rc}" >/dev/null 2>&1; then
    echo "    ${_rc} already mentions ${INSTALL_DIR}"
  else
    {
      printf '\n%s\n' "${_marker}"
      printf '%s\n' "${_line}"
    } >> "${_rc}"
    echo "    appended PATH export to ${_rc}"
  fi
  echo "    this shell: export PATH=\"${INSTALL_DIR}:\$PATH\""
else
  echo "==> ${INSTALL_DIR} is not on PATH"
  echo "    export PATH=\"${INSTALL_DIR}:\$PATH\""
fi

open_privacy_pane() {
  _label="$1"
  shift
  for _url in "$@"; do
    if open "${_url}" >/dev/null 2>&1; then
      echo "    opened ${_label}"
      return 0
    fi
  done
  echo "    could not open ${_label} automatically; open System Settings manually" >&2
  return 1
}

if [ "${OPEN_SETTINGS}" -eq 1 ]; then
  echo "==> open Privacy & Security panes (you must enable the toggles yourself)"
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
  echo "In System Settings, enable BOTH for desktop-agent and desktop-agent-mcp:"
  echo "    [ ] desktop-agent      (${INSTALL_DIR}/desktop-agent)"
  echo "    [ ] desktop-agent-mcp  (${INSTALL_DIR}/desktop-agent-mcp)"
  echo "    Privacy & Security → Accessibility"
  echo "    Privacy & Security → Screen Recording"
  echo
  echo "If a binary is missing from the list: click +, select it, then toggle ON."
  echo "After granting Screen Recording, quit and relaunch the process (required by macOS)."
fi

if [ -x "${INSTALL_DIR}/desktop-agent" ]; then
  echo "==> $("${INSTALL_DIR}/desktop-agent" version 2>/dev/null || echo "desktop-agent ${VERSION}")"
  echo "==> permission check"
  "${INSTALL_DIR}/desktop-agent" setup --no-open || true
fi

if [ "${RUN_INSPECT}" -eq 1 ]; then
  echo "==> running: ${INSTALL_DIR}/desktop-agent inspect"
  "${INSTALL_DIR}/desktop-agent" inspect || true
fi

echo "==> done"
if [ "${PATH_READY}" -eq 1 ]; then
  echo "Start the CLI:"
  echo "  desktop-agent inspect"
  echo "  desktop-agent serve"
  echo "  desktop-agent-mcp"
else
  echo "Open a new terminal (or export PATH), then start the CLI:"
  echo "  desktop-agent inspect"
  echo "  desktop-agent serve"
  echo "  desktop-agent-mcp"
fi
echo "Update later with the same curl | sh command."
echo "Remote MCP: desktop-agent-mcp --remote http://HOST:8080 --token TOKEN"
