// CursorOverlay — Windows 鼠标悬浮准星/圆环辅助工具（单文件 exe，Go + Win32）
//
// 功能：十字准星 / 空心圆环两种模式跟随鼠标；TopMost 置顶、点击穿透、不抢焦点；
// 全局快捷键开关与切换；托盘常驻无任务栏按钮；全屏独占游戏自动隐藏；
// 设置面板滑块实时预览；配置持久化到 %APPDATA%\CursorOverlay\config.json；开机自启。
//
// 编译：CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" （见 build.bat）
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

// ---------------------------------------------------------------------------
// Win32 常量
// ---------------------------------------------------------------------------

const (
	wsPopup         = 0x80000000
	wsVisible       = 0x10000000
	wsExLayered     = 0x00080000
	wsExTransparent = 0x00000020
	wsExToolWindow  = 0x00000080
	wsExNoActivate  = 0x08000000

	lwaColorkey = 0x1
	lwaAlpha    = 0x2
	ulwAlpha    = 0x2 // UpdateLayeredWindow dwFlags：使用 BLENDFUNCTION

	hWNDTopMost = ^uintptr(0) // (HWND)(-1)

	swpNoSize     = 0x0001
	swpNoMove     = 0x0002
	swpNoZorder   = 0x0004
	swpNoActivate = 0x0010
	swpShowWindow = 0x0004 // SWP_SHOWWINDOW == SWP_NOZORDER == 0x0004（同值）

	swHide       = 0
	swShowNA     = 4
	swShow       = 5 // SW_SHOW：激活并显示
	swShowNormal = 1 // SW_SHOWNORMAL：显示+激活+还原，不受前台锁定吞掉可见位

	gwlExStyle    = ^uintptr(20 - 1) // GWL_EXSTYLE = -20
	gwlStyle      = ^uintptr(16 - 1) // GWL_STYLE = -16
	wsExAppWindow = 0x00040000       // 强制在任务栏显示按钮（覆盖 WS_EX_TOOLWINDOW）

	wmNcHitTest      = 0x0084
	htTransparent    = ^uintptr(0) // LRESULT -1
	wmDestroy        = 0x0002
	wmCommand        = 0x0111
	wmDisplayChange  = 0x01E1
	wmRButtonUp      = 0x0205
	wmLButtonDblClk  = 0x0203 // 托盘双击事件（新版 shell 发 WM_CONTEXTMENU=0x7B，两者都处理）
	wmContextMenusel = 0x007B
	wmPaint          = 0x000F
	wmHotKey         = 0x0312

	wmTrayIcon   = 0x0400
	ninSelect    = 0x0400 // NOTIFYICON_VERSION_4：左键/回车选中
	ninKeySelect = 0x0401
	umRefresh    = 0x0401
	wmTimer      = 0x0113
	// umTrayRetry：首轮 NIM_ADD 失败（Explorer 尚未就绪 / 托盘被刷新）时
	// 由消息窗口延时重试，保证托盘图标最终一定出现。
	umTrayRetry    = 0x0405
	umQuit         = 0x0402
	umShowSettings = 0x0403

	nimAdd    = 0
	nimModify = 2
	nimDelete = 4

	nifMessage = 0x1
	nifIcon    = 0x2
	nifTip     = 0x4
	nifState   = 0x10

	nisHidden = 0x1

	mfString    = 0x0000
	mfChecked   = 0x0008
	mfSeparator = 0x0800
	mfGrayed    = 0x0001

	tpmRightButton = 0x0004
	tpmReturnCmd   = 0x0100
	tpmLeftAlign   = 0x0000
	tpmBottomAlign = 0x0020

	wsExTopmost = 0x00000008

	psSolidLine = 0
	nullBrush   = 5

	wsCaption  = 0x00C00000
	wsMaximize = 0x01000000
	wsSysMenu  = 0x00080000
	wsBorder   = 0x00800000
	wsChild    = 0x40000000
	wsTabstop  = 0x00010000
	// EDIT 多行控件样式（★ 新增：自动隐藏名单编辑框）
	esMultiLine    = 0x00000004
	esAutoVScroll  = 0x00000040
	esWantReturn   = 0x00001000
	wsVScroll      = 0x00200000
	bsRadio        = 0x00000009
	bsGroupBox     = 0x00000007 // BS_GROUPBOX：分组卡片边框+标题（曾误名 bsPushBox）
	bsPushButton   = 0x00000020 // BS_PUSHBUTTON：主题化按钮，自带 hover 反馈
	bsAutorelease  = 0x00000001
	bsAutoCheckbox = 0x00000003
	esReadOnly     = 0x00000800
	ssLeft         = 0x00000000 // SS_LEFT=0（曾误写 1=SS_CENTER，与 SS_RIGHT 合并成 SS_ICON→灰框无文字）
	bmSetCheck     = 0x00F1
	bstChecked     = 1
	idcArrow       = 32512
	wmKeyDown      = 0x0100
	wmLButtonUp    = 0x0202
	wmClose        = 0x0010

	smCxScreen = 0
	smCyScreen = 1

	// ★ 新增调色相关：ChooseColorW 参数
	ccFullOpen = 0x00000002 // 打开时展开“定义自定义颜色”区 = ColorDialog FullOpen=true
	ccAnyColor = 0x00000100 // 全光谱颜色网格
	ssCenter   = 0x00000001 // SS_CENTER：文本水平居中

	hkCapturingNone = 0 // 占位：hkCapturing==0 表示没有快捷键输入框在捕获按键

	mnAlt   = 0x0001
	mnCtrl  = 0x0002
	mnShift = 0x0004
	mnWin   = 0x0008

	gwRootOwner = 1
)

