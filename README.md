# Desktop Agent

跨平台桌面自动化 Agent（**Windows / macOS**）：窗口、截屏、键鼠、打开应用。  
对外提供 HTTP / WebSocket / gRPC，以及 MCP（stdio 或 HTTP）。

命令名：

- CLI / Server：`dta`
- MCP：`dta-mcp`

---

## macOS 一键安装 / 更新（推荐）

仓库目前是私有的，下载需要带有 repo 读权限的 `GITHUB_TOKEN`。  
下面这条命令会安装或更新到最新 Release，完成隔离属性清理、ad-hoc 签名和授权引导，并把 `dta` / `dta-mcp` 放到 `~/.local/bin`。装好后可直接用 CLI 启动。

> 系统仍要求你在弹出的「隐私与安全性」里，手动打开 **辅助功能** 与 **屏幕录制** 开关（macOS TCC 限制，任何 App 都无法代点）。

```bash
export GITHUB_TOKEN=ghp_xxx
curl -fsSL \
  -H "Authorization: Bearer ${GITHUB_TOKEN}" \
  -H "Accept: application/vnd.github.raw" \
  "https://api.github.com/repos/SmilingXinyi/desktop-agent/contents/scripts/macos/install.sh?ref=main" | sh
```

更新时再执行同一条命令即可。指定版本：

```bash
curl -fsSL \
  -H "Authorization: Bearer ${GITHUB_TOKEN}" \
  -H "Accept: application/vnd.github.raw" \
  "https://api.github.com/repos/SmilingXinyi/desktop-agent/contents/scripts/macos/install.sh?ref=main" \
  | sh -s -- --version v0.4.1
```

安装完成后：

```bash
dta inspect
dta serve
# 默认 HTTP/WS :8080 ，gRPC :9090

dta-mcp
# HTTP MCP，默认可后台挂起，监听 0.0.0.0:8765
dta-mcp --daemon
dta-mcp --http --port 9000
```

同一个 `dta-mcp` 命令对应两种 Cursor 配置。

本机 stdio：

```json
{
  "mcpServers": {
    "dta": {
      "command": "/Users/YOU/.local/bin/dta-mcp"
    }
  }
}
```

远端 HTTP（先在目标机器执行 `dta-mcp --daemon`）：

```json
{
  "mcpServers": {
    "dta": {
      "url": "http://HOST:8765/mcp"
    }
  }
}
```

### 脚本会自动做什么

| 步骤 | 说明 |
|------|------|
| 解析版本 | 默认取最新 GitHub Release，可用 `--version` / `DESKTOP_AGENT_VERSION` 固定 |
| 下载 | 按 CPU 架构拉取 `dta-darwin-*` 与 `dta-mcp-darwin-*`（旧 Release 则回落到 `agent-darwin-*` / `mcp-darwin-*`），并校验 SHA-256 |
| 安装 / 更新 | 写入 `~/.local/bin/dta` 与 `~/.local/bin/dta-mcp`（可用 `--prefix` 或 `DESKTOP_AGENT_INSTALL_DIR` 修改） |
| PATH | 若安装目录不在 PATH 中，追加到当前 shell 的 rc 文件 |
| 可执行 | `chmod +x` |
| 去隔离 | 清除 `com.apple.quarantine`（避免「已损坏 / 无法打开」） |
| 签名 | ad-hoc `codesign`（减轻部分拦截） |
| 授权引导 | 自动打开「辅助功能」「屏幕录制」设置页，并执行 `dta setup --no-open` 做权限探测 |

管道方式（`curl | sh`）下，安装脚本本身**不会保存成文件**。

可选参数：`--prefix DIR`、`--no-open`、`--no-modify-path`、`--inspect`。

---

## Windows 快速开始

从 [Release](https://github.com/SmilingXinyi/desktop-agent/releases) 下载单文件：

- `dta-windows-amd64.exe`
- `dta-mcp-windows-amd64.exe`

```powershell
.\dta-windows-amd64.exe serve
.\dta-mcp-windows-amd64.exe
```

---

## 常用能力（装好后）

```bash
dta inspect                          # 全链路自检
dta windows list --json
dta screen capture --display 0 -o desktop.png
dta keyboard shortcut ctrl+shift+s
dta app open --name TextEdit         # macOS 示例
dta app open --uri https://example.com
dta exec --shell "echo hello"
# Windows 关机（detach，不等待进程结束）:
# dta exec --detach -- shutdown /s /t 0

# Windows UI Automation（windows/amd64，含无 CGO 的构建）:
# .\dta-windows-amd64.exe uia windows --process thunder --visible true
# .\dta-windows-amd64.exe uia invoke --process thunder --title 迅雷 --visible true --name 新建任务 --control Button
# .\dta-windows-amd64.exe uia at --x 580 --y 520
# uia at / uia_element_at can hit a transparent overlay (Xunlei suspension-renderer).
# Prefer --path or --runtime-id for an unnamed button.
```

HTTP 示例：

```bash
curl http://127.0.0.1:8080/api/health
curl -X POST http://127.0.0.1:8080/api/v1/apps/open \
  -H 'Content-Type: application/json' \
  -d '{"name":"TextEdit"}'
curl -X POST http://127.0.0.1:8080/api/v1/system/exec \
  -H 'Content-Type: application/json' \
  -d '{"shell":"echo hello"}'
# Windows shutdown:
# curl -X POST .../api/v1/system/exec -d '{"command":"shutdown","args":["/s","/t","0"],"detach":true}'

# Windows UI Automation:
# curl "http://127.0.0.1:8080/api/v1/uia/windows?process=thunder&visible=true"
# curl -X POST http://127.0.0.1:8080/api/v1/uia/invoke -H "Content-Type: application/json" -d "{\"process\":\"thunder\",\"title\":\"迅雷\",\"visible\":true,\"name\":\"新建任务\",\"control\":\"Button\"}"
```

更多架构说明见仓库内 [`AGENTS.md`](./AGENTS.md)。

---

## 发布物说明

Release 只发布单文件，不再附带 zip / tar.gz 压缩包。

| 资产 | 用途 |
|------|------|
| `dta-mcp-darwin-arm64` / `dta-mcp-darwin-amd64` | macOS MCP 单文件 |
| `dta-darwin-arm64` / `dta-darwin-amd64` | macOS Server/CLI 单文件 |
| `dta-mcp-windows-amd64.exe` / `dta-windows-amd64.exe` | Windows 单文件 |
| `install.sh` / `setup-macos.sh` | macOS 一键安装 / 更新 + 授权引导（内容相同） |
| `checksums-<os>-<arch>.txt` | 该平台产物的 SHA-256 |
