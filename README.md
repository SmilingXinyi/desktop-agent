# Desktop Agent

跨平台桌面自动化 Agent（**Windows / macOS**）：窗口、截屏、键鼠、打开应用。  
对外提供 HTTP / WebSocket / gRPC，以及 MCP（stdio）。

---

## macOS 一键准备（推荐）

把二进制下到**当前目录**，并自动完成授权相关处理（去隔离属性、ad-hoc 签名、打开隐私设置页）。  
**脚本通过管道执行，不会落盘。**

> 系统仍要求你在弹出的「隐私与安全性」里，手动打开 **辅助功能** 与 **屏幕录制** 开关（macOS TCC 限制，任何 App 都无法代点）。

### 只要 MCP（给 Cursor 用）

在目标目录执行（Apple Silicon / Intel 会自动识别）：

```bash
curl -fsSL https://github.com/SmilingXinyi/desktop-agent/releases/download/v0.2.5/setup-macos.sh \
  | bash -s -- --download mcp
```

完成后当前目录会有可执行文件 `mcp`，例如：

```bash
./mcp
# 或对接远端 agent serve：
./mcp --remote http://HOST:8080 --token TOKEN
```

Cursor MCP 配置示例：

```json
{
  "mcpServers": {
    "desktop-agent": {
      "command": "/绝对路径/mcp"
    }
  }
}
```

### 只要 Server（`agent serve`）

```bash
curl -fsSL https://github.com/SmilingXinyi/desktop-agent/releases/download/v0.2.5/setup-macos.sh \
  | bash -s -- --download agent
```

```bash
./agent serve
# 默认 HTTP/WS :8080 ，gRPC :9090
```

### MCP + Server 一起下

```bash
curl -fsSL https://github.com/SmilingXinyi/desktop-agent/releases/download/v0.2.5/setup-macos.sh \
  | bash -s -- --download all
```

### 指定版本 / 私有仓库 Token

```bash
export DESKTOP_AGENT_VERSION=v0.2.5          # 可选，默认脚本内置版本
export GITHUB_TOKEN=ghp_xxx                  # 私有 Release 需要
curl -fsSL https://github.com/SmilingXinyi/desktop-agent/releases/download/${DESKTOP_AGENT_VERSION}/setup-macos.sh \
  | bash -s -- --download mcp --version "${DESKTOP_AGENT_VERSION}"
```

### 脚本会自动做什么

| 步骤 | 说明 |
|------|------|
| 下载 | 按 CPU 架构拉取 `mcp-darwin-*` / `agent-darwin-*`，保存为当前目录下的 `mcp` / `agent` |
| 可执行 | `chmod +x` |
| 去隔离 | 清除 `com.apple.quarantine`（避免「已损坏 / 无法打开」） |
| 签名 | ad-hoc `codesign`（减轻部分拦截） |
| 授权引导 | 自动打开「辅助功能」「屏幕录制」设置页 |

**不需要**自己敲 `xattr`、`codesign` 等命令。

管道方式（`curl \| bash`）下，安装脚本本身**不会保存成文件**。若你改成先下载再执行，可加 `--ephemeral`，跑完后自动删除脚本：

```bash
curl -fsSL .../setup-macos.sh -o setup-macos.sh
bash setup-macos.sh --download mcp --ephemeral
# setup-macos.sh 已删除；mcp 留在当前目录
```

---

## Windows 快速开始

1. 下载 [Release](https://github.com/SmilingXinyi/desktop-agent/releases) 中的  
   `agent-windows-amd64-*.zip` 和/或 `mcp-windows-amd64.exe`
2. 解压后运行：

```powershell
.\agent.exe serve
.\mcp.exe
```

---

## 常用能力（装好后）

```bash
./agent inspect                          # 全链路自检
./agent windows list --json
./agent screen capture --display 0 -o desktop.png
./agent keyboard shortcut ctrl+shift+s
./agent app open --name TextEdit         # macOS 示例
./agent app open --uri https://example.com
./agent exec --shell "echo hello"
# Windows 关机（detach，不等待进程结束）:
# ./agent exec --detach -- shutdown /s /t 0

# Windows UI Automation（windows/amd64，含无 CGO 的构建）:
# .\agent.exe uia windows --process thunder --visible true
# .\agent.exe uia invoke --process thunder --title 迅雷 --visible true --name 新建任务 --control Button
# .\agent.exe uia at --x 580 --y 520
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

| 资产 | 用途 |
|------|------|
| `mcp-darwin-arm64` / `mcp-darwin-amd64` | macOS MCP 单文件 |
| `agent-darwin-arm64` / `agent-darwin-amd64` | macOS Server/CLI 单文件 |
| `setup-macos.sh` | macOS 一键下载 + 授权引导（可管道执行、不落盘） |
| `*-windows-amd64*` | Windows 包 |
| `agent-*-vX.Y.Z.tar.gz` / `.zip` | 完整归档（含配置与文档） |
