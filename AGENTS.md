# Desktop Agent — 项目说明（给 Agent / 开发者）

## 目标

跨平台桌面自动化 Agent，面向 **Windows** 与 **macOS**（Linux 为备用实现），提供：

- 窗口：获取列表、选择/聚焦、锁定目标、边界查询
- 屏幕：全屏/区域/窗口截图
- 控制：鼠标移动/点击/拖拽、键盘按键/输入

对外通过 HTTP / WebSocket / gRPC 暴露统一 Driver 能力。

## 推荐依赖与选型结论

| 能力 | 库 | 结论 |
|------|----|------|
| 鼠标 / 键盘 / 窗口激活与标题 | [`go-vgo/robotgo`](https://github.com/go-vgo/robotgo) | **采用**：跨平台原子操作成熟，作为控制与窗口辅助主路径 |
| 显示器 / 区域截图 | [`kbinani/screenshot`](https://github.com/kbinani/screenshot) | **采用**：截图 API 清晰，多显示器友好；窗口截图 = 取窗口矩形 + `CaptureRect` |
| 窗口枚举（HWND / AX） | 平台原生 API（Win32 / CoreGraphics） | **补充**：进程列表不等于窗口列表；Windows 用 `EnumWindows`，macOS 用 `CGWindowList` |
| 坐标缩放 | 自研 `pkg/utils/dpi` | **必须**：高 DPI 下逻辑坐标与物理像素不一致 |

> 构建需要 **CGO**（robotgo / screenshot 均依赖系统库）。Windows 需 mingw；macOS 需 Xcode CLT；Linux 备用路径需 X11 开发库。

## 目录结构

```
desktop-agent/
├── cmd/
│   └── agent/
│       └── main.go             // 程序入口：解析命令行参数、初始化组件、启动服务
├── pkg/
│   ├── driver/                 // 核心：跨平台原子操作驱动 (纯 SDK 层)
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
│   │   └── grpc/               // gRPC 接口定义与实现
│   └── utils/
│       ├── dpi/                // 跨平台 DPI 缩放与逻辑/物理坐标转换
│       └── permission/         // 系统权限检测与引导 (macOS TCC / Win 管理员)
├── api/                        // Protobuf / OpenAPI
│   └── v1/
├── config/                     // 配置加载 (端口、Token 等)
├── build/                      // 打包、交叉编译、GitHub Actions
├── AGENTS.md                   // 本文件：结构与约定，避免后续遗忘
├── go.mod
└── go.sum
```

## 分层约定

1. **`pkg/driver`**：无 UI、无传输协议；只做原子桌面操作。平台文件用 build tag 隔离。
2. **`pkg/server/*`**：只依赖 `Driver` 接口，禁止直接调用 robotgo / Win32。
3. **`cmd/agent`**：组装配置、Driver、权限检查与各传输层，负责进程生命周期。
4. **锁定（Lock）语义**：`LockWindow` 将后续控制默认绑定到目标窗口（先激活再操作）；不是 OS 级窗口禁移，除非平台实现额外支持 always-on-top。

## HTTP API（v1 前缀）

| Method | Path | 说明 |
|--------|------|------|
| GET | `/api/v1/health` | 健康检查 |
| GET | `/api/v1/windows` | 窗口列表 |
| POST | `/api/v1/windows/{id}/focus` | 聚焦/选择窗口 |
| POST | `/api/v1/windows/{id}/lock` | 锁定窗口 |
| POST | `/api/v1/windows/unlock` | 解除锁定 |
| GET | `/api/v1/screen/displays` | 显示器列表 |
| POST | `/api/v1/screen/capture` | 截图（display / rect / window） |
| POST | `/api/v1/mouse/move` | 移动鼠标 |
| POST | `/api/v1/mouse/click` | 点击 |
| POST | `/api/v1/keyboard/tap` | 按键 |
| POST | `/api/v1/keyboard/type` | 输入文本 |

鉴权：配置 `token` 时，请求头需带 `Authorization: Bearer <token>`。

## 本地开发

```bash
# 生产能力需要 CGO（robotgo / screenshot）
CGO_ENABLED=1 go build -o bin/agent ./cmd/agent

# 启动（默认 :8080，同时监听 gRPC :9090）
./bin/agent --config config/config.example.yaml

# 无 CGO 时使用 stub Driver（便于 CI / 交叉编译）
CGO_ENABLED=0 go build ./...

# 重新生成 gRPC 代码
bash build/gen-proto.sh
```

GitHub Actions 工作流：`.github/workflows/ci.yml`（`build/.github/workflows/ci.yml` 为同内容备份）。

## Commit 约定

使用 Conventional Commits，例如：`feat: add window lock API`、`fix: correct dpi scale on windows`。
