// 覆盖层窗口：TopMost + Layered + Transparent + NoActivate，跟随光标。
// 渲染方式：UpdateLayeredWindow + 32bpp 预乘 alpha DIB（逐像素 alpha）。
// 相比 color-key 方案，ULW 在 RDP/远程桌面/部分 GPU 采集链路上同样能被
// 正常合成显示，且抗锯齿像素不会被 color-key 误伤。
package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

const overlayClass = "CursorOverlayLayerWin"

// sentinel 是离屏画布的"底色"：绘制完成后扫描像素，等于 sentinel 的
// 置为全透明，其余视为准星像素并预乘 alpha。选一个绝不会被用户选中的
// 颜色（准星可选色只有 8 种，均不等于它）。
// 注意 COLORREF(0x00BBGGRR) 与 DIB 像素(0xAARRGGBB) 字节序相反，
// 填充用 CR 值，扫描比较用 PIX 值。
const (
	sentinelCR  = 0x010203
	sentinelPix = 0x00030201
)

var (
	overlayProcRef uintptr

	// 形状位图缓存：仅当配置相关字段变化时才重建 DIB。
	shapeHbm  syscall.Handle
	shapeHdc  uintptr
	shapeSize int
	shapeSig  string

	// ovShown 记录渲染线程上一次观察到“覆盖层已上屏”的状态。
	ovShown bool
)

func overlayWndProc(hwnd syscall.Handle, msg uint32, wParam, lParam uintptr) (ret uintptr) {
	defer func() {
		if e := recover(); e != nil {
			dumpCrash(e)
			ret = 0
		}
	}()
	switch msg {
	case wmNcHitTest:
		return htTransparent // 鼠标完全穿透
	}
	r, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return r
}

func createOverlay() {
	overlayProcRef = syscall.NewCallback(overlayWndProc)
	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   overlayProcRef,
		HInstance:     0,
		LpszClassName: u16p(overlayClass),
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	exStyle := uintptr(wsExLayered | wsExTransparent | wsExToolWindow | wsExNoActivate)
	hwnd, _, _ := procCreateWindowExW.Call(exStyle,
		uintptr(unsafe.Pointer(u16p(overlayClass))),
		uintptr(unsafe.Pointer(u16p("CursorOverlay"))),
		wsPopup, // 初始不可见，无标题栏
		0, 0, 16, 16,
		0, 0, 0, 0)
	if hwnd == 0 {
		return
	}
	overlayHwnd = syscall.Handle(hwnd)
	// 不再使用 SetLayeredWindowAttributes：ULW 逐像素 alpha 模式自给自足。
}

// configSig 把影响形状外观的配置字段拼成字符串签名（仅形状变化时重建位图）。
func configSig(c *Config) string {
	return fmt.Sprintf("%s|%d|%d|%d|%d|%d|%d|%d|%d",
		c.Mode, c.CrossLen, c.CrossThick, c.CrossAlpha, c.CrossColor,
		c.CircleOuter, c.CircleThick, c.CircleAlpha, c.CircleColor)
}