// ---------------------------------------------------------------------------
// Win32 API 绑定
// ---------------------------------------------------------------------------

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	shcore   = syscall.NewLazyDLL("shcore.dll")
	// ★ 新增调色相关：系统通用对话框库
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")

	procRegisterClassExW    = user32.NewProc("RegisterClassExW")
	procCreateWindowExW     = user32.NewProc("CreateWindowExW")
	procDefWindowProcW      = user32.NewProc("DefWindowProcW")
	procShowWindow          = user32.NewProc("ShowWindow")
	procIsWindowVisible     = user32.NewProc("IsWindowVisible")
	procDestroyIcon         = user32.NewProc("DestroyIcon")
	procSetTimer            = user32.NewProc("SetTimer")
	procKillTimer           = user32.NewProc("KillTimer")
	procSwitchToThisWin     = user32.NewProc("SwitchToThisWindow")
	procSetWindowPos        = user32.NewProc("SetWindowPos")
	procGetCursorPos        = user32.NewProc("GetCursorPos")
	procGetForegroundWnd    = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadPID  = user32.NewProc("GetWindowThreadProcessId")
	procSetLayeredAttr      = user32.NewProc("SetLayeredWindowAttributes")
	procUpdateLayeredWin    = user32.NewProc("UpdateLayeredWindow")
	procSetDpiCtx           = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetDpiPm            = shcore.NewProc("SetProcessDpiAwareness")
	procSetDpiAware         = user32.NewProc("SetProcessDPIAware")
	procBeginPaint          = user32.NewProc("BeginPaint")
	procEndPaint            = user32.NewProc("EndPaint")
	procGetDC               = user32.NewProc("GetDC")
	procReleaseDC           = user32.NewProc("ReleaseDC")
	procInvalidateRect      = user32.NewProc("InvalidateRect")
	procFillRect            = user32.NewProc("FillRect")
	procCreateSolidBrush    = gdi32.NewProc("CreateSolidBrush")
	procSetBkColor          = gdi32.NewProc("SetBkColor")
	procCreateCompatibleDC  = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC            = gdi32.NewProc("DeleteDC")
	procBitBlt              = gdi32.NewProc("BitBlt")
	procSetDCBrushColor     = gdi32.NewProc("SetDCBrushColor")
	procExtCreateRegion     = gdi32.NewProc("ExtCreateRegion")
	procFillRgn             = gdi32.NewProc("FillRgn")
	procFrameRgn            = gdi32.NewProc("FrameRgn")
	procDeleteObject        = gdi32.NewProc("DeleteObject")
	procCreatePen           = gdi32.NewProc("CreatePen")
	procSelectObject        = gdi32.NewProc("SelectObject")
	procMoveToEx            = gdi32.NewProc("MoveToEx")
	procLineTo              = gdi32.NewProc("LineTo")
	procEllipse             = gdi32.NewProc("Ellipse")
	procGetStockObject      = gdi32.NewProc("GetStockObject")
	procPostQuitMessage     = user32.NewProc("PostQuitMessage")
	procIsDialogMessageW    = user32.NewProc("IsDialogMessageW")
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procMessageBoxTimeoutW  = user32.NewProc("MessageBoxTimeoutW")
	procGetMessageW         = user32.NewProc("GetMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessageW    = user32.NewProc("DispatchMessageW")
	procPostMessageW        = user32.NewProc("PostMessageW")
	procCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	procAppendMenuW         = user32.NewProc("AppendMenuW")
	procTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	procDestroyMenu         = user32.NewProc("DestroyMenu")
	procShellNotifyIconW    = shell32.NewProc("Shell_NotifyIconW")
	procSetForegroundWnd    = user32.NewProc("SetForegroundWindow")
	procDestroyWindow       = user32.NewProc("DestroyWindow")
	procIsWindow            = user32.NewProc("IsWindow")
	procGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	procGetWindowRect       = user32.NewProc("GetWindowRect")
	procGetAncestor         = user32.NewProc("GetAncestor")
	procRegisterHotKey      = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey    = user32.NewProc("UnregisterHotKey")
	procGetKeyNameTextW     = user32.NewProc("GetKeyNameTextW")
	procCreateMutexW        = kernel32.NewProc("CreateMutexW")
	procCreateDIBSection    = gdi32.NewProc("CreateDIBSection")
	procCreateIconIndirect  = user32.NewProc("CreateIconIndirect")

	procMessageBoxW = user32.NewProc("MessageBoxW")
	procLoadCursorW = user32.NewProc("LoadCursorW")
	procFindWindowW = user32.NewProc("FindWindowW")
	procCreateFontW = gdi32.NewProc("CreateFontW")
	procRectangle   = gdi32.NewProc("Rectangle")

	procSendMessageW   = user32.NewProc("SendMessageW")
	procSetFocus       = user32.NewProc("SetFocus")
	procGetFocus       = user32.NewProc("GetFocus")
	procSetWindowTextW = user32.NewProc("SetWindowTextW")

	// ★ 新增调色相关：系统通用调色板 ChooseColorW（comdlg32.dll），
	// 它就是 .NET ColorDialog(FullOpen=true) 的底层 API，纯色块自由拾取+RGB 输入。
	procChooseColor      = comdlg32.NewProc("ChooseColorW")
	procAdjustWindowRect = user32.NewProc("AdjustWindowRect")

	procGetWindowLongW     = user32.NewProc("GetWindowLongW")
	procSetWindowLongW     = user32.NewProc("SetWindowLongW")
	procSetActiveWindow    = user32.NewProc("SetActiveWindow")
	procGetCurrentThreadId = kernel32.NewProc("GetCurrentThreadId")
	procAttachThreadInput  = user32.NewProc("AttachThreadInput")
	// 注意：DetachThreadInput 在 user32.dll 和 kernel32.dll 中都不存在（本机构实测），
	// 强行调用会 panic。attach 的解绑交给进程退出/前台切换由系统兜底，故不再绑定。
)

