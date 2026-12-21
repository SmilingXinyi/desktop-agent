#!/bin/sh
# Compatibility wrapper. The macOS installer lives in install.sh.
# Existing docs and release assets still use the setup-macos.sh name.
set -eu

if [ -f "$0" ]; then
  _dir="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
else
  echo "error: setup.sh must be run as a file; use install.sh for curl | sh" >&2
  exit 1
fi

exec /bin/sh "${_dir}/install.sh" "$@"
