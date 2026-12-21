# Desktop Agent

跨平台桌面自动化 Agent，面向 **Windows** 与 **macOS**。Linux 为仓库内备用实现，不进入 Release。

可列出/聚焦窗口、截屏、移动和点击鼠标、键盘输入、打开应用、执行主机命令。同一套 Driver 通过 HTTP、WebSocket、gRPC 以及 MCP（stdio 或 HTTP）对外提供。

命令名：

- CLI / Server：`dta`
- MCP：`dta-mcp`

[English](./README.md)

---

## 安装

官方 Release 只发布 Windows 与 macOS 单文件。装好后先执行 `dta inspect`。

### macOS（推荐）

```bash
curl -fsSL https://github.com/SmilingXinyi/desktop-agent/releases/latest/download/install.sh | sh
```

更新时再执行同一条命令。指定版本：

```bash
curl -fsSL https://github.com/SmilingXinyi/desktop-agent/releases/latest/download/install.sh | sh -s -- --version v0.6.0
```

`GITHUB_TOKEN` / `GH_TOKEN` 为可选。若 GitHub API 限额导致下载失败，再设置即可。

系统仍要求你在「隐私与安全性」里手动打开 **辅助功能** 与 **屏幕录制**。安装脚本可以打开对应设置页，但无法代点开关。

默认把 `dta` 与 `dta-mcp` 装到 `~/.local/bin`（可用 `--prefix` 或 `DESKTOP_AGENT_INSTALL_DIR` 修改）。可选参数：`--no-open`、`--no-modify-path`、`--inspect`。

### Windows

从 [Release](https://github.com/SmilingXinyi/desktop-agent/releases) 下载：

- `dta-windows-amd64.exe`
- `dta-mcp-windows-amd64.exe`

```powershell
.\dta-windows-amd64.exe serve
.\dta-mcp-windows-amd64.exe
```

### 安装完成后

```bash
dta inspect
dta serve
# HTTP/WS 默认 :8080 ，gRPC 默认 :9090

dta-mcp
# HTTP MCP，可后台挂起，监听 0.0.0.0:8765
dta-mcp --daemon
dta-mcp --http --port 9000 --token <token>
```

---

## Cursor MCP

本机 stdio（由 Cursor 拉起进程）：

```json
{
  "mcpServers": {
    "dta": {
      "command": "/Users/YOU/.local/bin/dta-mcp"
    }
  }
}
```

远端 HTTP（先在目标机器执行 `dta-mcp --daemon --token <token>`）：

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

`dta-mcp --remote` 会把全部 Tool 转到远端 `dta serve`，不会回落到本机桌面。

---

## 常用命令

```bash
dta inspect
dta windows list --json
dta screen capture --display 0 -o desktop.png
dta keyboard shortcut ctrl+shift+s
dta app open --name TextEdit
dta app open --uri https://example.com
dta exec --shell "echo hello"

# Windows UI Automation（windows/amd64，含 CGO_ENABLED=0 构建）：
# dta uia windows --process notepad --visible true
# dta uia invoke --process notepad --title Notepad --visible true --name Save --control Button
# dta uia at --x 100 --y 200
# uia at / uia_element_at 可能点到透明覆盖层。无名按钮优先用 --path 或 --runtime-id。
```

HTTP 示例（正式使用请设置 token）：

```bash
curl http://127.0.0.1:8080/api/health
curl -X POST http://127.0.0.1:8080/api/v1/apps/open \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer your-token' \
  -d '{"name":"TextEdit"}'
```

`GET /api/health` 不需要 token。配置了 `security.token` 时，其余 HTTP 路由需要 `Authorization: Bearer <token>`。

---

## 安全

`dta serve` 默认在全部网卡上监听 `:8080`（HTTP/WS）和 `:9090`（gRPC），且 token 为空。`dta-mcp --http` / `--daemon` 默认监听 `0.0.0.0:8765`。能访问这些端口的人可以控制桌面。`POST /api/v1/system/exec` 与 MCP `exec_command` 可执行任意主机命令，包括关机。

超出本机开发时：

- 设置 token（`dta serve --token ...` 或配置里的 `security.token`；`dta-mcp --token ...`）
- 绑定到本机回环地址，或限制网络访问
- 不要把 gRPC 暴露出去：当前没有 token 校验

详见 [SECURITY.md](./SECURITY.md)。

---

## 从源码构建

桌面控制需要 **CGO**。Windows 需要 MinGW；macOS 需要 Xcode CLT；Linux 备用路径需要 X11 开发库。`CGO_ENABLED=0` 会得到 stub Driver，可用于 CI 或仅 remote 的 MCP。

需要 Go 1.25。

```bash
CGO_ENABLED=1 go build -o bin/dta ./cmd/agent
CGO_ENABLED=1 go build -o bin/dta-mcp ./cmd/mcp
```

贡献说明、HTTP 一览与 MCP 模式见 [AGENTS.md](./AGENTS.md)。  
Windows UI Automation 见 [pkg/uia/README.md](./pkg/uia/README.md)。  
OpenAPI 见 [api/v1/openapi.yaml](./api/v1/openapi.yaml)。

---

## 发布物

Release 只发布单文件，不附带 zip / tar.gz。

| 资产 | 用途 |
|------|------|
| `dta-mcp-darwin-arm64` / `dta-mcp-darwin-amd64` | macOS MCP |
| `dta-darwin-arm64` / `dta-darwin-amd64` | macOS CLI / Server |
| `dta-mcp-windows-amd64.exe` / `dta-windows-amd64.exe` | Windows |
| `install.sh` / `setup-macos.sh` | macOS 安装 / 更新 / 授权引导（同一脚本） |
| `checksums-<os>-<arch>.txt` | 该平台产物的 SHA-256 |

---

## 许可证

Apache License 2.0，见 [LICENSE](./LICENSE)。