// bringToTop 强制把窗口带到最前并聚焦。
// SetForegroundWindow 受 Windows 前台锁定策略限制：从托盘回调等场景调用会被静默忽略，
// 表现为“双击/单击托盘图标没反应”。经典解法：先 AttachThreadInput 到当前前台线程，
// 再 ShowWindow(SW_SHOW)+SetWindowPos(TOPMOST)，最后才尝试 SetForegroundWindow。
func bringToTop(hwnd syscall.Handle) {
	if hwnd == 0 {
		return
	}
	fg, _, _ := procGetForegroundWnd.Call()
	var fgTid uintptr
	if fg != 0 {
		fgTid, _, _ = procGetWindowThreadPID.Call(fg, 0) // GetWindowThreadProcessId 返回线程 id
	}
	myTid, _, _ := procGetCurrentThreadId.Call()
	if fg != 0 && fgTid != 0 && fgTid != myTid {
		// AttachThreadInput 让本线程临时获得前台权限；解绑用同函数的 bAttach=FALSE 参数。
		procAttachThreadInput.Call(myTid, fgTid, 1)
		defer procAttachThreadInput.Call(myTid, fgTid, 0)
	}
	procShowWindow.Call(uintptr(hwnd), swShow)
	procSetWindowPos.Call(uintptr(hwnd), hWNDTopMost, 0, 0, 0, 0,
		swpNoSize|swpNoMove) // 不用 SWP_SHOWWINDOW：ShowWindow(SW_SHOW) 已经显示过了，
	// 再带该标志会在窗口已可见时重复触发显示流程（与 shell 前台切换互踩）。
	procSetForegroundWnd.Call(uintptr(hwnd))
	procSetActiveWindow.Call(uintptr(hwnd))
}

func u16p(s string) *uint16 {
	// ★ UTF16PtrFromString 对含 NUL 的串返回 (nil, err)；旧版忽略错误后
	//   SetWindowTextW 收到 NULL → 文本被清空。兜底手工转码，绝不再静默清空。
	p, err := syscall.UTF16PtrFromString(s)
	if err == nil {
		return p
	}
	u := append(syscall.StringToUTF16(s), 0)
	return &u[0]
}

// u16pKeep 与 u16p 相同，但把底层数组存入全局切片防止 GC 在跨线程
// 同步消息（SetWindowTextW）期间回收——仅用于诊断验证。
var u16Keep []uint16

func u16pKeep(s string) *uint16 {
	u := syscall.StringToUTF16(s)
	u16Keep = u
	return &u16Keep[0]
}

type POINT struct{ X, Y int32 }
type SIZE struct{ CX, CY int32 }
type RECT struct{ Left, Top, Right, Bottom int32 }

// BLENDFUNCTION：UpdateLayeredWindow 的逐像素 alpha 混合描述。
type BLENDFUNCTION struct {
	BlendOp             uint8
	BlendFlags          uint8
	SourceConstantAlpha uint8
	AlphaFormat         uint8
}

const (
	acSrcOver  = 0x00 // BlendOp
	acSrcAlpha = 0x01 // AlphaFormat：32bpp DIB 的 alpha 通道有效
)

type MSG struct {
	Hwnd    syscall.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}
