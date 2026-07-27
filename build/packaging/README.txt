desktop-agent — quick start
===========================

What is in this package
-----------------------
  Official release packages ship for Windows and macOS only.
  Linux desktop control remains best-effort in-tree (not released).

  GitHub Releases publish TWO forms of assets:

  A) Full archive (this zip/tar.gz) — agent + mcp + README + config
  B) Standalone binaries (no archive) — download a single file, e.g.:
       mcp-darwin-arm64
       mcp-darwin-amd64
       mcp-windows-amd64.exe
       agent-darwin-arm64
       ...

  Prefer (B) for Cursor MCP: one binary, chmod +x, point command at it.
  Prefer (A) when you want agent serve + docs together.

  On macOS after download, run setup (clears quarantine + opens Privacy panes):

       ./setup-macos.sh
       # or: ./agent setup

  Inside this archive:

  agent[.exe]              CLI + HTTP/WS/gRPC server (local desktop Driver)
  mcp[.exe]                MCP stdio entry (local Driver, or --remote to agent)
  setup-macos.sh           macOS helper (quarantine / Privacy Settings)
  config.example.yaml      Example server config
  LICENSE                  Apache-2.0
  README.txt               This file
  AGENTS.md                Contributor / architecture notes (Chinese)

IMPORTANT — how to open the FULL pipeline
-----------------------------------------
WRONG:
  - Running a "*-nocgo" / stub build and expecting window control,
    screenshots, mouse, or keyboard to work.
  - Thinking the GitHub Actions manual toggle is required to enable
    integration on every push/PR (push/PR already run Windows/macOS
    integration; Ubuntu is unit/stub-only).

RIGHT:
  1) Use this native package for your OS/arch (file name has NO "-nocgo").
  2) On macOS, run ./setup-macos.sh (or ./agent setup). It clears quarantine,
     optionally ad-hoc signs binaries, and opens Accessibility + Screen Recording.
     You still must flip the toggles ON yourself (macOS TCC requirement).
  3) Verify with:

       ./agent inspect
       ./agent inspect --out ./inspect-out

     `inspect` walks driver readiness, permissions, displays, windows,
     desktop capture, and mouse position.

First commands
--------------
  ./agent help
  ./agent inspect
  ./agent windows list --json
  ./agent windows list --contains chrome
  ./agent screen capture --display 0 -o desktop.png
  ./agent mouse move --x 100 --y 200
  ./agent serve --config config.example.yaml

  # HTTP
  curl -s http://127.0.0.1:8080/api/v1/windows | jq .

  # MCP — Cursor / Claude Desktop
  #
  # Easiest: download the standalone mcp-* asset from GitHub Releases
  # (no unzip). Example Apple Silicon:
  #
  #   curl -L -o mcp 'https://github.com/SmilingXinyi/desktop-agent/releases/download/vX.Y.Z/mcp-darwin-arm64'
  #   chmod +x mcp
  #   xattr -dr com.apple.quarantine mcp   # if macOS blocks it
  #
  # Backend is exclusive (chosen at process start):
  #   ./mcp
  #       local — screenshots/input target THIS machine
  #   ./mcp --remote http://HOST:8080 --token <token>
  #       remote — ALL tools talk only to that agent serve; no local fallback
  #
  # Cursor args must be separate strings, e.g.:
  #   "args": ["--remote", "http://HOST:8080", "--token", "TOKEN"]
  # Check stderr for: mode=local  OR  mode=remote:http://...
  ./mcp
  ./mcp --remote http://192.168.1.10:8080 --token <token>


Windows users: run `agent.exe` / `mcp.exe` from PowerShell or cmd in this folder.

Server ports (defaults)
-----------------------
  HTTP / WebSocket :8080
  gRPC             :9090