// buildShape 按当前配置在离屏 DC 画准星并预乘 alpha，返回位图句柄。
// 只在形状签名变化时调用。
func buildShape(c *Config) bool {
	size := int(layoutSize(c))
	if size < 4 {
		size = 4
	}
	bi := BITMAPINFOHEADER{
		BiSize: uint32(unsafe.Sizeof(BITMAPINFOHEADER{})), BiWidth: int32(size),
		BiHeight: -int32(size), BiPlanes: 1, BiBitCount: 32,
	}
	var bits unsafe.Pointer
	hbm, _, _ := procCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), 0,
		uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbm == 0 || bits == nil {
		return false
	}
	hdc, _, _ := procCreateCompatibleDC.Call(0)
	procSelectObject.Call(hdc, hbm)

	// 铺 sentinel 底色
	br, _, _ := procCreateSolidBrush.Call(sentinelCR)
	rc := RECT{0, 0, int32(size), int32(size)}
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), br)
	procDeleteObject.Call(br)

	cx, cy := int32(size/2), int32(size/2)
	if c.Mode == "cross" {
		pen, _, _ := procCreatePen.Call(psSolidLine, uintptr(c.CrossThick), uintptr(c.CrossColor))
		old, _, _ := procSelectObject.Call(hdc, pen)
		nullBr, _, _ := procGetStockObject.Call(nullBrush)
		oldB, _, _ := procSelectObject.Call(hdc, nullBr)
		l := int32(c.CrossLen)
		gap := int32(c.CrossThick/2 + 1)
		procMoveToEx.Call(hdc, uintptr(cx-l-gap), uintptr(cy), 0, 0)
		procLineTo.Call(hdc, uintptr(cx-gap), uintptr(cy))
		procMoveToEx.Call(hdc, uintptr(cx+gap), uintptr(cy), 0, 0)
		procLineTo.Call(hdc, uintptr(cx+l+gap), uintptr(cy))
		procMoveToEx.Call(hdc, uintptr(cx), uintptr(cy-l-gap), 0, 0)
		procLineTo.Call(hdc, uintptr(cx), uintptr(cy-gap))
		procMoveToEx.Call(hdc, uintptr(cx), uintptr(cy+gap), 0, 0)
		procLineTo.Call(hdc, uintptr(cx), uintptr(cy+l+gap))
		procSelectObject.Call(hdc, oldB)
		procSelectObject.Call(hdc, old)
		procDeleteObject.Call(pen)
	} else {
		pen, _, _ := procCreatePen.Call(psSolidLine, uintptr(c.CircleThick), uintptr(c.CircleColor))
		old, _, _ := procSelectObject.Call(hdc, pen)
		nullBr, _, _ := procGetStockObject.Call(nullBrush)
		oldB, _, _ := procSelectObject.Call(hdc, nullBr)
		ri := int32(c.CircleOuter/2) - int32(c.CircleThick/2)
		if ri < 1 {
			ri = 1
		}
		procEllipse.Call(hdc, uintptr(cx-ri), uintptr(cy-ri), uintptr(cx+ri+1), uintptr(cy+ri+1))
		procSelectObject.Call(hdc, oldB)
		procSelectObject.Call(hdc, old)
		procDeleteObject.Call(pen)
	}

	// 像素后处理：sentinel→全透明；其余→预乘 alpha。
	alpha := uint32(c.CrossAlpha)
	if c.Mode == "circle" {
		alpha = uint32(c.CircleAlpha)
	}
	if alpha < 1 {
		alpha = 1
	}
	px := unsafe.Slice((*uint32)(unsafe.Pointer(bits)), size*size)
	for i, v := range px {
		if v == sentinelPix {
			px[i] = 0
			continue
		}
		b := (v & 0xFF) * alpha / 255
		g := ((v >> 8) & 0xFF) * alpha / 255
		r := ((v >> 16) & 0xFF) * alpha / 255
		px[i] = b | g<<8 | r<<16 | alpha<<24
	}

	// 释放旧缓存
	if shapeHbm != 0 {
		procDeleteDC.Call(shapeHdc)
		procDeleteObject.Call(uintptr(shapeHbm))
	}
	shapeHbm, shapeHdc, shapeSize = syscall.Handle(hbm), hdc, size
	return true
}

// pushShape 用 UpdateLayeredWindow 把位图放到以 pt 为中心的位置。
func pushShape(pt POINT, c *Config) {
	if shapeHbm == 0 {
		return
	}
	dst := POINT{pt.X - int32(shapeSize/2), pt.Y - int32(shapeSize/2)}
	sz := SIZE{int32(shapeSize), int32(shapeSize)}
	src := POINT{0, 0}
	blend := BLENDFUNCTION{BlendOp: acSrcOver, AlphaFormat: acSrcAlpha, SourceConstantAlpha: 255}
	screenDC, _, _ := procGetDC.Call(0)
	procUpdateLayeredWin.Call(uintptr(overlayHwnd), screenDC,
		uintptr(unsafe.Pointer(&dst)), uintptr(unsafe.Pointer(&sz)),
		uintptr(shapeHdc), uintptr(unsafe.Pointer(&src)),
		0, uintptr(unsafe.Pointer(&blend)), ulwAlpha)
	procReleaseDC.Call(0, screenDC)
}