type WNDCLASSEXW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     syscall.Handle
	HIcon         syscall.Handle
	HCursor       syscall.Handle
	HbrBackground syscall.Handle
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       syscall.Handle
}
type PAINTSTRUCT struct {
	Hdc         syscall.Handle
	Erase       int32
	RcUpdate    RECT
	Restore     int32
	IncUpdate   int32
	RgbReserved [32]byte
}
type NOTIFYICONDATAW struct {
	CbSize      uint32
	HWnd        syscall.Handle
	Uid         uint32
	UFlags      uint32
	UVersion    uint32
	HIcon       syscall.Handle
	SzTip       [128]uint16
	DwState     uint32
	DwStateMask uint32
	SzInfo      [256]uint16
	UVersion2   uint32
	BalloonTO   uint32
	SzInfoTitle [64]uint16
	DwInfoFlags uint32
	GuidItem    [16]byte
	BalloonIcon uint32
}
type BITMAPINFOHEADER struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}
type ICONINFO struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  syscall.Handle
	HbmColor syscall.Handle
}

// initDPI 声明进程 DPI 感知。多屏且各屏缩放比例不同时（例如笔记本 150% +
// 外接竖屏 100%），未声明的进程坐标会被虚拟化，悬浮层将被放到偏离光标的
// 位置甚至另一个屏幕上——表现为"完全看不到准星"。
func initDPI() {
	if procSetDpiCtx.Find() == nil { // Win10 1703+
		if r, _, _ := procSetDpiCtx.Call(^uintptr(3)); r != 0 { // PER_MONITOR_AWARE_V2(-4)
			return
		}
	}
	if procSetDpiPm.Find() == nil { // Win8.1+
		if r, _, _ := procSetDpiPm.Call(2); r == 0 { // PROCESS_PER_MONITOR_DPI_AWARE，S_OK=0
			return
		}
	}
	procSetDpiAware.Call() // 兜底：系统 DPI 感知
}

func sysInt(idx int32) int32 {
	r, _, _ := procGetSystemMetrics.Call(uintptr(idx))
	return int32(r)
}

// ---------------------------------------------------------------------------
// 配置
// ---------------------------------------------------------------------------

type Config struct {
	Mode    string `json:"mode"` // "cross" | "circle"
	Enabled bool   `json:"enabled"`

	CrossLen   int `json:"cross_len"`   // 每臂长度 px
	CrossThick int `json:"cross_thick"` // 线宽 px
	CrossAlpha int `json:"cross_alpha"` // 0-255
	CrossColor int `json:"cross_color"` // 0xRRGGBB

	CircleOuter int `json:"circle_outer"` // 外径 px
	CircleThick int `json:"circle_thick"` // 环宽 px
	CircleAlpha int `json:"circle_alpha"` // 0-255
	CircleColor int `json:"circle_color"` // 0xRRGGBB

	Autostart    bool   `json:"autostart"`
	ToggleHotkey string `json:"toggle_hotkey"`
	SwitchHotkey string `json:"switch_hotkey"`
}

func defaultConfig() *Config {
	return &Config{
		Mode:     "cross",
		Enabled:  true,
		CrossLen: 12, CrossThick: 2, CrossAlpha: 220, CrossColor: 0x00FF00,
		CircleOuter: 40, CircleThick: 3, CircleAlpha: 200, CircleColor: 0x00FF00,
		ToggleHotkey: "ctrl+alt+c",
		SwitchHotkey: "ctrl+alt+x",
	}
}

func configDir() string {
	base := os.Getenv("APPDATA")
	if base == "" {
		base, _ = os.UserHomeDir()
	}
	return filepath.Join(base, "CursorOverlay")
}

func loadConfig() *Config {
	cfg := defaultConfig()
	b, err := os.ReadFile(filepath.Join(configDir(), "config.json"))
	if err != nil {
		return cfg
	}
	b = decodeJSONBytes(b)
	_ = json.Unmarshal(b, cfg)
	normalize(cfg)
	return cfg
}

// decodeJSONBytes 兼容 PowerShell 写出的 UTF-16LE(BOM)/UTF-8(BOM) JSON：
// 老版本直接用 Set-Content 写配置会产生这两种编码，Go 的 json 只吃 UTF-8，
// 解析失败会被静默忽略导致设置丢失。这里统一转码。
func decodeJSONBytes(b []byte) []byte {
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE { // UTF-16LE BOM
		u := make([]uint16, 0, len(b)/2)
		for i := 2; i+1 < len(b); i += 2 {
			u = append(u, uint16(b[i])|uint16(b[i+1])<<8)
		}
		return []byte(string(utf16.Decode(u)))
	}
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF { // UTF-8 BOM
		return b[3:]
	}
	return b
}

func normalize(c *Config) {
	clamp(&c.CrossLen, 2, 40)
	clamp(&c.CrossThick, 1, 12)
	clamp(&c.CrossAlpha, 0, 255)
	clamp(&c.CircleOuter, 8, 200)
	if c.CircleOuter >= 4 {
		clamp(&c.CircleThick, 1, c.CircleOuter/2)
	} else {
		clamp(&c.CircleThick, 1, 4)
	}
	clamp(&c.CircleAlpha, 0, 255)
	if c.Mode != "cross" && c.Mode != "circle" {
		c.Mode = "cross"
	}
	if c.ToggleHotkey == "" {
		c.ToggleHotkey = "ctrl+alt+c"
	}
	if c.SwitchHotkey == "" {
		c.SwitchHotkey = "ctrl+alt+x"
	}
}

