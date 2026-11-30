# CursorOverlay

**Windows 鼠标悬浮准星 / 圆环工具** —— 一个跟随鼠标的短十字准星或空心圆环，置顶、点击穿透、托盘常驻、全局快捷键一键开关。

> 用 Go + Win32 API 写成，**零第三方依赖**，编译产物是**单文件绿色 exe**（约 2 MB），免安装。

<p align="left">
  <a href="https://github.com/Dudu-yyds/CursorOverlay/releases/latest"><img alt="release" src="https://img.shields.io/github/v/release/Dudu-yyds/CursorOverlay?label=release&color=success"></a>
  <img alt="platform" src="https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-0078D4">
  <a href="https://github.com/Dudu-yyds/CursorOverlay/actions/workflows/build.yml"><img alt="build" src="https://img.shields.io/github/actions/workflow/status/Dudu-yyds/CursorOverlay/build.yml?label=build"></a>
  <a href="LICENSE"><img alt="license" src="https://img.shields.io/github/license/Dudu-yyds/CursorOverlay?color=blue"></a>
  <img alt="size" src="https://img.shields.io/badge/exe-2.16%20MB-brightgreen">
</p>

**[⬇ 下载最新版](https://github.com/Dudu-yyds/CursorOverlay/releases/latest)** · 单文件绿色版，Windows 10 / 11 x64，无需安装

<p align="center">
  <img src="docs/settings-cross.png" width="45%" alt="十字准星模式设置面板">
  &nbsp;&nbsp;
  <img src="docs/settings-circle.png" width="45%" alt="空心圆环模式设置面板">
</p>

---

## 特性

| | |
|---|---|
| 🎯 **两种形态** | 短十字准星（FPS 手感）⇄ 空心圆环，`Ctrl+Alt+X` 一键切换 |
| ⌨️ **全局快捷键** | `Ctrl+Alt+C` 开关悬浮层，可在设置面板里直接按键重录 |
| 🖱️ **鼠标穿透** | `WS_EX_TRANSPARENT`，点击、拖拽、游戏全部穿透，永远不抢焦点 |
| 📌 **真置顶** | 周期性重申 TOPMOST，钉钉 / Snipaste 这类"总在最前"的工具也盖不住 |
| 🎨 **实时调色** | 8 个预设色 + 系统完整调色盘（`ChooseColorW`），选中立即生效 |
| 🪟 **逐像素透明** | 离屏 32 位位图 + 预乘 alpha + `UpdateLayeredWindow`，边缘无锯齿 |
| 🖥️ **混合 DPI 友好** | Per-Monitor V2 感知，笔记本 + 外接竖屏（1080×1920）混插也精确跟随 |
| 🚀 **开机自启** | 设置面板一键写 `HKCU\...\Run`，无需管理员；另附两种手动方案 |
| 🔋 **极低开销** | 渲染线程 4 ms 轮询、位置不变不重绘，CPU 通常 < 1%，内存 ~10 MB |
| 💾 **配置持久化** | 所有参数自动存 `%APPDATA%\CursorOverlay\config.json` |

> 显示与否**只由快捷键 / 托盘开关控制**，不带任何"检测到游戏自动隐藏"的魔法——
> 进游戏想关就按一下 `Ctrl+Alt+C`。

## 截图

设置面板为五大分组卡片：显示模式 / 参数调节 / 颜色选择 / 快捷键设置 / 功能选项。

| 十字准星模式 | 空心圆环模式 |
|---|---|
| ![cross](docs/settings-cross.png) | ![circle](docs/settings-circle.png) |

## 快速开始

### 方式一：直接运行（推荐）

到 **[Releases](https://github.com/Dudu-yyds/CursorOverlay/releases/latest)** 下载
`CursorOverlay-v4.0-windows-amd64.exe`，放到任意文件夹双击运行即可（**绿色免安装，不需要 Go / .NET**）。

> 建议放到固定位置（如 `D:\Tools\CursorOverlay\`），因为开机自启记录的是 exe 的绝对路径，挪动后需重新勾选一次。

程序静默启动，不占任务栏，只在系统托盘（右下角通知区域，可能需要点 `^` 展开）留一个圆环图标。

### 方式二：自己编译

**唯一前置条件**：安装 [Go 1.22+](https://go.dev/dl/)（Windows amd64 msi，装完重开终端）。
**不需要** gcc / MinGW / Visual Studio——本程序只用 `syscall` 调 Win32，`CGO_ENABLED=0` 编译。

双击根目录的 `build.bat`，或手动执行：

```bat
cd src
set CGO_ENABLED=0
set GOOS=windows
set GOARCH=amd64
go build -trimpath -ldflags "-s -w -H windowsgui" -o ..\CursorOverlay.exe .
```

`src/go.mod` 已随源码提供，**全程无需联网**拉依赖。

## 使用说明

| 操作 | 方式 |
|---|---|
| 开 / 关悬浮效果 | 全局快捷键 `Ctrl+Alt+C`，或托盘菜单「启用悬浮层」 |
| 切换 十字 ⇄ 圆环 | 全局快捷键 `Ctrl+Alt+X`，或托盘菜单「切换模式」 |
| 打开设置面板 | **单击**托盘图标（Win11 折叠托盘先点 `^`），或托盘菜单「设置…」 |
| 退出程序 | 托盘菜单「退出」，或设置面板「退出程序」按钮 |

> ⚠️ **默认热键可能被其他软件抢占**（输入法、显卡驱动、外设工具常占用 `Ctrl+Alt+C/X`）。
> 程序启动时会自动检测：注册失败就依次改用备用组合 `Ctrl+Alt+Q → W → E → M`（取第一个空闲的），
> 并弹窗告知实际生效的组合。想手动指定：点设置面板的快捷键输入框，直接按下新组合即可（须含 Ctrl/Alt/Win 之一）。
> 万一全部被占用，托盘菜单仍可完成开关与模式切换。

### 设置面板

- 滑块（臂长 / 粗细 / 不透明度，或 外径 / 环宽 / 不透明度）：拖动即时生效、实时预览。
- 颜色：8 个预设色块 + 末尾「自定义颜色」预览块，点击弹出系统完整调色盘
  （自由拾色 / 输入 RGB / 16 个自定义槽位），确定后立即生效。
- 「启用悬浮层」「开机自动启动」两个复选框。
- 底部「退出程序」。所有改动自动保存到 `%APPDATA%\CursorOverlay\config.json`。

## 开机自启（三种任选）

1. **程序内开关（推荐）**：设置面板勾选「开机自动启动」。
   等效于在 `HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Run` 下写入
   `CursorOverlay = "…\CursorOverlay.exe"`，取消勾选即删除，无需管理员权限。
2. **启动文件夹法**：`Win+R` → `shell:startup`，把 exe 的快捷方式放进该文件夹。
3. **任务计划程序法**：创建基本任务 → 触发器「登录时」→ 操作「启动程序」指向 exe。

> 建议 exe 放好后**不要再移动**，否则需重新勾选一次开机自启（Run 键记录的是绝对路径）。

## 目录结构

```
CursorOverlay/
├── src/
│   ├── main.go        # 配置读写、热键注册、托盘、消息窗口、Win32 绑定（约 1000 行）
│   ├── overlay.go     # 悬浮覆盖层：分层透明窗口 + 光标跟随渲染线程
│   ├── settings.go    # 设置面板：自绘卡片/滑块/色块 + 热键录制（约 1500 行）
│   ├── entry.go       # 程序入口：单实例互斥、DPI 感知、消息循环
│   └── go.mod         # 模块定义（无外部依赖）
├── docs/              # README 截图
├── build.bat          # 一键编译脚本
├── LICENSE            # MIT
└── README.md
```

## 技术要点

- **置顶不遮挡**：`WS_EX_LAYERED | WS_EX_TRANSPARENT | WS_EX_NOACTIVATE` 的无激活弹窗 + TopMost，
  渲染线程每 ~250 ms 重申一次层级。
- **逐像素透明**：图形画进 `CreateDIBSection` 离屏位图，按预乘 alpha 处理后交给
  `UpdateLayeredWindow` 整层推送（而非颜色键抠图），边缘干净、任意桌面合成路径都真实上屏。
- **混合 DPI**：`SetProcessDpiAwarenessContext(PER_MONITOR_AWARE_V2)`，内部坐标一律物理像素，
  多显示器不同缩放时不会因坐标虚拟化跑到别的屏幕上。
- **跟随光标**：独立 `LockOSThread` 渲染线程以 4 ms 间隔轮询 `GetCursorPos`，
  位置 / 尺寸未变则直接跳过，参数变更只重建形状位图。
- **热键录制**：焦点从只读 EDIT 移回面板窗口，由面板 `WM_KEYDOWN` 解析真实按键组合
  （子类化转发在部分系统上不稳定，故不采用）。
- **自定义调色**：`comdlg32!ChooseColorW`（`CC_FULLOPEN | CC_ANYCOLOR`），
  `CHOOSECOLORW.LStructSize` 必须传 `unsafe.Sizeof` 实际值。
- **单实例**：命名互斥量 `Local\CursorOverlay_SingleInstance`；重复双击 exe 会打开
  已运行实例的设置面板（`FindWindowW` + 自定义消息），而不是静默退出。
- **健壮性**：所有窗口过程 `defer recover`，panic 写 `%APPDATA%\CursorOverlay\crash.log`；
  退出流程幂等（避免重复关闭 channel 导致崩溃）；托盘图标注册失败会在 30 秒内自动重试。

## 常见问题

- **托盘里找不到图标**：点右下角 `^` 展开隐藏图标。若完全没有（Explorer 重启过、开机自启抢跑），
  程序会在 30 秒内每 500 ms 自动重试加入托盘；也可以双击 exe（已在运行时直接弹出设置面板）。
- **快捷键无效**：与已装软件冲突，换一个组合即可（设置面板直接按键录制）。
- **杀毒软件报警**：Go 编译的裸 exe 偶有误报，源码全部在本仓库，可自行编译核对。
- **改了参数没反应**：极旧显卡驱动下分层窗口重绘可能有延迟，移动一下鼠标即可。
- **`%APPDATA%\CursorOverlay\crash.log`**：异常退出会留下 panic 堆栈，反馈问题时请一并提供。

## 二次开发

改动集中在 `src/`：

- **新增参数**：`main.go` 的 `Config` 加字段 → `defaultConfig()` 给默认值 → `normalize()` 限幅 →
  在 `overlay.go` 的 `buildShape`（绘制）与 `settings.go` 的 `sliderSpecs`/`buildControls`（界面）中使用。
- **改准星画法**：`overlay.go` 的 `buildShape`。
- **改面板版式**：`settings.go` 顶部的布局常量与 `panelCards()`/`buildControls()`。
- **重编译**：运行 `build.bat`（先托盘退出旧进程）。

## 许可

[MIT](LICENSE)