// ---------------------------------------------------------------------------
// 可见性管理：只由“启用开关”决定（★ v4：已移除全屏/游戏自动隐藏）
// ---------------------------------------------------------------------------

func applyVisibility() {
	if overlayHwnd == 0 {
		return
	}
	c := cfgCopy()
	want := c.Enabled

	if want != curShown {
		curShown = want
		if want {
			haveLast = false
			lastSize = 0
			procShowWindow.Call(uintptr(overlayHwnd), swShowNA)
		} else {
			procShowWindow.Call(uintptr(overlayHwnd), swHide)
		}
	}
	lastSize = layoutSize(c)
	if want {
		forceRelayout(c)
	}
}

// forceRelayout 由 UI 线程调用：只重置缓存标记，真正的 buildShape/pushShape
// 都留在渲染线程做（GDI 位图缓存不跨线程共享，避免竞态）。
func forceRelayout(c *Config) {
	haveLast = false
	lastSize = layoutSize(c)
}

func layoutSize(c *Config) uintptr {
	if c.Mode == "cross" {
		return uintptr(c.CrossLen*2 + c.CrossThick*2 + 6)
	}
	return uintptr(c.CircleOuter + c.CircleThick + 6)
}

// ---------------------------------------------------------------------------
// 渲染循环（独立 OS 线程）：轮询光标位置，ULW 推送位图
// ---------------------------------------------------------------------------

func renderLoop() {
	defer func() {
		// 先标记“已退出”，再关闭通道：shutdownApp 依据该标记避免
		// close 已关闭的通道（close of closed channel panic）。
		appMu.Lock()
		renderStopped = true
		appMu.Unlock()
		close(renderDone)
	}()
	defer func() {
		if e := recover(); e != nil {
			dumpCrash(e)
		}
	}()
	t := time.NewTicker(4 * time.Millisecond)
	defer t.Stop()
	var ticks uint32
	for {
		select {
		case <-stopRender:
			return
		case <-t.C:
		}
		// 每 ~0.25s 重申一次 TOPMOST：钉钉、Snipaste 这类"总在最前"的
		// 程序激活时会把它们的窗口顶到悬浮层之上且我们无激活权，
		// 不周期性抢回层级就会被永久盖住。
		if ticks%62 == 0 && curShown && overlayHwnd != 0 {
			procSetWindowPos.Call(uintptr(overlayHwnd), hWNDTopMost, 0, 0, 0, 0,
				swpNoMove|swpNoSize|swpNoActivate)
		}
		ticks++
		if overlayHwnd == 0 || !curShown {
			continue
		}
		var pt POINT
		if r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt))); r == 0 {
			continue
		}
		c := snapCfg()
		size := layoutSize(c)
		sig := configSig(c)
		if haveLast && pt == lastCursor && size == lastSize && sig == shapeSig {
			continue
		}
		// 32bpp ULW 位图逐像素 alpha 已经表达“不透明度”，这里不再依赖
		// SetLayeredWindowAttributes。实测把 alpha=1（几乎全透明）写在
		// 像素里时，部分驱动会把整层当作不可见——只要仍然可见就没问题；
		// 关键是保证窗口本身处于 show 状态。
		if sig != shapeSig || shapeHbm == 0 {
			if !buildShape(c) {
				continue
			}
			shapeSig = sig
		}
		lastCursor = pt
		haveLast = true
		lastSize = size
		// ★ 本轮 bug 核心修复：UpdateLayeredWindow 只负责“上屏内容”，
		//   窗口是否可见完全由 ShowWindow 决定。若首次显示（applyVisibility）
		//   因时序问题没生效，这里每个位置变化都补一次 SW_SHOWNA，
		//   保证准星一定真的画在屏幕上，而不是"窗口存在但不可见"。
		if !ovShown {
			if r, _, _ := procIsWindowVisible.Call(uintptr(overlayHwnd)); r == 0 {
				procShowWindow.Call(uintptr(overlayHwnd), swShowNA)
				procSetWindowPos.Call(uintptr(overlayHwnd), hWNDTopMost, 0, 0, 0, 0,
					swpNoMove|swpNoSize|swpNoActivate)
			}
		}
		ovShown = true
		pushShape(pt, c)
	}
}