func clamp(v *int, lo, hi int) {
	if *v < lo {
		*v = lo
	} else if *v > hi {
		*v = hi
	}
}

func (c *Config) save() error {
	dir := configDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	tmp := filepath.Join(dir, "config.json.tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, "config.json"))
}

// ---------------------------------------------------------------------------
// 应用状态
// ---------------------------------------------------------------------------

var (
	appMu      sync.Mutex
	appCfg     = defaultConfig()
	renderSnap atomic.Value // *Config

	msgHwnd      syscall.Handle
	overlayHwnd  syscall.Handle
	settingsHwnd syscall.Handle
	trayIcon     syscall.Handle

	lastCursor POINT
	haveLast   bool
	curShown   bool
	lastSize   uintptr

	stopRender chan struct{}
	renderDone chan struct{}

	// 退出流程与渲染循环的生命周期护栏。
	// shutdownOnce：只允许走一次退出流程（历史上重复点“退出程序”会
	// close 已关闭的 channel 直接 panic，界面卡在不可用状态）。
	// renderStopped：渲染线程已正常退出；通道可能已关闭，不能再 close。
	shutdownOnce  sync.Once
	renderStopped bool
	trayIconOwned bool // trayIcon 是否为 CreateIconIndirect 创建（需 DestroyIcon）

	// 主消息循环是否已进入 GetMessage（用于判断 UI 线程是否被模态对话框占用）。
	loopReady atomic.Bool

	// 托盘图标重试计数与定时器 id（NIM_ADD 失败时按 500ms 间隔重试）。
	trayRetries    int
	trayRetryTimer = uintptr(1)

	toggleRegistered        bool
	switchRegistered        bool
	hkToggleMod, hkToggleVk uint32
	hkSwitchMod, hkSwitchVk uint32

	colorSwatches = []int{0x00FF00, 0xFFFF00, 0x00FFFF, 0xFFFFFF, 0xFF4040, 0xFFA500, 0x4080FF, 0xC060FF}

	bgColor uintptr = 0x010101 // color-key 背景（近黑）；线条不建议用纯黑
)

func cfgCopy() *Config {
	appMu.Lock()
	defer appMu.Unlock()
	cp := *appCfg
	return &cp
}

func updateCfg(mut func(*Config)) {
	appMu.Lock()
	mut(appCfg)
	cp := *appCfg
	appMu.Unlock()
	normalize(&cp)
	renderSnap.Store(&cp)
	go cp.save()
	postMsg(umRefresh, 0, 0)
}

func postMsg(msg uint32, w, l uintptr) {
	if msgHwnd != 0 {
		procPostMessageW.Call(uintptr(msgHwnd), uintptr(msg), w, l)
	}
}

// ---------------------------------------------------------------------------
// 开机自启（HKCU Run 键，reg.exe，无需管理员权限）
// ---------------------------------------------------------------------------

func runKeyPath() string { return `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` }

func setAutostart(enable bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	hide := &syscall.SysProcAttr{HideWindow: true}
	if enable {
		cmd := exec.Command("reg", "add", runKeyPath(), "/v", "CursorOverlay", "/t", "REG_SZ", "/d", `"`+exe+`"`, "/f")
		cmd.SysProcAttr = hide
		return cmd.Run()
	}
	cmd := exec.Command("reg", "delete", runKeyPath(), "/v", "CursorOverlay", "/f")
	cmd.SysProcAttr = hide
	err = cmd.Run()
	if err != nil && strings.Contains(err.Error(), "find") {
		return nil // 值本就不存在，视为成功
	}
	return err
}

func queryAutostart() bool {
	cmd := exec.Command("reg", "query", runKeyPath(), "/v", "CursorOverlay")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	return err == nil && len(out) > 0
}

// ---------------------------------------------------------------------------
// 全局快捷键解析与注册
// ---------------------------------------------------------------------------

var vkByName = map[string]uint32{
	"a": 'A', "b": 'B', "c": 'C', "d": 'D', "e": 'E', "f": 'F', "g": 'G', "h": 'H',
	"i": 'I', "j": 'J', "k": 'K', "l": 'L', "m": 'M', "n": 'N', "o": 'O', "p": 'P',
	"q": 'Q', "r": 'R', "s": 'S', "t": 'T', "u": 'U', "v": 'V', "w": 'W', "x": 'X',
	"y": 'Y', "z": 'Z',
	"0": '0', "1": '1', "2": '2', "3": '3', "4": '4', "5": '5', "6": '6', "7": '7', "8": '8', "9": '9',
	"space": 0x20, "enter": 0x0D, "tab": 0x09, "esc": 0x1B, "backspace": 0x08,
	"insert": 0x2D, "delete": 0x2E, "home": 0x24, "end": 0x23, "pageup": 0x21, "pagedown": 0x22,
	"left": 0x25, "up": 0x26, "right": 0x27, "down": 0x28,
}

func parseHotkey(s string) (mod, vk uint32, ok bool) {
	for _, part := range strings.Split(strings.ToLower(strings.TrimSpace(s)), "+") {
		part = strings.TrimSpace(part)
		switch part {
		case "ctrl", "control":
			mod |= mnCtrl
			continue
		case "alt":
			mod |= mnAlt
			continue
		case "shift":
			mod |= mnShift
			continue
		case "win", "windows", "super":
			mod |= mnWin
			continue
		}
		var n int
		if _, err := fmt.Sscanf(part, "f%d", &n); err == nil && n >= 1 && n <= 24 {
			vk = uint32(0x6F + n) // VK_F1 = 0x70
			continue
		}
		if v, found := vkByName[part]; found {
			vk = v
			continue
		}
		return 0, 0, false
	}
	if vk == 0 || mod == 0 {
		return 0, 0, false
	}
	return mod, vk, true
}

func formatHotkey(mod, vk uint32) string {
	var parts []string
	if mod&mnCtrl != 0 {
		parts = append(parts, "Ctrl")
	}
	if mod&mnAlt != 0 {
		parts = append(parts, "Alt")
	}
	if mod&mnShift != 0 {
		parts = append(parts, "Shift")
	}
	if mod&mnWin != 0 {
		parts = append(parts, "Win")
	}
	parts = append(parts, keyName(vk))
	return strings.Join(parts, "+")
}

func keyName(vk uint32) string {
	buf := make([]uint16, 64)
	procGetKeyNameTextW.Call(uintptr(vk<<16), uintptr(unsafe.Pointer(&buf[0])), 64)
	name := syscall.UTF16ToString(buf)
	if name == "" {
		name = fmt.Sprintf("VK%X", vk)
	}
	return name
}

func registerHotkeys() {
	cfg := cfgCopy()
	procUnregisterHotKey.Call(uintptr(msgHwnd), 1)
	procUnregisterHotKey.Call(uintptr(msgHwnd), 2)
	toggleRegistered = false
	switchRegistered = false

	if m, v, ok := parseHotkey(cfg.ToggleHotkey); ok {
		if r, _, _ := procRegisterHotKey.Call(uintptr(msgHwnd), 1, uintptr(m), uintptr(v)); r != 0 {
			hkToggleMod, hkToggleVk = m, v
			toggleRegistered = true
		}
	}
	if m, v, ok := parseHotkey(cfg.SwitchHotkey); ok {
		if r, _, _ := procRegisterHotKey.Call(uintptr(msgHwnd), 2, uintptr(m), uintptr(v)); r != 0 {
			hkSwitchMod, hkSwitchVk = m, v
			switchRegistered = true
		}
	}
}

// hotkeyFallbacks 依次尝试的备用开/关热键（默认组合被其他程序占用时）。
var hotkeyFallbacks = []string{"ctrl+alt+q", "ctrl+alt+w", "ctrl+alt+e", "ctrl+alt+m"}

// ensureHotkeys 在启动时调用：若任一热键注册失败，自动改用备用组合并持久化。
// 返回需要提示给用户的消息（无问题则 ""）。
func ensureHotkeys() string {
	registerHotkeys()
	var notes []string
	if !toggleRegistered {
		n := tryFallbackHotkey(1, func(c *Config) *string { return &c.ToggleHotkey }, "开/关悬浮")
		if n != "" {
			notes = append(notes, n)
		}
	}
	if !switchRegistered {
		n := tryFallbackHotkey(2, func(c *Config) *string { return &c.SwitchHotkey }, "切换模式")
		if n != "" {
			notes = append(notes, n)
		}
	}
	return strings.Join(notes, "\n")
}

func tryFallbackHotkey(id uintptr, field func(*Config) *string, label string) string {
	old := cfgCopy().ToggleHotkey
	if id == 2 {
		old = cfgCopy().SwitchHotkey
	}
	for _, alt := range hotkeyFallbacks {
		m, v, ok := parseHotkey(alt)
		if !ok || strings.EqualFold(alt, old) {
			continue
		}
		procUnregisterHotKey.Call(uintptr(msgHwnd), id)
		r, _, _ := procRegisterHotKey.Call(uintptr(msgHwnd), id, uintptr(m), uintptr(v))
		if r == 0 {
			continue
		}
		if id == 1 {
			hkToggleMod, hkToggleVk, toggleRegistered = m, v, true
		} else {
			hkSwitchMod, hkSwitchVk, switchRegistered = m, v, true
		}
		a := alt
		updateCfg(func(c *Config) { *field(c) = a })
		return fmt.Sprintf("%s的热键 %s 已被其他程序占用，已自动改为 %s。", label, old, alt)
	}
	return fmt.Sprintf("%s的热键 %s 注册失败且所有备用组合也被占用，可在设置面板里手动改一个空闲组合。", label, old)
}

// ---------------------------------------------------------------------------
// 托盘图标（运行时绘制 32×32 绿色圆环）
// ---------------------------------------------------------------------------

func makeTrayIcon() syscall.Handle {
	const sz = 32
	bi := BITMAPINFOHEADER{
		BiSize: uint32(unsafe.Sizeof(BITMAPINFOHEADER{})), BiWidth: sz, BiHeight: -sz,
		BiPlanes: 1, BiBitCount: 32,
	}
	var colorBits unsafe.Pointer
	hbmColor, _, _ := procCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), 0,
		uintptr(unsafe.Pointer(&colorBits)), 0, 0)
	if hbmColor == 0 {
		return 0
	}
	biMask := bi
	biMask.BiHeight = sz
	var maskBits unsafe.Pointer
	hbmMask, _, _ := procCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&biMask)), 0,
		uintptr(unsafe.Pointer(&maskBits)), 0, 0)
	if hbmMask == 0 {
		procDeleteObject.Call(hbmColor)
		return 0
	}
	pix := unsafe.Slice((*uint32)(colorBits), sz*sz)
	mp := unsafe.Slice((*uint32)(maskBits), sz*sz)
	cx, cy := float64(sz)/2, float64(sz)/2
	for y := 0; y < sz; y++ {
		for x := 0; x < sz; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			r2 := dx*dx + dy*dy
			ro := float64(cx - 2)
			ri := ro - 3.5
			if r2 <= ro*ro && r2 >= ri*ri {
				pix[y*sz+x] = 0xFF00FF00 // BGRA 小端: B=0,G=255,R=0,A=255 → 亮绿
				mp[y*sz+x] = 0
			} else {
				pix[y*sz+x] = 0
				mp[y*sz+x] = 0xFFFFFFFF
			}
		}
	}
	ii := ICONINFO{FIcon: 0, XHotspot: sz / 2, YHotspot: sz / 2,
		HbmMask: syscall.Handle(hbmMask), HbmColor: syscall.Handle(hbmColor)}
	hicon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	procDeleteObject.Call(hbmColor)
	procDeleteObject.Call(hbmMask)
	if hicon != 0 {
		// 记住图标对象：图标存在 → 在 Explorer 重启（或托盘未就绪）时
		// 可以自动重新加回通知区域；退出时统一销毁避免句柄泄漏。
		trayIconOwned = true
		return syscall.Handle(hicon)
	}
	// CreateIconIndirect 失败时的兜底：用系统内置图标，
	// 保证“托盘图标一定存在”（本轮 bug：图标句柄为 0 → 托盘一片空白）。
	cur, _, _ := procLoadCursorW.Call(0, idcArrow)
	trayIconOwned = false
	return syscall.Handle(cur)
}

