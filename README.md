# Desktop Agent

Cross-platform desktop automation agent for **Windows** and **macOS**. Linux support is in-tree as a best-effort spare and is not published in Releases.

The agent can list and focus windows, capture the screen, move and click the mouse, type on the keyboard, open apps, and run host commands. The same Driver is exposed over HTTP, WebSocket, gRPC, and MCP (stdio or HTTP).

Commands:

- CLI / server: `dta`
- MCP: `dta-mcp`

[中文文档](./README.zh-CN.md)

---

## Install

Official Releases ship standalone binaries for Windows and macOS only. After install, run `dta inspect`.

### macOS (recommended)

```bash
curl -fsSL https://github.com/SmilingXinyi/desktop-agent/releases/latest/download/install.sh | sh
```

Re-run the same command to update. Pin a version:

```bash
curl -fsSL https://github.com/SmilingXinyi/desktop-agent/releases/latest/download/install.sh | sh -s -- --version v0.5.0
```

`GITHUB_TOKEN` / `GH_TOKEN` is optional. Set it if GitHub API rate limits block the download.

macOS still requires you to turn on **Accessibility** and **Screen Recording** in Privacy & Security. The installer can open those panes; it cannot flip the switches.

The script installs `dta` and `dta-mcp` into `~/.local/bin` by default (`--prefix` or `DESKTOP_AGENT_INSTALL_DIR` to change). Optional flags: `--no-open`, `--no-modify-path`, `--inspect`.

### Windows

Download from [Releases](https://github.com/SmilingXinyi/desktop-agent/releases):

- `dta-windows-amd64.exe`
- `dta-mcp-windows-amd64.exe`

```powershell
.\dta-windows-amd64.exe serve
.\dta-mcp-windows-amd64.exe
```

### After install

```bash
dta inspect
dta serve
# HTTP/WS default :8080 , gRPC default :9090

dta-mcp
# HTTP MCP, can run in the background, listens on 0.0.0.0:8765
dta-mcp --daemon
dta-mcp --http --port 9000 --token <token>
```

---

## Cursor MCP

Local stdio (Cursor starts this process):

```json
{
  "mcpServers": {
    "dta": {
      "command": "/Users/YOU/.local/bin/dta-mcp"
    }
  }
}
```

Remote HTTP (on the target machine, run `dta-mcp --daemon --token <token>` first):

```json
{
  "mcpServers": {
    "dta": {
      "url": "http://HOST:8765/mcp",
      "headers": {
        "Authorization": "Bearer your-token"
      }
    }
  }
}
```

`--remote` on `dta-mcp` forwards every tool to a remote `dta serve`. There is no local fallback.

---

## Common commands

```bash
dta inspect
dta windows list --json
dta screen capture --display 0 -o desktop.png
dta keyboard shortcut ctrl+shift+s
dta app open --name TextEdit
dta app open --uri https://example.com
dta exec --shell "echo hello"

# Windows UI Automation (windows/amd64, including CGO_ENABLED=0 builds):
# dta uia windows --process notepad --visible true
# dta uia invoke --process notepad --title Notepad --visible true --name Save --control Button
# dta uia at --x 100 --y 200
# uia at / uia_element_at can hit a transparent overlay. Prefer --path or --runtime-id for unnamed buttons.
```

HTTP examples (set a token in production):

```bash
curl http://127.0.0.1:8080/api/health
curl -X POST http://127.0.0.1:8080/api/v1/apps/open \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer your-token' \
  -d '{"name":"TextEdit"}'
```

`GET /api/health` does not require a token. Other HTTP routes require `Authorization: Bearer <token>` when `security.token` is set.

---

## Security

`dta serve` defaults to `:8080` (HTTP/WS) and `:9090` (gRPC) on all interfaces, with an empty token. `dta-mcp --http` / `--daemon` defaults to `0.0.0.0:8765`. Anyone who can reach those ports can control the desktop. `POST /api/v1/system/exec` and MCP `exec_command` can run arbitrary host commands, including shutdown.

For anything beyond local development:

- Set a token (`dta serve --token ...` or `config` `security.token`; `dta-mcp --token ...`)
- Bind to loopback or restrict the network
- Do not expose gRPC: it currently has no token check

Details: [SECURITY.md](./SECURITY.md).

---

## Build from source

Desktop control needs **CGO**. Windows needs MinGW; macOS needs Xcode CLT; the Linux spare path needs X11 development libraries. `CGO_ENABLED=0` builds a stub driver for CI and remote-only MCP.

Requires Go 1.25.

```bash
CGO_ENABLED=1 go build -o bin/dta ./cmd/agent
CGO_ENABLED=1 go build -o bin/dta-mcp ./cmd/mcp
```

Contributor notes, HTTP table, and MCP modes: [AGENTS.md](./AGENTS.md).  
Windows UI Automation: [pkg/uia/README.md](./pkg/uia/README.md).  
OpenAPI: [api/v1/openapi.yaml](./api/v1/openapi.yaml).

---

## Release assets

Releases publish standalone files, not zip / tar.gz archives.

| Asset | Purpose |
|------|------|
| `dta-mcp-darwin-arm64` / `dta-mcp-darwin-amd64` | macOS MCP |
| `dta-darwin-arm64` / `dta-darwin-amd64` | macOS CLI / server |
| `dta-mcp-windows-amd64.exe` / `dta-windows-amd64.exe` | Windows |
| `install.sh` / `setup-macos.sh` | macOS install / update / permission helper (same script) |
| `checksums-<os>-<arch>.txt` | SHA-256 for that platform |

---

## License

Apache License 2.0. See [LICENSE](./LICENSE).
