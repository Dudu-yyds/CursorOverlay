@echo off
rem ============================================================
rem  CursorOverlay 一键编译脚本
rem  前置条件：已安装 Go 1.21+（https://go.dev/dl/），无需 gcc / VS
rem ============================================================
setlocal
cd /d "%~dp0src"

where go >nul 2>nul
if errorlevel 1 (
    echo [错误] 未找到 go 命令。请先安装 Go：https://go.dev/dl/
    echo        安装后重新打开本脚本所在目录的终端再运行。
    pause
    exit /b 1
)

if not exist go.mod (
    go mod init cursoroverlay
    if errorlevel 1 ( echo [错误] go mod init 失败 & pause & exit /b 1 )
)

set CGO_ENABLED=0
set GOOS=windows
set GOARCH=amd64

echo 正在编译 ...
go build -trimpath -ldflags "-s -w -H windowsgui" -o "..\CursorOverlay.exe" .
if errorlevel 1 (
    echo [错误] 编译失败，请把上方报错信息发给我。
    pause
    exit /b 1
)

echo.
echo [成功] 已生成 %~dp0CursorOverlay.exe  （单文件绿色版，双击即可运行）
pause