// ---------------------------------------------------------------------------
// 消息窗口（托盘 + 热键宿主，不可见、不在任务栏）
// ---------------------------------------------------------------------------

const msgWindowClass = "CursorOverlayMsgWin"

var msgProcRef uintptr

func msgWndProc(hwnd syscall.Handle, msg uint32, wParam, lParam uintptr) (ret uintptr) {
	defer func() {
		if e := recover(); e != nil {
			dumpCrash(e)
			ret = 0
		}
	}()
	switch msg {
	case wmHotKey:
		switch wParam {
		case 1:
			updateCfg(func(c *Config) { c.Enabled = !c.Enabled })
		case 2:
			updateCfg(func(c *Config) {
				if c.Mode == "cross" {
					c.Mode = "circle"
				} else {
					c.Mode = "cross"
				}
			})
		}
		return 0
	case umRefresh:
		applyVisibility()
		if settingsHwnd != 0 {
			syncSettingsControls()
		}
		return 0
	case umQuit:
		shutdownApp()
		return 0
	case umTrayRetry:
		// 托盘图标重试：图标句柄无效先重建，再尝试 NIM_ADD。
		// 成功即止；失败则继续走 umRefresh 之外的定向重试（最多数十次）。
		if trayIcon == 0 {
			trayIcon = makeTrayIcon()
		}
		nid := trayNID(nifMessage | nifIcon | nifTip)
		if r, _, _ := procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid))); r == 0 {
			trayRetries++
			if trayRetries < 60 { // ~30 秒内每 500ms 重试一次
				procSetTimer.Call(uintptr(hwnd), trayRetryTimer, 500, 0)
			}
		}
		return 0
	case wmTimer:
		if wParam == trayRetryTimer {
			procKillTimer.Call(uintptr(hwnd), trayRetryTimer)
			postMsg(umTrayRetry, 0, 0)
		}
		return 0
	case umShowSettings:
		showSettings()
		return 0
	case wmTrayIcon:
		// Win11 shell 可能按 NOTIFYICON_VERSION_4 打包：lParam 的 LOWORD 才是事件码，
		// HIWORD 携带图标 uID。必须只比较 LOWORD，否则真实点击永远匹配不上。
		ev := uint32(lParam) & 0xFFFF
		switch ev {
		case wmLButtonUp, wmLButtonDblClk, ninSelect, ninKeySelect:
			// 在托盘回调(由 shell 模态循环转发)里同步 ShowWindow/SetForeground 会与
			// shell 互锁导致本进程挂起被系统判死。改为投递给主线程消息循环处理。
			postMsg(umShowSettings, 0, 0)
		case wmRButtonUp, wmContextMenusel:
			showTrayMenu()
		default:
			if lParam == 0 { // 某些 shell 直接投递 NIN_SELECT 且 lParam=0
				postMsg(umShowSettings, 0, 0)
			}
		}
		return 0
	case wmDisplayChange:
		applyVisibility() // 分辨率变化 = 进入/退出独占全屏的典型信号
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return r
}

