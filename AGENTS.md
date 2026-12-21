# Desktop Agent — 项目说明（给 Agent / 开发者）

## 目标

跨平台桌面自动化 Agent，面向 **Windows** 与 **macOS**（Linux 为备用实现），提供：

- 窗口：获取列表、选择/聚焦、锁定目标、边界查询
- 屏幕：全屏/区域/窗口截图
- 控制：鼠标移动/点击/拖拽、键盘按键/输入
- 系统：打开应用、执行主机命令（可关机等）

对外通过 HTTP / WebSocket / gRPC / MCP（stdio 或 HTTP）暴露统一 Driver 能力。

## 推荐依赖与选型结论

| 能力 | 库 | 结论 |
|------|----|------|
| 鼠标 / 键盘 / 窗口激活与标题 | [`go-vgo/robotgo`](https://github.com/go-vgo/robotgo) | **采用**：跨平台原子操作成熟，作为控制与窗口辅助主路径 |
| 显示器 / 区域截图 | [`kbinani/screenshot`](https://github.com/kbinani/screenshot) | **采用**：截图 API 清晰，多显示器友好；窗口截图 = 取窗口矩形 + `CaptureRect` |
| 窗口枚举（HWND / AX） | 平台原生 API（Win32 / CoreGraphics） | **补充**：进程列表不等于窗口列表；Windows 用 `EnumWindows`，macOS 用 `CGWindowList` |
| 坐标缩放 | 自研 `pkg/utils/dpi` | **必须**：高 DPI 下逻辑坐标与物理像素不一致 |

> 构建需要 **CGO**（robotgo / screenshot 均依赖系统库）。Windows 需 mingw；macOS 需 Xcode CLT；Linux 备用路径需 X11 开发库。  
> Windows 进程会在启动时调用 `SetProcessDpiAwarenessContext(PerMonitorV2)`；未启用 DPI 感知时，`/api/v1/screen/scale` 常错误返回 `factor: 1`。

## 目录结构

```
desktop-agent/
├── cmd/
│   ├── agent/
│   │   └── main.go             // 程序入口：分发 CLI 子命令 / serve
│   ├── mcp/
│   │   └── main.go             // MCP 独立入口：stdio 或 HTTP 暴露 Driver Tools
│   └── uiadump/
│       └── main.go             // Windows UIA 调试工具
├── pkg/
│   ├── cli/                    // CLI：一对一映射 Driver 能力，便于本地验证
│   ├── pointer/                // 截图像素与鼠标坐标映射
│   ├── uia/                    // Windows UI Automation（纯 Go，windows/amd64）
│   ├── driver/                 // 核心：跨平台原子操作驱动 (纯 SDK 层)
│   │   ├── fake/               // 测试用内存 Driver
│   │   ├── remote/             // HTTP 客户端 Driver（对接远端 agent serve）
│   │   ├── driver.go           // 统一接口定义 (Driver 接口)
│   │   ├── keyboard.go         // 键盘通用定义/按键映射
│   │   ├── mouse.go            // 鼠标通用定义
│   │   ├── screen.go           // 截屏通用定义
│   │   ├── window.go           // 窗口通用定义
│   │   ├── driver_windows.go   // Windows 底层实现 (Win32 / robotgo / screenshot)
│   │   ├── driver_darwin.go    // macOS 底层实现 (CoreGraphics / robotgo / screenshot)
│   │   └── driver_linux.go     // Linux 底层实现 (X11 / Wayland, 备用)
│   ├── server/                 // 通讯层：将 Driver 能力通过 API 对外暴露
│   │   ├── http/               // RESTful API 路由与 Handler
│   │   ├── ws/                 // WebSocket 长连接 (实时控制 / 流式截屏)
│   │   ├── grpc/               // gRPC 接口定义与实现
│   │   └── mcp/                // MCP Tools（官方 go-sdk，stdio；可挂本地或 remote Driver）
│   └── utils/
│       ├── dpi/                // 跨平台 DPI 缩放与逻辑/物理坐标转换
│       └── permission/         // 系统权限检测与引导 (macOS TCC / Win 管理员)
├── api/                        // Protobuf / OpenAPI
│   └── v1/
├── config/                     // 配置加载 (端口、Token 等)
├── build/                      // 打包、交叉编译、GitHub Actions
├── scripts/macos/install.sh    // macOS 一键安装 / 更新 / 授权
├── README.md                   // 英文说明（GitHub 首页）
├── README.zh-CN.md             // 中文说明
├── AGENTS.md                   // 本文件：结构与约定，避免后续遗忘
├── go.mod
└── go.sum
```

## 分层约定

1. **`pkg/driver`**：无 UI、无传输协议；只做原子桌面操作。平台文件用 build tag 隔离。
2. **`pkg/driver/remote`**：`Driver` 的 HTTP 客户端实现，对接远端 `dta serve`（供 MCP / 其他进程复用）。
3. **`pkg/server/*`**：只依赖 `Driver` 接口，禁止直接调用 robotgo / Win32。
4. **`cmd/agent`**：组装配置、Driver、权限检查与各传输层，负责进程生命周期。
5. **`cmd/mcp`**：独立 MCP 进程入口（stdio）；默认本地 Driver，可用 `--remote` 转发到远端 HTTP agent。
6. **锁定（Lock）语义**：`LockWindow` 记录目标窗口并聚焦；Windows 额外把该窗口置顶。后续鼠标/键盘操作**不会**自动绑定到该窗口，坐标仍是屏幕坐标。`click_image` 使用最近一次截图的 frame；该 frame 是进程内一份，并发客户端会互相覆盖。

## API 文档同步规则（必须遵守）

**每次新增、修改或删除对外接口时，必须同步更新文档与契约文件，禁止只改代码不改文档。**

至少同步这些文件（按变更面勾选）：

| 变更面 | 必须更新 |
|--------|----------|
| HTTP 路由 / 请求体 / 响应体 | `api/v1/openapi.yaml`（路径、method、requestBody、responses 与实现一致） |
| 本文件中的 HTTP 一览表 | `AGENTS.md`「HTTP API」表格 |
| gRPC | `api/v1/agent.proto`，并执行 `bash build/gen-proto.sh` 再生 `*.pb.go` |
| MCP Tools / 传输 | `pkg/server/mcp/tools_*.go`、`cmd/mcp`（及必要时本文件 MCP 说明） |
| CLI | `pkg/cli/*` 与本文件 CLI 示例 |
| WebSocket 消息类型 | `pkg/server/ws` 与相关说明 |
| remote 客户端 | `pkg/driver/remote`（若 HTTP 路径有变） |

自检（改接口后提交前）：

1. 对比 `pkg/server/http/server.go` 里所有 `HandleFunc` 与 `api/v1/openapi.yaml` 的 `paths`，**不得缺漏**。
2. requestBody / 查询参数字段名与 handler 结构体 `json` tag **完全一致**。
3. 若只改了实现、未改契约，PR / commit 说明里写清原因；默认视为遗漏，应补文档。

## HTTP API（v1 前缀）

| Method | Path | 说明 |
|--------|------|------|
| GET | `/api/health` | 健康检查 |
| GET | `/api/v1/permissions` | 权限探测（macOS TCC / Windows DPI 等） |
| GET | `/api/v1/windows` | 窗口列表 |
| GET | `/api/v1/windows/{id}` | 单个窗口信息 |
| POST | `/api/v1/windows/{id}/focus` | 聚焦/选择窗口 |
| POST | `/api/v1/windows/{id}/lock` | 锁定窗口 |
| POST | `/api/v1/windows/unlock` | 解除锁定 |
| GET | `/api/v1/windows/locked` | 当前锁定窗口 |
| GET | `/api/v1/screen/displays` | 显示器列表（附带 scale） |
| GET | `/api/v1/screen/scale` | 桌面缩放 / DPI（`factor`、`dpi`、`awareness`；坐标为物理像素） |
| POST | `/api/v1/screen/capture` | 截图（display / rect / window）；`include_cursor=true` 时把鼠标画进图；响应头带本次截图 frame |
| GET | `/api/v1/mouse/position` | 鼠标当前位置 |
| POST | `/api/v1/mouse/move` | 移动鼠标（`smooth=true` 时线性滑动，否则瞬移） |
| POST | `/api/v1/mouse/click` | 点击（鼠标坐标） |
| POST | `/api/v1/mouse/click-image` | 按最近一张截图的像素点击（自动换算 DPI 与原点） |
| POST | `/api/v1/mouse/move-image` | 移动到截图像素（可选 `smooth`、`view_width`/`view_height`） |
| POST | `/api/v1/mouse/drag` | 拖拽（from_x/from_y → to_x/to_y，鼠标坐标） |
| POST | `/api/v1/mouse/drag-image` | 在截图像素之间拖拽 |
| POST | `/api/v1/mouse/scroll` | 滚轮（`dx` / `dy`） |
| POST | `/api/v1/keyboard/tap` | 按键 |
| POST | `/api/v1/keyboard/shortcut` | 发射快捷键和弦（如 `ctrl+shift+s`） |
| POST | `/api/v1/keyboard/type` | 输入文本 |
| POST | `/api/v1/apps/open` | 打开应用 / 文件 / URI（`name` / `path` / `uri` 三选一） |
| POST | `/api/v1/system/exec` | 在 agent 主机执行命令（`command`+`args` 或 `shell`；`detach` 适合关机） |
| GET | `/api/v1/uia/windows` | Win32 窗口列表（`class` / `process` / `title` 子串，`visible`）；与 `/windows` 无关 |
| POST | `/api/v1/uia/dump` | 按 hwnd 或过滤器转储 UIA 树（`depth` 默认 60、上限 128；`max` 默认 20000、上限 100000；`view` raw\|control），JSON |
| POST | `/api/v1/uia/find` | 查找元素（name / exact / normalize / control / path / runtime_id / x,y） |
| POST | `/api/v1/uia/invoke` | InvokePattern。选择器与 find 相同 |
| POST | `/api/v1/uia/value` | ValuePattern.SetValue（`value`，空串清空） |
| POST | `/api/v1/uia/element` | ElementFromPoint（`x`,`y` 物理像素）。透明覆盖层（如迅雷 `suspension-renderer`）可能被命中；无名按钮优先用 `path` / `runtime_id` |

鉴权：配置 `token` 时，请求头需带 `Authorization: Bearer <token>`。`GET /api/health` 不校验 token。gRPC **当前没有** token 校验。

> `system/exec` 可执行任意主机命令（含关机），务必配合 token / 网络访问控制使用。默认 `dta serve` 监听 `:8080` / `:9090`（全部网卡）且 token 为空；`dta-mcp --http/--daemon` 默认 `0.0.0.0:8765`。详见 [`SECURITY.md`](./SECURITY.md)。

## CLI（一对一本地验证）

CLI 与 Driver 能力一一对应，优先用它做手工验收与自动化测试：

```bash
# 构建（生产能力需要 CGO）
CGO_ENABLED=1 go build -o bin/dta ./cmd/agent

# 全链路巡检（发布包验收首选）
./bin/dta inspect
./bin/dta inspect --out ./inspect-out

# 窗口列表（可筛选）
./bin/dta windows list --json
./bin/dta windows list --contains chrome
./bin/dta windows list --title "Editor" --owner code
./bin/dta windows get <id> --json          # 窗口信息
./bin/dta windows focus <id>               # 选择/聚焦
./bin/dta windows lock <id>
./bin/dta windows locked
./bin/dta windows unlock

# HTTP 获取窗口列表
# GET /api/v1/windows
# GET /api/v1/windows?contains=chrome

# 截图
./bin/dta screen displays --json
./bin/dta screen scale --json                          # 桌面缩放 factor / dpi
./bin/dta screen capture --display 0 -o desktop.png    # 整个桌面
./bin/dta screen capture --display 0 --cursor -o desktop-cursor.png # 画出鼠标

./bin/dta screen capture --window <id> -o window.png   # 窗口截图
./bin/dta screen capture --rect 0,0,800,600 -o rect.png

# 鼠标 / 键盘
./bin/dta mouse position --json
./bin/dta mouse move --x 100 --y 200
./bin/dta mouse move --x 100 --y 200 --smooth   # linear slide
./bin/dta mouse click --button left
# 截图像素 → 鼠标坐标。2x 截图 (1440,900) 点到屏幕 (720,450)。
./bin/dta mouse click-image --x 1440 --y 900 \
  --image-width 2880 --image-height 1800 \
  --origin-x 0 --origin-y 0 \
  --screen-width 1440 --screen-height 900
./bin/dta mouse move-image --x 100 --y 200 --smooth \
  --image-width 2880 --image-height 1800 \
  --origin-x 0 --origin-y 0 \
  --screen-width 1440 --screen-height 900
./bin/dta mouse drag --from-x 100 --from-y 100 --to-x 400 --to-y 300
./bin/dta mouse drag-image --from-x 0 --from-y 0 --to-x 200 --to-y 100 \
  --image-width 2880 --image-height 1800 \
  --origin-x 0 --origin-y 0 \
  --screen-width 1440 --screen-height 900
./bin/dta mouse scroll --dy -3
./bin/dta keyboard tap enter --mod ctrl
./bin/dta keyboard shortcut ctrl+shift+s
./bin/dta keyboard type "hello"

# 打开应用 / 网页
./bin/dta app open --name notepad
./bin/dta app open --uri https://example.com
# POST /api/v1/apps/open  {"name":"notepad"}

# 执行主机命令（关机示例请加 --detach）
./bin/dta exec --shell "echo hello"
./bin/dta exec --detach -- shutdown /s /t 0

# UI Automation（仅 windows/amd64，含 CGO_ENABLED=0；与 windows list 无关）
./bin/dta uia windows --process thunder --title "迅雷" --visible true --json
./bin/dta uia dump --hwnd 0x40128 --view raw --json
./bin/dta uia find --process thunder --title "迅雷" --visible true --name "新建任务" --control Button
./bin/dta uia invoke --hwnd 0x40128 --path 0/2/1
./bin/dta uia set --hwnd 0x301E0 --name "添加多个下载链接" --control Edit --value "https://example.com/a.zip"
./bin/dta uia at --x 580 --y 520
# POST /api/v1/uia/invoke {"process":"thunder","title":"迅雷","visible":true,"name":"新建任务","control":"Button"}
# POST /api/v1/system/exec  {"command":"shutdown","args":["/s","/t","0"],"detach":true}

# 启动服务（也兼容旧用法：直接传 --http/--config）
./bin/dta serve --config config/config.example.yaml
```

## MCP（stdio / HTTP）

独立进程入口，基于官方 [`modelcontextprotocol/go-sdk`](https://github.com/modelcontextprotocol/go-sdk)，暴露与 HTTP/CLI 对齐的 Tools（窗口 / 截屏 / 鼠标 / 键盘）。日志输出到 **stderr**。

同一个 `dta-mcp` 命令有两种用法：

| 模式 | 启动 | 行为 |
|------|------|------|
| **stdio**（默认） | `dta-mcp` | Cursor 用 `command` 拉起本机进程 |
| **HTTP** | `dta-mcp --http` / `dta-mcp --port 8765` / `dta-mcp --daemon` | Streamable HTTP，监听 `0.0.0.0`，默认端口 `8765`，路径 `/mcp` |

HTTP 模式不需要配置文件。`--port` 可改端口。`--daemon` 会后台挂起，日志写到 `~/.dta/dta-mcp.log`。监听 `0.0.0.0` 时建议同时传 `--token`。

### 后端选择（互斥，启动时固定）

| 模式 | 条件 | 行为 |
|------|------|------|
| **local**（默认） | 未传 `--remote`，且未设 `DESKTOP_AGENT_REMOTE` | 本机 `driver.New()`，截屏/键鼠都作用在**运行 mcp 的这台机器** |
| **remote** | `--remote <url>` 或环境变量 `DESKTOP_AGENT_REMOTE` | 全部 Tool **只**转发到该 URL 上的 `dta serve` HTTP API |

要点：

- 有 `--remote` 时**不会**再用本机桌面；不是“优先远程、失败回落本机”。
- 远程连不上会直接失败，不会悄悄改成本地截屏。
- `capture_screen` 截的是**当前后端**的屏幕：remote 模式 = 远端桌面；local 模式 = 本机桌面。
- 若 `--remote` 写成 `http://127.0.0.1:8080` 且本机也在跑 `dta serve`，截到的就是本机（因为远端就是本机）。

```bash
# 推荐：macOS 用安装脚本一次装好 dta + dta-mcp（安装 / 更新 / 授权）
# GITHUB_TOKEN 可选，用于 GitHub API 限额。
curl -fsSL https://github.com/SmilingXinyi/desktop-agent/releases/latest/download/install.sh | sh
# 然后：dta-mcp    或    dta serve

# 或本地构建（本机控制需要 CGO；仅 remote 模式可用 CGO_ENABLED=0）
CGO_ENABLED=1 go build -o bin/dta-mcp ./cmd/mcp

# local stdio：控本机
./bin/dta-mcp

# HTTP：默认 0.0.0.0:8765，可后台挂起
./bin/dta-mcp --daemon
./bin/dta-mcp --http --port 9000 --token <token>

# 旧用法：本机 dta-mcp 把 Tools 转到远端 dta serve
./bin/dta-mcp --remote http://192.168.1.10:8080 --token <token>
```

Cursor MCP 配置示例（本机 local，stdio）：

```json
{
  "mcpServers": {
    "dta": {
      "command": "/absolute/path/to/dta-mcp"
    }
  }
}
```

Cursor MCP 配置示例（远端 HTTP。目标机器先执行 `dta-mcp --daemon`）：

```json
{
  "mcpServers": {
    "dta": {
      "url": "http://192.168.1.10:8765/mcp",
      "headers": {
        "Authorization": "Bearer your-token"
      }
    }
  }
}
```

启动后看 stderr 日志：`mode=local` 或 `mode=remote:http://...`，可确认当前后端。

主要 Tools：`list_windows`、`focus_window`、`lock_window`、`capture_screen`、`mouse_move`、`mouse_click`、`click_image`、`move_image`、`drag_image`、`key_tap`、`fire_shortcut`、`type_text`、`open_app`、`exec_command`，以及 UI Automation：`uia_list_windows`、`uia_dump`、`uia_find`、`uia_invoke`、`uia_set_value`、`uia_element_at`（完整列表见 `pkg/server/mcp`）。

`capture_screen` 默认不含鼠标光标；传 `include_cursor=true` 会把当前光标画进截图。光标隐藏时画面保持原样。

`click_image` / `move_image` / `drag_image` 的坐标是最近一次 `capture_screen` 的像素（左上角为 0,0）。服务端用该次截图的位图尺寸和鼠标坐标系矩形做映射，因此高 DPI 下截图比屏幕大、或窗口截图带原点时，点击会落到对应位置。`mouse_click` 仍使用原始鼠标坐标。若模型看到的是缩放后的图，传入 `view_width` / `view_height`。

UIA 仅 windows/amd64（`CGO_ENABLED=0` 的 dta / dta-mcp 也可以）。Chromium/Electron 需 `--force-renderer-accessibility`，进程要在交互式用户会话里。名称按去掉私用区图标字形后的文本匹配（`normalize` 默认 true），返回值仍是原始 Name。`path`（如 `[0,2,1]`）和 `runtime_id` 用来点没有名字的图标按钮。`uia_element_at` / `uia at` 用屏幕坐标，但命中的是该点最上层窗口，透明覆盖层（如迅雷 `suspension-renderer`）可能挡住目标；无名按钮优先用 `path` 或 `runtime_id`。

### 如何开启全链路（纠正常见误区）

| 错误理解 | 正确做法 |
|----------|----------|
| 使用 `CGO_ENABLED=0` / `*-nocgo` stub 包就能控制桌面 | 必须使用**原生 CGO 构建**（发布资产名不含 `-nocgo`） |
| GitHub Actions 手动开关决定 push/PR 是否跑集成 | **push/PR 始终跑 Windows/macOS integration**；`workflow_dispatch` 开关只影响手动运行；Ubuntu 仅 unit |
| 不授权也能在 macOS 截屏/控键鼠 | 需在系统设置中授予 Accessibility + Screen Recording |

Release 只发布单文件二进制（`dta-<os>-<arch>` / `dta-mcp-<os>-<arch>`）以及 checksums 与 macOS 安装脚本，不再打包 zip / tar.gz。装好后先执行 `dta inspect`。

macOS 一键安装 / 更新：

```bash
curl -fsSL https://github.com/SmilingXinyi/desktop-agent/releases/latest/download/install.sh | sh

# 安装后可直接：
dta inspect
dta serve
dta-mcp

# 仅做本机授权检查时：
dta setup
```

脚本会：下载最新（或指定）Release 的单文件、校验 SHA-256、安装到 `~/.local/bin`、去掉 quarantine、可选 ad-hoc 签名、打开「辅助功能 / 屏幕录制」设置页。**开关仍需你手动打开**（macOS TCC 限制）。重复执行同一条命令即更新。

## 测试

```bash
# 一对一 CLI 测试（fake Driver，CI 可跑）
CGO_ENABLED=0 go test ./pkg/cli/ ./pkg/driver/... ./pkg/server/mcp/

# 真实驱动集成测试（需 CGO + 桌面环境）
CGO_ENABLED=1 go test ./pkg/driver -count=1 -v -run Integration
```

## GitHub Actions

| Workflow | 触发 | 作用 |
|----------|------|------|
| `.github/workflows/ci.yml` | push/PR 到 `main`，或 `workflow_dispatch` | **unit**（Ubuntu）：`CGO_ENABLED=0` vet/test + stub 产物；**integration**：仅 Windows/macOS 跑桌面控制 CGO 集成（Ubuntu 不做桌面集成）。`upload-artifact` 失败（含配额满）不使 job 失败；integration 自己构建，不下载这些产物。Windows 优先用 runner 镜像自带的 MinGW gcc（`C:\mingw64\bin`，否则 `C:\msys64\mingw64\bin` 或 PATH 上的 `gcc`），找不到才用 `msys2/setup-msys2` 安装 `mingw-w64-x86_64-gcc`。`CC` 不设置，`CGO_ENABLED=1` |
| `.github/workflows/release.yml` | 推送 `v*` tag，或手动指定已有 tag | 仅构建 **Windows / macOS** 发布产物（Linux 不进入 Release）。`darwin/amd64` 在 `macos-26-intel` 上原生构建，`darwin/arm64` 在 `macos-latest` 上构建；macOS job 会核对 runner 架构。每个平台 job 自己 `package.sh` 后用 `softprops/action-gh-release` 直接上传到该 tag 的 Release，不用 artifact 在 job 之间传文件。`package.sh` 只发布单文件二进制、checksums，以及 macOS 的 `install.sh` / `setup-macos.sh`。`overwrite_files` 只替换同名资产，不删除其他平台已有文件。`workflow_dispatch` 的 `only` 可为 `all`（默认）、`windows` 或 `darwin`。Windows 的 MinGW 选择与 CI 相同。镜像没有 Info-ZIP 时，Package 之前用预装的 `7z` 在 PATH 上提供 `zip -qr`（dispatch 旧 tag 时 checkout 的仍是该 tag 的归档版 `package.sh`） |

发布示例：

```bash
git tag v0.1.0
git push origin v0.1.0
# → Release 资产示例：
#    dta-mcp-darwin-arm64 / dta-mcp-windows-amd64.exe
#    dta-darwin-arm64 / dta-windows-amd64.exe / ...
#    install.sh / setup-macos.sh
#    checksums-windows-amd64.txt / checksums-darwin-amd64.txt / checksums-darwin-arm64.txt
```

本地打包：

```bash
VERSION=v0.1.0 CGO_ENABLED=0 bash build/build.sh
VERSION=v0.1.0 bash build/package.sh
```

GitHub 只执行仓库根目录 `.github/workflows/`。

## 本地开发

```bash
# 无 CGO 时使用 stub Driver（便于 CI / 交叉编译）
CGO_ENABLED=0 go build ./...

# 重新生成 gRPC 代码
bash build/gen-proto.sh
```

## Commit 约定

使用 Conventional Commits，例如：`feat: add window lock API`、`fix: correct dpi scale on windows`。
