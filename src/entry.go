// 程序入口：单实例、消息循环、托盘初始化。
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"syscall"
	"time"
	"unsafe"
)

func main() {
	runtime.LockOSThread() // UI 线程

	// DPI 感知（多屏/高分屏关键）：不声明时 Windows 会对进程做坐标虚拟化，
	// 在缩放比例不同的外接显示器上，悬浮层会被放到偏离光标的位置。
	initDPI()

	// 单实例互斥量
	handle, _, e := procCreateMutexW.Call(0, 1, uintptr(unsafe.Pointer(u16p(`Local\CursorOverlay_SingleInstance`))))
	if handle != 0 && e == syscall.ERROR_ALREADY_EXISTS {
		// 已有实例在运行：通知它打开设置面板，而不是无声退出。
		h, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(u16p(msgWindowClass))), 0)
		if h != 0 {
			procPostMessageW.Call(h, umShowSettings, 0, 0)
		}
		os.Exit(0)
	}
	defer syscall.CloseHandle(syscall.Handle(handle))

	// 加载配置
	cfg := loadConfig()
	appMu.Lock()
	appCfg = cfg
	appMu.Unlock()
	renderSnap.Store(cfg)

	stopRender = make(chan struct{})
	renderDone = make(chan struct{})

	// 消息窗口（隐藏，承载托盘图标与全局热键）
	msgProcRef = syscall.NewCallback(msgWndProc)
	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   msgProcRef,
		LpszClassName: u16p(msgWindowClass),
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	hwnd, _, err := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16p(msgWindowClass))),
		uintptr(unsafe.Pointer(u16p("CursorOverlay"))), 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if hwnd == 0 {
		fatal("创建消息窗口失败", err)
	}
	msgHwnd = syscall.Handle(hwnd)

	// 托盘图标（必须在 UI 线程创建/添加：Shell_NotifyIcon 要求调用线程
	// 拥有传入窗口，且后续 add/modify/delete 必须同线程）
	trayIcon = makeTrayIcon()
	nid := trayNID(nifMessage | nifIcon | nifTip)
	if r, _, _ := procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid))); r == 0 {
		// 首次添加可能因 Explorer 尚未就绪而失败：稍后由消息循环里的
		// 定时复查（umTrayRetry）重新添加，避免"图标从来就没出现过"。
		postMsg(umTrayRetry, 0, 0)
	}

	// 覆盖层
	createOverlay()

	// 快捷键（默认组合被占用时自动改用备用组合并提示）
	// ★ 提示框不在 UI 线程弹：模态 MessageBox 会阻塞整条消息循环，
	//   期间托盘点击、热键、退出按钮全部失灵（表现为程序“像死了一样”）。
	//   改由独立 goroutine + 超时自动关闭的 MessageBoxTimeoutW 提示。
	if note := ensureHotkeys(); note != "" {
		go func() {
			time.Sleep(1500 * time.Millisecond) // 等托盘/窗口就绪再弹窗
			procMessageBoxTimeoutW.Call(uintptr(msgHwnd), uintptr(unsafe.Pointer(u16p(note))),
				uintptr(unsafe.Pointer(u16p("CursorOverlay 热键提示"))), 0x40|0x10|0x10000, 0, 8000)
		}()
	}

	// 渲染线程（独立锁定 OS 线程，避免占用 UI 线程）
	go func() {
		runtime.LockOSThread()
		renderLoop()
	}()

	// 开机自启状态同步（若 exe 被移动过，修正注册表启动项）
	if cfg.Autostart && !queryAutostart() {
		setAutostart(true)
	}

	applyVisibility()

	// 消息循环
	var msg MSG
	for {
		func() {
			defer func() {
				if e := recover(); e != nil {
					dumpCrash(e)
					os.Exit(3)
				}
			}()
			loopReady.Store(false)
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(r) <= 0 {
				// GetMessage 返回 0 表示收到 WM_QUIT：直接结束消息循环，
				// 回到 main 退出进程（不能把 0 当成可忽略值继续 TakeMessage，
				// 否则会出现"窗口全没了但进程还活着"）。
				os.Exit(0)
			}
			loopReady.Store(true)
			// ★ 设置面板是普通窗口而不是对话框类，但子控件（按钮/编辑框）
			//   的 Tab 键、回车、Esc 仍需要对话框消息处理；把聚焦控件交给
			//   IsDialogMessageW，顺便保证键盘录入热键时焦点行为稳定。
			r2, _, _ := procIsDialogMessageW.Call(uintptr(settingsHwnd), uintptr(unsafe.Pointer(&msg)))
			if settingsHwnd != 0 && r2 != 0 {
				return
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}()
	}
}

// dumpCrash 把 panic 写进 %APPDATA%\CursorOverlay\crash.log，便于排查。
func dumpCrash(e any) {
	dir := configDir()
	_ = os.MkdirAll(dir, 0o755)
	stack := debug.Stack()
	f, err := os.OpenFile(filepath.Join(dir, "crash.log"),
		os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err == nil {
		fmt.Fprintf(f, "\n==== %s panic: %v ====\n%s\n",
			time.Now().Format("2006-01-02 15:04:05"), e, stack)
		f.Close()
	}
}

func fatal(title string, err error) {
	msg := title
	if err != nil {
		msg += "：" + err.Error()
	}
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(u16p(msg))),
		uintptr(unsafe.Pointer(u16p("CursorOverlay"))), 0x10)
	os.Exit(1)
}