func showTrayMenu() {
	const (
		idToggle = 1
		idMode   = 2
		idSet    = 3
		idQuit   = 4
	)
	menu, _, _ := procCreatePopupMenu.Call()
	c := cfgCopy()
	add := func(id uintptr, text string, checked bool) {
		flags := uintptr(mfString)
		if checked {
			flags |= mfChecked
		}
		procAppendMenuW.Call(menu, flags, id, uintptr(unsafe.Pointer(u16p(text))))
	}
	add(idToggle, "启用悬浮层\t"+formatHotkey(hkToggleMod, hkToggleVk), c.Enabled)
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	label := "切换到 圆圈模式"
	if c.Mode == "circle" {
		label = "切换到 十字模式"
	}
	add(idMode, label+"\t"+formatHotkey(hkSwitchMod, hkSwitchVk), false)
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	add(idSet, "设置…", false)
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	add(idQuit, "退出", false)

	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	// Win10/11 shell 在 TrackPopupMenu 期间转发托盘右键导致菜单立刻消失。
	// 经典解法：临时给消息窗口设 WS_EX_TOPMOST，并加 TPM_LEFTALIGN|TPM_BOTTOMALIGN。
	r, _, _ := procGetWindowLongW.Call(uintptr(msgHwnd), gwlExStyle)
	procSetWindowLongW.Call(uintptr(msgHwnd), gwlExStyle, r|uintptr(wsExTopmost))
	cmd, _, _ := procTrackPopupMenu.Call(menu,
		tpmRightButton|tpmReturnCmd|tpmLeftAlign|tpmBottomAlign,
		uintptr(pt.X), uintptr(pt.Y), 0, uintptr(msgHwnd), 0)
	procSetWindowLongW.Call(uintptr(msgHwnd), gwlExStyle, r) // 恢复
	procDestroyMenu.Call(menu)
	switch cmd {
	case idToggle:
		updateCfg(func(cc *Config) { cc.Enabled = !cc.Enabled })
	case idMode:
		updateCfg(func(cc *Config) {
			if cc.Mode == "cross" {
				cc.Mode = "circle"
			} else {
				cc.Mode = "cross"
			}
		})
	case idSet:
		showSettings()
	case idQuit:
		shutdownApp()
	}
}

