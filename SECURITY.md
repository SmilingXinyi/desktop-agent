# Security Policy

Desktop Agent controls a real desktop: windows, screenshots, mouse, keyboard, app launch, and host command execution.

## Threat model

Anyone who can call the agent can:

- See the screen and window list
- Move the mouse and type
- Open applications
- Run arbitrary host commands through `POST /api/v1/system/exec`, WebSocket `exec` / `system_exec`, gRPC `Exec`, or MCP `exec_command` (including shutdown)

Treat a reachable agent as equivalent to an interactive login on that machine.

## Defaults

| Surface | Default bind | Auth |
|---------|--------------|------|
| `dta serve` HTTP / WebSocket | `:8080` (all interfaces) | Optional Bearer token; empty disables auth. `GET /api/health` never requires a token. |
| `dta serve` gRPC | `:9090` (all interfaces) | **None.** gRPC currently ignores `security.token`. |
| `dta-mcp --http` / `--daemon` | `0.0.0.0:8765` | Optional `--token`. The process logs a warning when HTTP MCP starts without a token. |

WebSocket upgrade currently accepts any `Origin`. A browser page can attempt a cross-origin connection if the agent is reachable and the token is empty or not required by the browser context.

`dta serve` logs a warning when the token is empty and HTTP or gRPC is not bound to loopback. Defaults are unchanged so existing local workflows keep working.

## Recommended deployment

- Set a token: `dta serve --token <token>` or `security.token` in config; `dta-mcp --http --token <token>`
- Bind to loopback unless you intentionally expose the agent: `--http 127.0.0.1:8080 --grpc 127.0.0.1:9090`
- Do not publish gRPC to an untrusted network
- Restrict host firewall / LAN access
- Prefer MCP stdio on the same machine when you do not need HTTP

## Reporting a vulnerability

Open a GitHub security advisory on [SmilingXinyi/desktop-agent](https://github.com/SmilingXinyi/desktop-agent/security/advisories/new), or a private report to the repository owner.

Please include the affected version, platform, and a minimal reproduction. Do not file public issues for unfixed remote-control or command-execution exposures.
