dta — quick start
===========================

What is in this package
-----------------------
  Official releases ship for Windows and macOS only.
  Linux desktop control remains best-effort in-tree (not released).

  GitHub Releases publish standalone binaries (no archives):

       dta-mcp-darwin-arm64
       dta-mcp-darwin-amd64
       dta-mcp-windows-amd64.exe
       dta-darwin-arm64
       dta-darwin-amd64
       dta-windows-amd64.exe
       install.sh / setup-macos.sh     (macOS install / update / authorize)
       checksums-<os>-<arch>.txt

  Prefer the macOS installer:

       curl -fsSL https://github.com/SmilingXinyi/desktop-agent/releases/latest/download/install.sh | sh

       dta inspect
       dta serve
       dta-mcp

  GITHUB_TOKEN / GH_TOKEN is optional (GitHub API rate limits).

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
  2) On macOS, run the install script (or dta setup). It clears quarantine,
     optionally ad-hoc signs binaries, and opens Accessibility + Screen Recording.
     You still must flip the toggles ON yourself (macOS TCC requirement).
  3) Verify with:

       dta inspect
       dta inspect --out ./inspect-out

     `inspect` walks driver readiness, permissions, displays, windows,
     desktop capture, and mouse position.

First commands
--------------
  dta help
  dta inspect
  dta windows list --json
  dta windows list --contains chrome
  dta screen capture --display 0 -o desktop.png
  dta mouse move --x 100 --y 200
  dta serve

  # HTTP
  curl -s http://127.0.0.1:8080/api/v1/windows | jq .

  # MCP — one command, two Cursor configs
  #
  #   dta-mcp
  #       stdio local — Cursor "command" starts this process
  #   dta-mcp --daemon
  #       HTTP on 0.0.0.0:8765, background. Cursor uses "url": "http://HOST:8765/mcp"
  #   dta-mcp --http --port 9000 --token <token>
  #       HTTP with a custom port
  #   dta-mcp --remote http://HOST:8080 --token <token>
  #       stdio proxy to a remote dta serve
  dta-mcp
  dta-mcp --daemon
  dta-mcp --http --port 9000


Windows users: run `dta-windows-amd64.exe` / `dta-mcp-windows-amd64.exe`.

Server ports (defaults)
-----------------------
  HTTP / WebSocket :8080
  gRPC             :9090

Security
--------
  Default listeners bind all interfaces and the token is empty.
  Set a token and restrict network access before exposing the agent.
  See SECURITY.md in the repository.