func shutdownApp() {
	// ★ 幂等：重复点击“退出程序”/托盘菜单退出时不能重复 close 通道，
	//   否则 panic: close of closed channel（本轮 bug 的崩溃记录）。
	first := false
	shutdownOnce.Do(func() { first = true })
	if !first {
		return
	}
	appMu.Lock()
	stopped := renderStopped
	appMu.Unlock()
	if !stopped && stopRender != nil {
		close(stopRender)
		select {
		case <-renderDone:
		case <-time.After(500 * time.Millisecond):
		}
	}
	nid := trayNID(nifState | nifMessage)
	nid.DwState = nisHidden
	nid.DwStateMask = nisHidden
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
	del := trayNID(nifMessage)
	procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&del)))
	if trayIcon != 0 && trayIconOwned {
		procDestroyIcon.Call(uintptr(trayIcon))
		trayIcon = 0
	}
	if settingsHwnd != 0 {
		procDestroyWindow.Call(uintptr(settingsHwnd))
		settingsHwnd = 0
	}
	if overlayHwnd != 0 {
		procDestroyWindow.Call(uintptr(overlayHwnd))
		overlayHwnd = 0
	}
	// ★ 消息窗口必须一并销毁：它只被 DestroyWindow 才会真正消失，
	//   否则进程退出后仍会残留一个不可见窗口（任务管理器可见进程未退出）。
	if msgHwnd != 0 {
		procDestroyWindow.Call(uintptr(msgHwnd))
		msgHwnd = 0
	}
	procPostQuitMessage.Call(0)
}

func trayNID(flags uint32) NOTIFYICONDATAW {
	nid := NOTIFYICONDATAW{
		CbSize: uint32(unsafe.Sizeof(NOTIFYICONDATAW{})),
		HWnd:   msgHwnd,
		Uid:    1,
		UFlags: flags,
		HIcon:  trayIcon,
		// UVersion 与 uCallbackMessage 在 Windows 结构里是同一个偏移的 union：
		// NIF_MESSAGE 置位时该字段被读作回调消息号。曾漏设（=0），Explorer 把点击
		// 事件发成 WM_NULL，托盘永远收不到——这就是"点托盘没反应"的总根因。
		UVersion: uint32(wmTrayIcon),
	}
	copyUTF16(nid.SzTip[:], "CursorOverlay\n左键：设置　右键：菜单")
	return nid
}

func copyUTF16(dst []uint16, s string) {
	u, _ := syscall.UTF16FromString(s)
	copy(dst, u)
}
