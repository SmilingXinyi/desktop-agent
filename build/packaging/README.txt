desktop-agent — quick start
===========================

What is in this package
-----------------------
  Official releases ship for Windows and macOS only.
  Linux desktop control remains best-effort in-tree (not released).

  GitHub Releases publish standalone binaries (no archives):

       desktop-agent-mcp-darwin-arm64
       desktop-agent-mcp-darwin-amd64
       desktop-agent-mcp-windows-amd64.exe
       desktop-agent-darwin-arm64
       desktop-agent-darwin-amd64
       desktop-agent-windows-amd64.exe
       install.sh / setup-macos.sh     (macOS install / update / authorize)
       checksums-<os>-<arch>.txt

  Prefer the macOS installer:

       # Private repo: export GITHUB_TOKEN first.
       curl -fsSL \
         -H "Authorization: Bearer ${GITHUB_TOKEN}" \
         -H "Accept: application/vnd.github.raw" \
         "https://api.github.com/repos/SmilingXinyi/desktop-agent/contents/scripts/macos/install.sh?ref=main" | sh

       desktop-agent inspect
       desktop-agent serve
       desktop-agent-mcp

IMPORTANT — how to open the FULL pipeline
-----------------------------------------
WRONG:
  - Running a "*-nocgo" / stub build and expecting window control,
    screenshots, mouse, or keyboard to work.
  - Thinking the GitHub Actions manual toggle is required to enable
    integration on every push/PR (push/PR already run Windows/macOS
    integration; Ubuntu is unit/stub-only).

RIGHT:
  1) Use the native release binary for your OS/arch (file name has NO "-nocgo").
  2) On macOS, run the install script (or desktop-agent setup). It clears quarantine,
     optionally ad-hoc signs binaries, and opens Accessibility + Screen Recording.
     You still must flip the toggles ON yourself (macOS TCC requirement).
  3) Verify with:

       desktop-agent inspect
       desktop-agent inspect --out ./inspect-out

     `inspect` walks driver readiness, permissions, displays, windows,
     desktop capture, and mouse position.

First commands
--------------
  desktop-agent help
  desktop-agent inspect
  desktop-agent windows list --json
  desktop-agent windows list --contains chrome
  desktop-agent screen capture --display 0 -o desktop.png
  desktop-agent mouse move --x 100 --y 200
  desktop-agent serve

  # HTTP
  curl -s http://127.0.0.1:8080/api/v1/windows | jq .

  # MCP — Cursor / Claude Desktop
  #
  # Backend is exclusive (chosen at process start):
  #   desktop-agent-mcp
  #       local — screenshots/input target THIS machine
  #   desktop-agent-mcp --remote http://HOST:8080 --token <token>
  #       remote — ALL tools talk only to that desktop-agent serve; no local fallback
  #
  # Cursor args must be separate strings, e.g.:
  #   "args": ["--remote", "http://HOST:8080", "--token", "TOKEN"]
  # Check stderr for: mode=local  OR  mode=remote:http://...
  desktop-agent-mcp
  desktop-agent-mcp --remote http://192.168.1.10:8080 --token <token>


Windows users: run `desktop-agent-windows-amd64.exe` / `desktop-agent-mcp-windows-amd64.exe`.

Server ports (defaults)
-----------------------
  HTTP / WebSocket :8080
  gRPC             :9090
