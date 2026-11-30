# CursorOverlay v4.0

Windows 鼠标悬浮准星 / 圆环工具 —— 跟随鼠标的短十字准星或空心圆环，置顶、点击穿透、托盘常驻、全局快捷键一键开关。

## 下载

| 文件 | 说明 |
|---|---|
| `CursorOverlay-v4.0-windows-amd64.exe` | 单文件绿色版，Windows 10 / 11 x64，**无需安装、无需 .NET / Go** |

## 校验

```
SHA256  d4033454904861f9f01e69bd75dc4eb58470b352370eb752ed35e3f728364218
```

PowerShell 校验命令：

```powershell
Get-FileHash .\CursorOverlay-v4.0-windows-amd64.exe -Algorithm SHA256
```

## 使用

1. 下载后放到任意文件夹（建议固定位置，如 `D:\Tools\CursorOverlay\`），双击运行。
2. 程序静默启动：无窗口、无任务栏按钮，托盘（右下角 `^` 里）出现一个圆环图标。
3. **单击托盘图标** = 打开设置面板；**右键** = 菜单（开关 / 切模式 / 退出）。

| 操作 | 快捷键 |
|---|---|
| 开 / 关悬浮层 | `Ctrl+Alt+C` |
| 切换 十字 ⇄ 圆环 | `Ctrl+Alt+X` |

> 若默认热键被其他软件占用，程序会自动改用 `Ctrl+Alt+Q / W / E / M` 中第一个空闲的，并弹窗告知；
> 也可以在设置面板里点快捷键输入框，直接按下新的组合键重录。

## 主要特性

- 两种形态：短十字准星（FPS 手感）/ 空心圆环，参数与颜色独立记忆
- 逐像素透明分层窗口，鼠标完全穿透，周期性重申 TOPMOST，不会被其他"总在最前"工具盖住
- Per-Monitor V2 DPI 感知，笔记本 + 外接竖屏混插也精确跟随光标
- 设置面板：五大卡片、实时滑块、8 个预设色 + 系统完整调色盘、热键录制、开机自启开关
- 单实例运行，重复双击会打开已运行实例的设置面板
- 配置存于 `%APPDATA%\CursorOverlay\config.json`，异常退出会在同目录留 `crash.log`

## 系统要求

- Windows 10 / 11（x64）
- 无需管理员权限（开机自启写 HKCU，不写 HKLM）

## 源码与许可

源码：<https://github.com/Dudu-yyds/CursorOverlay>
许可：[MIT](https://github.com/Dudu-yyds/CursorOverlay/blob/main/LICENSE)

编译产物完全由本仓库源码经 GitHub Actions 构建，构建脚本见 `.github/workflows/build.yml`。