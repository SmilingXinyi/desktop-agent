# Contributing

## Setup

Desktop control needs CGO. Windows needs MinGW; macOS needs Xcode Command Line Tools; the Linux spare path needs X11 development libraries.

```bash
# Stub driver, used by CI
CGO_ENABLED=0 go build ./...

# Native desktop control
CGO_ENABLED=1 go build -o bin/dta ./cmd/agent
CGO_ENABLED=1 go build -o bin/dta-mcp ./cmd/mcp
```

Go 1.25 is required.

## Tests

```bash
CGO_ENABLED=0 go test ./... -count=1

# Real driver integration (CGO + a desktop session)
CGO_ENABLED=1 go test ./pkg/driver -count=1 -v -run Integration
```

## API changes

If you add, change, or remove an HTTP route, request field, gRPC method, MCP tool, CLI command, or WebSocket message, update the matching contract in the same change:

- HTTP: `api/v1/openapi.yaml` and the HTTP table in `AGENTS.md`
- gRPC: `api/v1/agent.proto`, then `bash build/gen-proto.sh`
- MCP: `pkg/server/mcp/tools_*.go`
- CLI: `pkg/cli/*`
- Remote client: `pkg/driver/remote` when HTTP paths change

JSON field names must match handler `json` tags.

## Commits

Use Conventional Commits, for example `feat: add window lock API` or `fix: correct dpi scale on windows`.

## Docs

- User docs: `README.md` (English) and `README.zh-CN.md` (Chinese)
- Agent / developer notes: `AGENTS.md`
- Security: `SECURITY.md`
