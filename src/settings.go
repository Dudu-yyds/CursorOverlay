// 璁剧疆闈㈡澘锛氱函 Win32 鎺т欢锛圫TATIC/EDIT/BUTTON锛夛紝鑷粯婊戝潡锛屽疄鏃堕瑙堛€?
// 鈽?v2 UI 鏀圭増锛氬垎缁勫崱鐗囧竷灞€ + 瑙嗚鏍峰紡锛坈omctl32 v6锛? 鑷畾涔夎皟鑹诧紙ChooseColorW锛?
//
//	鍗?.NET ColorDialog 鐨勫簳灞傜郴缁熷璇濇锛夈€傚噯鏄熺粯鍒?鐑敭/鑷惎/娓告垙妫€娴嬩唬鐮侀浂鏀瑰姩銆?
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// ---------------------------------------------------------------------------
// 鎺т欢 ID
// ---------------------------------------------------------------------------

const (
	idModeCross  = 101
	idModeCircle = 102
	idChkEnable  = 103
	idChkAuto    = 104
	idBtnQuit    = 106

	idSlLen    = 201 // cross: 鑷傞暱
	idSlThick  = 202 // cross: 绮楃粏
	idSlAlpha  = 203 // cross: 涓嶉€忔槑搴?
	idValLen   = 204
	idValThick = 205
	idValAlpha = 206

	idSlOuter   = 211 // circle: 澶栧緞
	idSlRing    = 212 // circle: 鐜
	idSlCAlpha  = 213 // circle: 涓嶉€忔槑搴?
	idValOuter  = 214
	idValRing   = 215
	idValCAlpha = 216

	idColorBase = 300 // 300..307 鑹插潡鎸夐挳
	idLblColor  = 310

	idHkToggle = 401
	idHkSwitch = 402
	idLblHkTip = 403

	sliderTrackH = 8
	sliderThumbR = 7
)

// 婊戝潡鍑犱綍缂撳瓨锛坕d 鈫?rect銆乵in/max/step锛?
type sliderGeom struct {
	rc   RECT
	min  int
	max  int
	step int
}

var (
	settingsProcRef uintptr
	fontUI          syscall.Handle
	sliders         = map[int32]*sliderGeom{}
	panelMode       = "cross"
	captureHwnd     syscall.Handle
	hkCapturing     int32
	lastEdit        = map[int32]string{}
	timerID         uintptr
	dragSlider      int32 // 姝ｅ湪鎷栧姩鐨勬粦鍧?id锛?=鏃狅級
)

// ---------------------------------------------------------------------------
// 闈㈡澘甯冨眬甯搁噺 鈥斺€?鈽?v2锛氫簲澶у垎缁勫崱鐗?
// ---------------------------------------------------------------------------

const (
	panelW = 494 // 客户区宽（外层窗口尺寸由 AdjustWindowRect 换算）
	panelH = 640 // 客户区高（外层 ≈679，1080 屏可完整显示）
	margin = 8   // 卡片外边距（卡片 x=8, w=panelW-16）

	// ★ v2 版式：坐标一律按“客户区”书写；createSettingsWindow 用
	//   AdjustWindowRect(panelW,panelH) 换算外层尺寸，两处不再矛盾。
	cardModeY  = 8
	cardModeH  = 62
	cardParamY = 78
	cardParamH = 150
	cardColorY = 236
	cardColorH = 92
	cardHkY    = 336
	cardHkH    = 96
	cardOptY   = 440
	cardOptH   = 112
	quitY      = 580

	rowH   = 24
	rowGap = 14 // 滑块行间距（行距 = rowH+rowGap = 38）
	labelW = 72
	valueW = 64

	swatchSize = 26
	swatchGap  = 6
	ctlX       = margin + 22 // 卡片内控件统一起点

	hkRowW = 132 // 蹇嵎閿緭鍏ユ瀹藉害
)

// paramRowY 绗?row 琛屾粦鍧楅《閮?y锛坆uildSliders/rebuild/getSliderRect 鍏辩敤鍚屼竴鏁板锛夈€?
func paramRowY(row int) int { return cardParamY + 30 + row*(rowH+rowGap) }

// ---------------------------------------------------------------------------
// 鈽?鏂板璋冭壊鐩稿叧锛欳HOOSECOLORW锛堢郴缁熻皟鑹叉澘锛夆€斺€?涓?commctrl.h 甯冨眬涓€鑷达紙x64 鑷姩瀵归綈锛?
// ---------------------------------------------------------------------------

// 字段顺序严格按 Windows SDK CHOOSECOLORW 声明（x64 自然对齐后偏移：
// cbSize=0 hwnd=8 inst=16 rgb=24 lCustColors=32 flags=40 lCustData=48
// lpfnHook=56 lpTemplateName=64，总大小 72）。顺序错位会让系统读到野指针。
type chooseColorW struct {
	LStructSize    uint32
	_pad0          uint32
	HwndOwner      syscall.Handle
	HInstance      uintptr
	RgbResult      uint32
	_pad1          uint32
	LpCustColors   *uint32
	Flags          uint32
	_pad2          uint32
	LCustData      uintptr
	LpfnHook       uintptr
	LpTemplateName *uint16
}

// 鑷畾涔夎壊缂撳瓨锛氬璇濇鈥滆嚜瀹氫箟棰滆壊鈥濇牸璺ㄥ娆℃墦寮€淇濈暀銆?
var customPalette = [16]uint32{
	0x00FFFFFF, 0x00C0C0C0, 0x00000000, 0x00FFB600,
	0x001947D4, 0x0066B2FF, 0x000000FF, 0x00008000,
	0x0000FFFF, 0x00FF00FF, 0x00C08000, 0x0099CCFF,
	0x00804000, 0x00004080, 0x00800080, 0x00808000,
}

// windowAlive 鍒ゆ柇缂撳瓨鐨勭獥鍙ｅ彞鏌勬槸鍚︿粛鐒舵湁鏁堛€俉M_CLOSE 鍙殣钘忛潰鏉匡紝
// 浣嗘墭鐩橀€€鍑?寮傚父璺緞鍙兘閿€姣佸畠鈥斺€斿彞鏌勫け鏁堝悗蹇呴』閲嶅缓锛堝巻鍙蹭簨鏁咃級銆?
func windowAlive(h syscall.Handle) bool {
	if h == 0 {
		return false
	}
	r, _, _ := procIsWindow.Call(uintptr(h))
	return r != 0
}

// ---------------------------------------------------------------------------
// 鈽?鏂板锛氳瑙夋牱寮忥紙comctl32 v6锛夎繍琛屾椂婵€娲?
// Go 缂栬瘧鐨勫崟 exe 鏃犳硶鍐呭祵 manifest 璧勬簮锛岃繖閲岀敤 CreateActCtxW 浠庝复鏃舵竻鍗曟枃浠?
// 婵€娲?Common-Controls 6.0 涓婁笅鏂?鈫?鍒嗙粍妗?鍗曢€?澶嶉€?鎸夐挳鑾峰緱鐜颁唬涓婚澶栬锛?
// 鎸夐挳鑷甫 hover 楂樹寒锛堥渶姹?3 鐨勯€€鍑烘寜閽弽棣堬級銆傜函 API锛屾棤绗笁鏂逛緷璧栥€?
// 婵€娲绘槸鈥滄寜绾跨▼鈥濈殑锛氬繀椤诲湪鍒涘缓闈㈡澘鎺т欢鐨勫悓涓€绾跨▼涓婂厛琛屾縺娲汇€?
// ---------------------------------------------------------------------------

// 鍙０鏄?comctl6 渚濊禆锛汥PI 鎰熺煡浠嶇敱鍏ュ彛鐨?SetProcessDpiAwarenessContext 璐熻矗
// 锛堟竻鍗曢噷閲嶅澹版槑 dpiAware 浼氫笌杩愯鏃惰缃墦鏋讹紝鏁呯渷鐣ワ級銆?
const comctlManifest = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
<dependency><dependentAssembly>
<assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0" processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/>
</dependentAssembly></dependency>
</assembly>`

type actCtxW struct {
	CbSize    uint32
	DwFlags   uint32
	LpSource  *uint16
	WProcArch uint16
	WLangId   uint16
	_pad0     uint32
	LpAsmDir  *uint16
	LpResName *uint16
	LpAppName *uint16
	HModule   uintptr
}

var (
	procCreateActCtx   = kernel32.NewProc("CreateActCtxW")
	procActivateActCtx = kernel32.NewProc("ActivateActCtx")
	visualStylesOK     bool
)

func enableVisualStyles() {
	if visualStylesOK {
		return
	}
	path := filepath.Join(os.TempDir(), "CursorOverlay.manifest")
	if err := os.WriteFile(path, []byte(comctlManifest), 0o600); err != nil {
		return
	}
	ctx := actCtxW{CbSize: uint32(unsafe.Sizeof(actCtxW{})), LpSource: u16p(path)}
	h, _, _ := procCreateActCtx.Call(uintptr(unsafe.Pointer(&ctx)))
	if h == 0 || h == ^uintptr(0) {
		return
	}
	var cookie uintptr
	if r, _, _ := procActivateActCtx.Call(h, uintptr(unsafe.Pointer(&cookie))); r == 0 {
		return
	}
	visualStylesOK = true
}

func createSettingsWindow() {
	enableVisualStyles() // 鈽?蹇呴』鍏堜簬涓€鍒囨帶浠跺垱寤?
	if settingsProcRef == 0 {
		settingsProcRef = syscall.NewCallback(settingsWndProc)
	}
	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   settingsProcRef,
		HInstance:     0,
		HCursor:       loadArrow(),
		LpszClassName: u16p("CursorOverlaySettingsWin"),
	}
	// RegisterClassEx 閲嶅娉ㄥ唽鍚屼竴绫诲悕浼氬け璐ワ紝浣嗙被鍦ㄨ繘绋嬪唴浠嶆湁鏁堬紝鏃犻渶澶勭悊銆?
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	if fontUI == 0 {
		fontUI = mkFont()
	}

	// 鈽?v2锛歱anelW/H 鐜板湪鏄鎴峰尯灏哄鈥斺€旀寜鏍囬鏍?杈规鍙嶇畻澶栨锛?
	// 淇濊瘉浜斿ぇ鍗＄墖涓庡簳閮ㄦ寜閽畬鏁村彲瑙侊紙鏃х増鐩存帴褰撳妗嗙敤锛屽鎴峰尯琚帇缂╋級銆?
	style := uintptr(wsCaption | wsSysMenu | wsBorder)
	exstyle := uintptr(wsExToolWindow | wsExAppWindow) // AppWindow 瑕嗙洊 ToolWindow锛氶潰鏉块渶瑕佸湪浠诲姟鏍忔湁鎸夐挳
	want := RECT{0, 0, panelW, panelH}
	procAdjustWindowRect.Call(uintptr(unsafe.Pointer(&want)), style, 0)
	ow := int(want.Right - want.Left)
	oh := int(want.Bottom - want.Top)

	sw := sysInt(smCxScreen)
	sh := sysInt(smCyScreen)
	x := (int(sw) - ow) / 2
	if x < 0 {
		x = 0
	}
	// ★ 面板变高后（780 客户区 + 边框 ≈ 819）在小屏上会超出屏幕底部，
	//   底部按钮点不到。这里按工作区高度夹紧：放不下就贴顶，保证整窗可见。
	workH := int(sh) - 40 // 留出任务栏
	if oh > workH {
		workH = oh // 屏幕比窗口还矮时只能原样（内容本身需要这个高度）
	}
	y := (workH - oh) / 3
	if y < 0 {
		y = 0
	}
	if y+oh > int(sh) {
		y = int(sh) - oh
		if y < 0 {
			y = 0
		}
	}
	hwnd, _, _ := procCreateWindowExW.Call(exstyle,
		uintptr(unsafe.Pointer(u16p("CursorOverlaySettingsWin"))),
		uintptr(unsafe.Pointer(u16p("CursorOverlay 设置"))),
		style, uintptr(x), uintptr(y), uintptr(ow), uintptr(oh),
		0, 0, 0, 0)
	if hwnd == 0 {
		return
	}
	settingsHwnd = syscall.Handle(hwnd)
	buildControls()
	procShowWindow.Call(hwnd, swShowNA)
}

func loadArrow() syscall.Handle {
	r, _, _ := procLoadCursorW.Call(0, uintptr(idcArrow))
	return syscall.Handle(r)
}

func mustRect(id int32) RECT {
	rc, _ := getSliderRect(id)
	return rc
}

func mkFont() syscall.Handle { return mkFontNamed(400) } // FW_NORMAL

// mkFontNamed ★ v2 新增：按指定字重创建微软雅黑（700=FW_BOLD，卡片标题用）。
func mkFontNamed(weight int) syscall.Handle {
	const fontHeight = uintptr(^uint(14))
	r, _, _ := procCreateFontW.Call(
		fontHeight, 0, 0, 0, uintptr(weight), 0, 0, 0,
		uintptr(GB2312CHARSET /*134*/),
		uintptr(OUT_DEFAULT_PRECIS),
		uintptr(CLIP_DEFAULT_PRECIS),
		uintptr(DEFAULT_QUALITY),
		uintptr(DEFAULT_PITCH|FF_SWISS),
		uintptr(unsafe.Pointer(u16p("Microsoft YaHei UI"))))
	return syscall.Handle(r)
}

const (
	GB2312CHARSET       = 134
	OUT_DEFAULT_PRECIS  = 0
	CLIP_DEFAULT_PRECIS = 0
	DEFAULT_QUALITY     = 1
	DEFAULT_PITCH       = 1
	FF_SWISS            = 0x20
	wsExDlgModal        = 0x00000040
	swRestore           = 9
	dtCenter            = 0x00000001
	dtVcenter           = 0x00000010
	colorBtnFace        = 2
	colorWindowText     = 1
	colorWindow         = 5
	wmEraseBkgnd        = 0x0014
	wmLButtonDown       = 0x0201
	wmMouseMove         = 0x0200
	wmSetFocus          = 0x0007
	wmKillFocus         = 0x0008
	wmChar              = 0x0102
	wmGetText           = 0x000D
	wmGetTextLength     = 0x000E
	wmSetText           = 0x000C
	wmNcDestroy         = 0x0082
	bnClicked           = 0
	enChange            = 768
)

const (
	enSetFocus  = 0x0100
	enKillFocus = 0x0200
	enUpdate    = 0x0400
)

// ★ v2 修复：快捷键输入框（EDIT 子控件）拿到焦点后，按键消息只会发给
//   输入框本身，永远不会进入面板 WM_KEYDOWN —— 旧版“点击输入框再按组合键”
//   的真实键盘路径其实从未生效（此前测试都是直接向面板 PostMessage 才通过）。
//   解决：EN_SETFOCUS 时把焦点立即移回面板窗口，按键直接由面板 WM_KEYDOWN
//   捕获（见 settingsWndProc）；输入框只作显示，不参与按键处理。

// ★ v2 快捷键录入实现（新增代码就在此处 + handleCommand/wmKeyDown 分支）：
// 点击只读输入框 → EN_SETFOCUS → 焦点移回面板本体（见 settingsWndProc 的
// wmCommand 分支），真实按键由面板 WM_KEYDOWN 捕获并解析为组合键；
// 输入框仅作为显示载体，不参与按键处理，避免 EDIT 控件吞键。

func lParamHwnd(l uintptr) syscall.Handle { return syscall.Handle(l) }

func addCtl(parent syscall.Handle, class string, text string, style uintptr, x, y, w, hh int, id int32) syscall.Handle {
	hwnd, _, _ := procCreateWindowExW.Call(0,
		uintptr(unsafe.Pointer(u16p(class))),
		uintptr(unsafe.Pointer(u16p(text))),
		wsChild|wsVisible|style,
		uintptr(x), uintptr(y), uintptr(w), uintptr(hh),
		uintptr(parent), uintptr(id), 0, 0)
	h := syscall.Handle(hwnd)
	if fontUI != 0 {
		procSendMessageW.Call(hwnd, wmSetFont, uintptr(fontUI), 1)
	}
	return h
}

const wmSetFont = 0x0030

// addGroup 鐢讳竴寮犲垎缁勫崱鐗囷紙BS_GROUPBOX 涓婚杈规+鏍囬锛夈€傚繀椤诲厛浜庡崱鍐呮帶浠跺垱寤猴紝
// 淇濊瘉鍚庡垱寤虹殑瀛愭帶浠?Z 搴忓湪鍗＄墖涔嬩笂銆?
// ★ v2 自绘卡片样式常量（COLORREF = 0x00BBGGRR）。
const (
	panelBG    = 0x00EEEDEB // 面板底色：暖浅灰（RGB 235,237,238→BGR）
	cardFace   = 0x00FFFFFF // 卡片面：白
	cardBorder = 0x00D5DBE0 // 卡片描边：浅灰蓝
	cardText   = 0x00404040 // 卡片标题文字
)

// 卡片标题字体：微软雅黑加粗，创建一次全局缓存（createSettingsWindow 里初始化）。
var fontCardTitle syscall.Handle

func mkFontBold() syscall.Handle {
	if fontCardTitle != 0 {
		return fontCardTitle
	}
	fontCardTitle = mkFontNamed(700)
	return fontCardTitle
}

// drawPanelCards WM_PAINT 专用：圆角白底卡片 + 粗体标题。
// 零子控件（见上方 panelCard 注释），不影响任何点击命中。
// ★ 坐标规则：GDI 的 Rectangle/RoundRect 右下角是【开区间】（不含右/下边线），
//
//	而 RECT.Right/Bottom 是开区间坐标——若把 rc.Right 直接传给 RoundRect，
//	右边线与下边线会各缺失 1 像素（v20-v27 诊断：色块边框三边可见、内部被
//	抹白，正是因为 Rectangle 的闭开区间与 FillRect 的 RECT 开区间不一致）。
//	因此这里传 Right+1 / Bottom+1，让描边完整闭合。
func drawPanelCards(hdc uintptr) {
	f := mkFontBold()
	oldF, _, _ := procSelectObject.Call(hdc, uintptr(f))
	oldBk, _, _ := procSetBkMode.Call(hdc, transparent)
	for _, cd := range panelCards() {
		// 圆角白卡：填充白色 + 浅灰蓝描边（RoundRect 一次完成）。
		fb, _, _ := procCreateSolidBrush.Call(cardFace)
		oldB, _, _ := procSelectObject.Call(hdc, fb)
		pb, _, _ := procCreatePen.Call(psSolidLine, 1, cardBorder)
		oldP, _, _ := procSelectObject.Call(hdc, pb)
		procRoundRect.Call(hdc,
			uintptr(cd.rc.Left), uintptr(cd.rc.Top),
			uintptr(cd.rc.Right+1), uintptr(cd.rc.Bottom+1), 16, 16)
		procSelectObject.Call(hdc, oldB)
		procSelectObject.Call(hdc, oldP)
		procDeleteObject.Call(fb)
		procDeleteObject.Call(pb)
		// 标题文字
		procSetTextColor.Call(hdc, cardText)
		u, _ := syscall.UTF16FromString(cd.title)
		procTextOutW.Call(hdc, uintptr(cd.rc.Left+14), uintptr(cd.rc.Top+8),
			uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1))
	}
	procSetBkMode.Call(hdc, oldBk)
	procSelectObject.Call(hdc, oldF)
}

// panelCard 描述一张自绘分组卡片（位置 + 标题）。
// ★ v2 改版说明：分组卡片【不用 BS_GROUPBOX 子控件】——BUTTON 子窗口会挡住
// 父窗口的滑块/色块点击（历史验证：滑块在卡片区域完全点不动），改为 WM_PAINT
// 自绘圆角白卡 + 标题文字，零子窗口、零遮挡。
type panelCard struct {
	rc    RECT
	title string
}

func panelCards() []panelCard {
	cw := int32(panelW - 2*margin)
	return []panelCard{
		{RECT{margin, cardModeY, margin + cw, cardModeY + cardModeH}, "显示模式"},
		{RECT{margin, cardParamY, margin + cw, cardParamY + cardParamH}, "参数调节（拖动滑块实时生效）"},
		{RECT{margin, cardColorY, margin + cw, cardColorY + cardColorH}, "颜色选择"},
		{RECT{margin, cardHkY, margin + cw, cardHkY + cardHkH}, "快捷键设置"},
		{RECT{margin, cardOptY, margin + cw, cardOptY + cardOptH}, "功能选项"},
	}
}

func buildControls() {
	p := syscall.Handle(settingsHwnd)

	// ★ v2：五大分组卡片全部由 WM_PAINT 自绘（drawPanelCards），此处只创建交互控件。
	// 卡片1 显示模式
	addCtl(p, "BUTTON", "十字准星", bsRadio|wsTabstop, ctlX, cardModeY+32, 130, 24, idModeCross)
	addCtl(p, "BUTTON", "空心圆环", bsRadio|wsTabstop, ctlX+170, cardModeY+32, 130, 24, idModeCircle)

	// 卡片2 参数调节（滑块行由 buildSliders 按 paramRowY 布局）
	buildSliders(0)

	// 卡片3 颜色选择：预设色块 + 自定义颜色预览块均无子控件，
	//   由 WM_PAINT（drawColorSwatches）自绘 + WM_LBUTTONDOWN 数学命中。
	//   （本机历史证明：带背景色的子控件会把父窗口绘制抹掉，见 buildSliders 注释）
	// 卡片3 颜色选择：预设色块 + 自定义颜色预览块均无子控件，由 WM_PAINT 自绘。

	// 卡片4 快捷键设置（输入框捕获逻辑未动）
	// 两个输入框并排排布，说明文字后续可加。
	addCtl(p, "STATIC", "开/关:", ssLeft, ctlX, cardHkY+70, 52, 20, 0)
	addCtl(p, "EDIT", "", wsBorder|wsTabstop, ctlX+56, cardHkY+66, hkRowW, 24, idHkToggle)
	addCtl(p, "STATIC", "切模式:", ssLeft, ctlX+56+hkRowW+22, cardHkY+70, 52, 20, 0)
	addCtl(p, "EDIT", "", wsBorder|wsTabstop, ctlX+56+hkRowW+22+56, cardHkY+66, hkRowW, 24, idHkSwitch)

	// 鈽?鍗＄墖 5锛氬姛鑳介€夐」
	// 卡片5 功能选项
	addCtl(p, "BUTTON", "启用悬浮层", bsAutoCheckbox|wsTabstop, ctlX, cardOptY+30, 200, 26, idChkEnable)
	addCtl(p, "BUTTON", "开机自动启动", bsAutoCheckbox|wsTabstop, ctlX+230, cardOptY+30, 200, 26, idChkAuto)
	// ★ v4：已移除「全屏游戏时自动隐藏」与自动隐藏名单，显示与否只由快捷键/托盘切换。

	// 搴曢儴閫€鍑烘寜閽細鈽?BS_PUSHBUTTON + 瑙嗚鏍峰紡 鈫?涓婚鍖栧瑙備笌 hover 楂樹寒鍙嶉
	addCtl(p, "BUTTON", "退出程序", bsPushButton|wsTabstop, panelW-margin-116, quitY, 116, 28, idBtnQuit)
	addCtl(p, "STATIC", "设置自动保存 · 面板关闭即隐藏到托盘", ssLeft, ctlX, quitY+5, 300, 18, 0)
}

// buildSliders 渚濇嵁褰撳墠妯″紡鍒涘缓涓夎婊戝潡銆傗槄 v112 鏍瑰洜淇锛氳建閬撲笉鍐嶅垱寤?
// 瀛愭帶浠垛€斺€斿甫鑳屾櫙鐨勮建閬撳瓙绐楀彛 Z 搴忕洊鍦ㄧ埗绐楀彛 WM_PAINT 涔嬩笂锛屾妸鐖剁粯鍒剁殑鑹插潡
// 鏁村潡鎶规垚鐏扮櫧锛坴20-v111 鍏ㄩ儴鐜拌薄鐢辨瑙ｉ噴锛夈€傝建閬撶敱 drawSlider 鑷粯銆?
// 鈽?v2锛氳鍧愭爣缁熶竴鍙栬嚜 paramRowY(row)锛宻tartY 鍙傛暟搴熷純锛堜紶 0锛夈€?

func buildSliders(startY int) {
	c := cfgCopy()
	panelMode = c.Mode
	for row, s := range sliderSpecs(c.Mode) {
		y := paramRowY(row)
		addCtl(settingsHwnd, "STATIC", s.label, ssLeft, ctlX, y+2, labelW, 18, 0)
		// 鏁板€兼爣绛撅細SS_RIGHT 鍙冲榻愬埌鍚屼竴 x 鍒楋紝px/% 鏁撮綈
		addCtl(settingsHwnd, "STATIC", s.fmt(s.get(c)), ssRight|ssNoBk,
			panelW-margin-14-valueW, y+2, valueW, 18, s.valueID)
		sliders[s.id] = &sliderGeom{min: s.min, max: s.max, step: s.step}
	}
	_ = startY
	paintAllSliders()
}

const ssNoBk = 0x00000080

const ssRight = 0x00000002

type sliderSpecDef struct {
	id, valueID int32
	label       string
	min, max    int
	step        int
	get         func(*Config) int
	set         func(*Config, int)
	fmt         func(int) string
}

func sliderSpecs(mode string) []sliderSpecDef {
	if mode == "cross" {
		return []sliderSpecDef{
			{idSlLen, idValLen, "臂长", 2, 40, 1,
				func(c *Config) int { return c.CrossLen }, func(c *Config, v int) { c.CrossLen = v },
				func(v int) string { return fmt.Sprintf("%d px", v) }},
			{idSlThick, idValThick, "粗细", 1, 12, 1,
				func(c *Config) int { return c.CrossThick }, func(c *Config, v int) { c.CrossThick = v },
				func(v int) string { return fmt.Sprintf("%d px", v) }},
			{idSlAlpha, idValAlpha, "不透明度", 5, 255, 1,
				func(c *Config) int { return c.CrossAlpha }, func(c *Config, v int) { c.CrossAlpha = v },
				func(v int) string { return fmt.Sprintf("%d%%", v*100/255) }},
		}
	}
	return []sliderSpecDef{
		{idSlOuter, idValOuter, "外径", 8, 200, 1,
			func(c *Config) int { return c.CircleOuter }, func(c *Config, v int) { c.CircleOuter = v },
			func(v int) string { return fmt.Sprintf("%d px", v) }},
		{idSlRing, idValRing, "环宽", 1, 100, 1,
			func(c *Config) int { return c.CircleThick }, func(c *Config, v int) { c.CircleThick = v },
			func(v int) string { return fmt.Sprintf("%d px", v) }},
		{idSlCAlpha, idValCAlpha, "不透明度", 5, 255, 1,
			func(c *Config) int { return c.CircleAlpha }, func(c *Config, v int) { c.CircleAlpha = v },
			func(v int) string { return fmt.Sprintf("%d%%", v*100/255) }},
	}
}

// specByID 杩斿洖婊戝潡 id 瀵瑰簲鐨勮瀹氫箟銆傗槄 鎸夋帶浠?id 鍙嶆帹妯″紡锛坢odeForId锛夛紝
// 涓嶄緷璧?panelMode 鐨勮祴鍊兼椂鏈猴紙鍘嗗彶浜嬫晠锛氶噸寤哄畬鎴愬墠鐐瑰嚮琚悶锛夈€?
func specByID(id int32) *sliderSpecDef {
	for _, s := range sliderSpecs(modeForId(id)) {
		if s.id == id {
			cp := s
			return &cp
		}
	}
	return nil
}

// modeForId 鐢辨帶浠?id 鍙嶆帹鎵€灞炴ā寮忥細id 鏈韩宸插敮涓€纭畾妯″紡锛屾棤闇€鍏ㄥ眬鎬併€?
func modeForId(id int32) string {
	switch id {
	case idSlOuter, idSlRing, idSlCAlpha, idValOuter, idValRing, idValCAlpha:
		return "circle"
	}
	return "cross"
}

// ---------------------------------------------------------------------------
// 婊戝潡缁樺埗
// ---------------------------------------------------------------------------

func paintAllSliders() {
	if settingsHwnd != 0 && windowAlive(settingsHwnd) {
		procInvalidateRect.Call(uintptr(settingsHwnd), 0, 1)
	}
}

func invalidateCtl(id int32) {
	if settingsHwnd == 0 {
		return
	}
	h := directChildByID(settingsHwnd, id)
	if h != 0 {
		procInvalidateRect.Call(uintptr(h), 0, 1)
	}
	procInvalidateRect.Call(uintptr(settingsHwnd), 0, 1)
}

func getSliderRect(id int32) (RECT, bool) {
	// 绾竷灞€鏁板锛氳鍙峰喅瀹氫腑绾?y锛屽懡涓甫姣旇建閬撲笂涓嬪悇瀹?6px銆?
	row := -1
	switch id {
	case idSlLen, idSlOuter:
		row = 0
	case idSlThick, idSlRing:
		row = 1
	case idSlAlpha, idSlCAlpha:
		row = 2
	}
	if row < 0 {
		return RECT{}, false
	}
	mid := int32(paramRowY(row) + rowH/2)
	rc := RECT{
		Left:   int32(ctlX + labelW + 10),
		Top:    mid - sliderTrackH/2 - 6,
		Right:  int32(panelW - margin - 14 - valueW - 16),
		Bottom: mid + sliderTrackH/2 + 6,
	}
	return rc, true
}

// sliderIDForValue：数值文本 STATIC 的控件 id → 其所在行的滑块 id。
// 数值框与轨道右端重叠，点住数值也应能拖动滑块。
func sliderIDForValue(cid int32) int32 {
	switch cid {
	case idValLen:
		return idSlLen
	case idValThick:
		return idSlThick
	case idValAlpha:
		return idSlAlpha
	case idValOuter:
		return idSlOuter
	case idValRing:
		return idSlRing
	case idValCAlpha:
		return idSlCAlpha
	}
	return 0
}

func drawSlider(hdc uintptr, id int32) {
	spec := specByID(id)
	if spec == nil {
		return
	}
	g := sliders[id]
	if g == nil {
		g = &sliderGeom{min: spec.min, max: spec.max, step: spec.step}
	}
	rc, ok := getSliderRect(id)
	if !ok {
		return
	}
	c := cfgCopy()
	v := spec.get(c)

	// tr = 杞ㄩ亾鐭╁舰鏈韩锛坓etSliderRect 鏄斁澶ц繃鐨勫懡涓甫锛岃繖閲屾敹鍥?6px锛?
	tr := RECT{rc.Left, rc.Top + 6, rc.Right, rc.Bottom - 6}
	// 鈽?v2 閰嶈壊锛氭祬鐏拌建閬?+ 绯荤粺钃濊繘搴︼紝椋庢牸璐磋繎鐜颁唬鍘熺敓鎺т欢
	bgBr, _, _ := procCreateSolidBrush.Call(0x00E4E4E4)
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&tr)), bgBr)
	procDeleteObject.Call(bgBr)

	// 宸插～鍏呴儴鍒?
	frac := float64(v-g.min) / float64(g.max-g.min)
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	filled := RECT{tr.Left, tr.Top, tr.Left + int32(float64(tr.Right-tr.Left)*frac), tr.Bottom}
	fgBr, _, _ := procCreateSolidBrush.Call(accentColor) // BGR: 绯荤粺钃?#0078D4
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&filled)), fgBr)
	procDeleteObject.Call(fgBr)

	// 娓告爣锛氱櫧搴曞渾 + 钃濊壊鎻忚竟锛坔over/鎷栧姩鏃惰建閬撳€煎嵆鏃惰窡闅忥級
	tx := tr.Left + int32(float64(tr.Right-tr.Left)*frac)
	thumb := RECT{tx - sliderThumbR, (tr.Top+tr.Bottom)/2 - sliderThumbR, tx + sliderThumbR, (tr.Top+tr.Bottom)/2 + sliderThumbR}
	thBr, _, _ := procCreateSolidBrush.Call(0x00FFFFFF)
	thPen, _, _ := procCreatePen.Call(psSolidLine, 2, accentColor)
	oldP, _, _ := procSelectObject.Call(hdc, thPen)
	oldB, _, _ := procSelectObject.Call(hdc, thBr)
	procEllipse.Call(hdc, uintptr(thumb.Left), uintptr(thumb.Top), uintptr(thumb.Right), uintptr(thumb.Bottom))
	procSelectObject.Call(hdc, oldB)
	procSelectObject.Call(hdc, oldP)
	procDeleteObject.Call(thPen)
	procDeleteObject.Call(thBr)
}

// accentColor锛欳OLORREF 褰㈠紡锛?x00BBGGRR锛夌殑绯荤粺钃?RGB(0,120,212)銆?
const accentColor = 0x00D47800

// ---------------------------------------------------------------------------
// 璁剧疆绐楀彛杩囩▼
// ---------------------------------------------------------------------------

func settingsWndProc(hwnd syscall.Handle, msg uint32, wParam, lParam uintptr) (ret uintptr) {
	defer func() {
		if e := recover(); e != nil {
			dumpCrash(e)
			ret = 0
		}
	}()
	switch msg {
	case wmEraseBkgnd:
		var rc RECT
		procGetClientRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))
		br, _, _ := procCreateSolidBrush.Call(panelBG) // ★ v2 底色：浅暖灰
		procFillRect.Call(wParam, uintptr(unsafe.Pointer(&rc)), br)
		procDeleteObject.Call(br)
		return 1
	case wmPaint:
		var ps PAINTSTRUCT
		hdc, _, _ := procBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
		// ★ v2：五大分组卡片由父窗口自绘（白底圆角+标题），
		//   不建 BS_GROUPBOX 子窗口——子控件会吞掉其区域内的鼠标点击。
		drawPanelCards(hdc)
		for id := range sliders {
			drawSlider(hdc, id)
		}
		drawColorSwatches(hdc)
		procEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmDrawItem:
		// 鏈満浠庢湭鏀跺埌 WM_DRAWITEM锛堝巻鍙插け璐ヨ褰曡 buildControls 娉ㄩ噴锛夛紱鑹插潡鐜扮敱鐖剁獥鍙?
		// WM_PAINT 缁樺埗锛屾鍒嗘敮浠呬綔鍏煎淇濈暀銆?
		if lParam != 0 {
			var dis DRAWITEMSTRUCT
			dis = *(*DRAWITEMSTRUCT)(unsafe.Pointer(&lParam))
			if int32(dis.CtlID) >= idColorBase && int32(dis.CtlID) < idColorBase+int32(len(colorSwatches)) {
				drawSwatchItem(&dis)
				return 1
			}
		}
		return 0
	case wmLButtonDown:
		pt := POINT{int32(int16(lParam & 0xFFFF)), int32(int16((lParam >> 16) & 0xFFFF))}
		id := hitSlider(pt)
		if id != 0 {
			dragSlider = id
			captureHwnd = hwnd
			procSetCapture.Call(uintptr(hwnd))
			applySliderFromPoint(id, pt)
			return 0
		}
		// 杞ㄩ亾鏄嚜缁樺尯鍩燂紝浣嗘爣绛?鏁板€兼 STATIC 浠嶄細鍚冩帀钀藉湪鍏朵笂鐨勭偣鍑?
		//   锛圵indowFromPoint 鍛戒腑瀛愮獥鍙?鈫?娑堟伅涓嶆姇閫掔粰闈㈡澘杩囩▼锛夈€?
		//   鍏堝鍛戒腑鐨勫瓙绐楀彛鍋氬揩鎹烽敭/鑹插潡鍒ゆ柇锛屽叾浣欒浆鍥炲瓙鎺т欢銆?
		h := childAtPoint(hwnd, pt)
		if h != 0 && h != syscall.Handle(hwnd) {
			if cid := ctlID(h); cid == idHkToggle || cid == idHkSwitch {
				// 蹇嵎閿崟鑾锋€佸垏鎹㈠湪 WM_COMMAND EN_SETFOCUS 閲屽畬鎴愶紱
				//   杩欓噷鎶婄偣鍑诲師鏍蜂氦缁?Edit锛岃瀹冭幏寰楃劍鐐广€?
				r, _, _ := procSendMessageW.Call(uintptr(h), wmLButtonDown, wParam, lParam)
				return r
			}
			if i := hitSwatch(pt.X, pt.Y); i >= 0 {
				applySwatchClick(i)
				return 0
			}
			if hitCustomSwatch(pt.X, pt.Y) { // 鈽?鏂板璋冭壊锛氳嚜瀹氫箟棰滆壊棰勮鍧?
				openColorDialog()
				return 0
			}
			if classIsStatic(h) {
				// ★ v2 修复：STATIC 标签/数值框横跨轨道（数值框右对齐正好压在
				//   轨道右端上），落在其矩形范围内的点击必须改走滑块拖动逻辑，
				//   不能只按 id 判断（旧版导致轨道右半段点击全部失效）。
				s := hitSlider(pt)
				if s == 0 {
					s = sliderIDForValue(ctlID(h))
				}
				if s != 0 {
					dragSlider = s
					captureHwnd = hwnd
					procSetCapture.Call(uintptr(hwnd))
					// ★ v2：STATIC 占住轨道时，pt 是客户区坐标但落在子控件内；
					//   仍按面板坐标换算即可（子控件与轨道同坐标空间）。
					applySliderFromPoint(s, pt)
					return 0
				}
				r, _, _ := procSendMessageW.Call(uintptr(h), wmLButtonDown, wParam, lParam)
				return r
			}
			// 鈽?鍛戒腑 BS_GROUPBOX 鍗＄墖锛圔UTTON 绫汇€佹棤 id锛夛細鐖惰嚜缁樺尯鍩熻鍗＄墖
			//   瀛愮獥鍙ｇ洊浣忕殑鍧愭爣锛堣壊鍧楄銆佹粦鍧楄闂撮殭锛夆€斺€旂洿鎺ユ寜鐖跺潗鏍囧懡涓€?
			if cid := ctlID(h); cid == 0 && classIsButton(h) {
				if i := hitSwatch(pt.X, pt.Y); i >= 0 {
					applySwatchClick(i)
					return 0
				}
				if hitCustomSwatch(pt.X, pt.Y) {
					openColorDialog()
					return 0
				}
			}
		}
		if i := hitSwatch(pt.X, pt.Y); i >= 0 {
			applySwatchClick(i)
			return 0
		}
		if hitCustomSwatch(pt.X, pt.Y) { // 鈽?鏂板璋冭壊
			openColorDialog()
			return 0
		}
		r, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
		return r
	case wmMouseMove:
		if dragSlider != 0 {
			var cp POINT
			procGetCursorPos.Call(uintptr(unsafe.Pointer(&cp)))
			pt := screenToClientPt(hwnd, cp)
			applySliderFromPoint(dragSlider, pt)
			return 0
		}
	case wmLButtonUp:
		if dragSlider != 0 {
			var cp POINT
			procGetCursorPos.Call(uintptr(unsafe.Pointer(&cp)))
			pt := screenToClientPt(hwnd, cp)
			id := dragSlider
			dragSlider = 0
			procReleaseCapture.Call()
			applySliderFromPoint(id, pt)
			return 0
		}
	case wmCommand:
		cid := int32(wParam & 0xFFFF)
		nfy := uint16(wParam >> 16)
		// EN_* 閫氱煡鐮佺湡瀹炲€硷細EN_SETFOCUS=256 / EN_KILLFOCUS=512（历史事故：曾按 0..4 匹配）
		if (cid == idHkToggle || cid == idHkSwitch) && nfy == enSetFocus {
			hkCapturing = cid
			setEditText(cid, "请按下快捷键…")
			// ★ v2 关键：把键盘焦点从只读编辑框移回面板窗口本身。
			// 编辑框会吞掉/重定向 WM_KEYDOWN（子类化转发在部分系统上不稳定），
			// 焦点回到面板后，下面的 wmKeyDown 捕获分支直接收到真实按键组合。
			procSetFocus.Call(uintptr(hwnd))
			return 0
		}
		if (cid == idHkToggle || cid == idHkSwitch) && nfy == enKillFocus {
			// 上面主动把焦点移回面板时编辑框会收到 KILLFOCUS——此时保持捕获；
			// 只有焦点真的离开面板（点了别处）才取消录入。
			f, _, _ := procGetFocus.Call()
			if f != uintptr(hwnd) && hkCapturing == cid {
				hkCapturing = 0
				restoreHkText(cid)
			}
			return 0
		}
		handleCommand(wParam, lParam)
		return 0
	case wmKeyDown:
		if hkCapturing != 0 {
			switch wParam {
			case vkShiftKey, vkControlKey, vkMenu, vkLWin, vkRWin:
				// ★ v2：先按下修饰键属于组合键录入过程，保持捕获
				//   （旧版在这里会把录入直接取消）。
				return 0
			case 0x1B, 0x09: // Esc / Tab：取消录入并回填原文本
				restoreHkText(hkCapturing)
				hkCapturing = 0
				return 0
			}
			note := keyToHotkey(wParam, lParam)
			if note != "" {
				commitHotkey(hkCapturing, note)
				hkCapturing = 0
			}
			// 组合无效（缺修饰键等）：保持捕获，等待重新按键。
			return 0
		}
		// 蹇嵎閿鏈夌劍鐐规椂鍚炴帀 Tab/Esc 娲剧敓娑堟伅锛岄槻姝㈢劍鐐硅浆璧版垨瑙﹀彂绯荤粺鑿滃崟
		switch wParam {
		case 0x09, 0x1B:
			return 0
		}
	case 0x0102, 0x0103, 0x0109, 0x0107:
		// 褰曞叆鏈熼棿鍚炴帀瀛楃/绯荤粺瀛楃娑堟伅锛岄槻姝贡鐮佹垨鑿滃崟闊?
		if hkCapturing != 0 {
			return 0
		}
	case wmClose:
		// 鐐?X 鍙殣钘忓洖鎵樼洏锛屼笉閿€姣佺獥鍙ｏ紙涓嬫鍗曞嚮鎵樼洏绉掑紑锛夈€?
		hkCapturing = 0
		procShowWindow.Call(uintptr(hwnd), swHide)
		return 0
	case 0x0008:
		// WM_KILLFOCUS锛氬彇娑堝揩鎹烽敭鎹曡幏骞跺洖濉師鏂囨湰
		if hkCapturing != 0 {
			restoreHkText(hkCapturing)
			hkCapturing = 0
		}
		return 0
	default:
		r, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
		return r
	}
	return 0
}

func screenToClientPt(hwnd syscall.Handle, pt POINT) POINT {
	out := pt
	procScreenToClient.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&out)))
	return out
}

func ctlID(hwnd syscall.Handle) int32 {
	r, _, _ := procGetDlgCtrlID.Call(uintptr(hwnd))
	return int32(r)
}

var procGetDlgCtrlID = user32.NewProc("GetDlgCtrlID")

var (
	procGetClientRect        = user32.NewProc("GetClientRect")
	procSetCapture           = user32.NewProc("SetCapture")
	procReleaseCapture       = user32.NewProc("ReleaseCapture")
	procChildWindowFromPoint = user32.NewProc("ChildWindowFromPoint")
	procScreenToClient       = user32.NewProc("ScreenToClient")
	procSetBkMode            = gdi32.NewProc("SetBkMode")
	procSetTextColor         = gdi32.NewProc("SetTextColor")
	procTextOutW             = gdi32.NewProc("TextOutW")
	procRoundRect            = gdi32.NewProc("RoundRect")
)

const transparent = 1 // SetBkMode 閫忔槑鑳屾櫙锛堟枃瀛椾笉濉厖搴曡壊锛?

// childAtPoint 瀹㈡埛鍖哄潗鏍?鈫?鏈€鐩存帴鐨勫瓙鎺т欢鍙ユ焺锛?=鐐瑰湪鐖剁獥鍙ｈ嚜韬笂锛夈€?
// 鈽?ChildWindowFromPoint 鐨?POINT 鍙傛暟鍦?x64 璋冪敤绾﹀畾涓嬫寜 64 浣嶅€间紶閫掞細
//
//	浣?32 浣?x锛岄珮 32 浣?y銆傛浘鐢?(y<<16)|x 鎵撳寘 鈫?琚В閲婃垚 y=0锛屽懡涓祴璇曞叏閿欍€?
func childAtPoint(hwnd syscall.Handle, pt POINT) syscall.Handle {
	r, _, _ := procChildWindowFromPoint.Call(uintptr(hwnd),
		uintptr(uint32(pt.X))|uintptr(uint32(pt.Y))<<32, 0)
	return syscall.Handle(r)
}

// classIsStatic 鍒ゆ柇鎺т欢鏄惁涓?STATIC锛堟粦鍧楄鐨勬爣绛?鏁板€兼閮芥槸 Static锛夈€?
func classIsStatic(h syscall.Handle) bool {
	buf := make([]uint16, 64)
	n, _, _ := procGetClassNameW.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return false
	}
	return syscall.UTF16ToString(buf[:n]) == "Static"
}

// classIsButton 鍛戒腑瀛愮獥鍙ｆ槸鍚?BUTTON 绫伙紙BS_GROUPBOX 鍗＄墖涔熸槸 BUTTON 绫伙級銆?
// 鈽?鏂板锛氬崱鐗囧瓙绐楀彛鐩栦綇鑷粯鑹插潡鍖烘椂鐢ㄤ簬鈥滅湅绌垮崱鐗団€濈殑鍛戒腑鍒ゅ畾銆?
func classIsButton(h syscall.Handle) bool {
	buf := make([]uint16, 32)
	n, _, _ := procGetClassNameW.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return false
	}
	return syscall.UTF16ToString(buf[:n]) == "BUTTON"
}

var procGetClassNameW = user32.NewProc("GetClassNameW")

// swatchX 绗?i 涓璁捐壊鍧楃殑宸︿笂瑙?x锛堜笌 drawColorSwatches/hitSwatch 鍏辩敤锛夈€?
func swatchX(i int) int {
	return ctlX + i*(swatchSize+swatchGap)
}

// 鈽?鏂板璋冭壊鐩稿叧锛氣€滆嚜瀹氫箟棰滆壊鈥濋瑙堝潡鍑犱綍锛堣壊鍧楀彸渚э紝闂磋窛 18px锛夈€?
// 棰勮鍧楀疄鏃舵樉绀哄綋鍓嶆ā寮忛鑹诧紱鐐瑰嚮寮圭郴缁熻皟鑹叉澘锛圕hooseColorW锛夈€?
func customSwatchRect() RECT {
	x := int32(ctlX + len(colorSwatches)*(swatchSize+swatchGap) + 12)
	y := int32(swatchRowY())
	return RECT{x, y, x + 30, y + 30}
}

func hitCustomSwatch(cx, cy int32) bool {
	rc := customSwatchRect()
	return cx >= rc.Left && cx < rc.Right && cy >= rc.Top && cy < rc.Bottom
}

// openColorDialog 鈽?鏂板璋冭壊鏍稿績锛氳皟璧风郴缁熷畬鏁磋皟鑹茬洏锛團ullOpen 灞曞紑鑷畾涔夎壊鍖猴紝
// 鏀寔鑷敱鎷惧彇 + RGB 杈撳叆锛夛紝閫変腑鍚庣珛鍗冲啓鍏ュ綋鍓嶆ā寮忛鑹插苟鐢熸晥銆佸悓姝ラ瑙堝潡銆?
func openColorDialog() {
	c := cfgCopy()
	cur := c.CrossColor
	if c.Mode == "circle" {
		cur = c.CircleColor
	}
	cc := chooseColorW{
		LStructSize:  uint32(unsafe.Sizeof(chooseColorW{})),
		HwndOwner:    settingsHwnd,
		RgbResult:    uint32(cur),
		Flags:        ccFullOpen | ccAnyColor,
		LpCustColors: &customPalette[0],
	}
	r, _, _ := procChooseColor.Call(uintptr(unsafe.Pointer(&cc)))
	if r == 0 {
		return // 鐢ㄦ埛鍙栨秷
	}
	col := int(cc.RgbResult)
	updateCfg(func(cfg *Config) {
		if cfg.Mode == "cross" {
			cfg.CrossColor = col
		} else {
			cfg.CircleColor = col
		}
	})
}

// hitSlider 杩斿洖鍛戒腑甯﹀唴鐨勬粦鍧?id锛堜袱绉嶆ā寮忓叚涓浐瀹?id锛岃鍛戒腑甯︿笉閲嶅彔锛夈€?
func hitSlider(pt POINT) int32 {
	for _, id := range []int32{idSlLen, idSlThick, idSlAlpha, idSlOuter, idSlRing, idSlCAlpha} {
		if modeForId(id) != panelMode {
			continue
		}
		rc, ok := getSliderRect(id)
		if ok && pt.X >= rc.Left-sliderThumbR && pt.X <= rc.Right+sliderThumbR &&
			pt.Y >= rc.Top && pt.Y < rc.Bottom {
			return id
		}
	}
	return 0
}

// applySliderFromPoint 鎸夎建閬撳嚑浣曟妸鐐瑰嚮/鎷栧姩浣嶇疆鎹㈢畻鎴愬€煎苟鍐欏叆閰嶇疆銆?
func applySliderFromPoint(id int32, pt POINT) {
	spec := specByID(id)
	if spec == nil {
		return
	}
	minv, maxv, stepv := spec.min, spec.max, spec.step
	if g := sliders[id]; g != nil {
		minv, maxv, stepv = g.min, g.max, g.step
	}
	rc, _ := getSliderRect(id)
	trLeft := rc.Left
	trRight := rc.Right
	left := float64(trLeft + sliderThumbR)
	usable := float64(trRight-trLeft) - 2*float64(sliderThumbR)
	if usable <= 0 {
		return
	}
	frac := (float64(pt.X) - left) / usable
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	v := minv + int(frac*float64(maxv-minv)+0.5)
	if stepv > 0 {
		v -= (v - minv) % stepv
	}
	updateCfg(func(c *Config) { spec.set(c, v) })
	setValText(spec.valueID, spec.fmt(v))
	procInvalidateRect.Call(uintptr(settingsHwnd), 0, 1)
}

func setValText(id int32, s string) {
	h := directChildByID(settingsHwnd, id)
	if h == 0 {
		return
	}
	p := u16p(s)
	procSendMessageW.Call(uintptr(h), wmSetText, 0, uintptr(unsafe.Pointer(p)))
}

// editWindowText 璇诲彇 Edit/STATIC 鏂囨湰锛圫endMessageW WM_GETTEXT锛屽悓姝ュ畨鍏級銆?
func editWindowText(h syscall.Handle) string {
	buf := make([]uint16, 256)
	procSendMessageW.Call(uintptr(h), wmGetText, uintptr(len(buf)-1), uintptr(unsafe.Pointer(&buf[0])))
	return syscall.UTF16ToString(buf)
}

// directChildByID 鍙煡 parent 鐨勭洿鎺ュ瓙绐楀彛锛圗numChildWindows + ID 绮剧‘鍖归厤锛?
// GetWindow 閾句笌 GetDlgItem 鍦ㄦ湰杩涚▼涓嶅彲闈狅紝瑙佸巻鍙叉敞閲婏級銆?
func directChildByID(parent syscall.Handle, id int32) syscall.Handle {
	var result uintptr
	cb := syscall.NewCallback(func(h, l uintptr) uintptr {
		if ctlID(syscall.Handle(h)) == id {
			result = h
			return 0 // stop enumeration
		}
		return 1
	})
	procEnumChildWindows.Call(uintptr(parent), cb, 0)
	return syscall.Handle(result)
}

var procEnumChildWindows = user32.NewProc("EnumChildWindows")

var procGetDlgItem = user32.NewProc("GetDlgItem")

func setEditText(id int32, s string) { setValText(id, s) }

func restoreHkText(id int32) {
	c := cfgCopy()
	if id == idHkToggle {
		setEditText(id, c.ToggleHotkey)
	} else {
		setEditText(id, c.SwitchHotkey)
	}
}

// commitHotkey 娉ㄥ唽鏂扮儹閿紱澶辫触鍒欏洖閫€榛樿鍊煎苟鎻愮ず銆?
func commitHotkey(id int32, note string) {
	m, v, ok := parseHotkey(note)
	if !ok {
		restoreHkText(id)
		return
	}
	if id == idHkToggle {
		updateCfg(func(c *Config) { c.ToggleHotkey = strings.ToLower(note) })
	} else {
		updateCfg(func(c *Config) { c.SwitchHotkey = strings.ToLower(note) })
	}
	registerHotkeys()
	syncSettingsControls()
	if (id == idHkToggle && !toggleRegistered) || (id == idHkSwitch && !switchRegistered) {
		messageBox("该快捷键注册失败（可能被其他程序占用），已恢复原设置。")
		if id == idHkToggle {
			updateCfg(func(c *Config) { c.ToggleHotkey = "ctrl+alt+c" })
		} else {
			updateCfg(func(c *Config) { c.SwitchHotkey = "ctrl+alt+x" })
		}
		registerHotkeys()
		syncSettingsControls()
	}
	_ = m
	_ = v
}

func messageBox(s string) {
	if settingsHwnd != 0 {
		procMessageBoxW.Call(uintptr(settingsHwnd), uintptr(unsafe.Pointer(u16p(s))),
			uintptr(unsafe.Pointer(u16p("CursorOverlay"))), 0x40|0x30)
	}
}

// keyToHotkey 把 WM_KEYDOWN 转为 "ctrl+alt+f" 形式；仅修饰键则返回空串。
func keyToHotkey(wParam, lParam uintptr) string {
	vk := uint32(wParam)
	var mods []string
	if getKeyState(vkShiftKey) {
		mods = append(mods, "shift")
	}
	if getKeyState(vkControlKey) {
		mods = append(mods, "ctrl")
	}
	if getKeyState(vkMenu) {
		mods = append(mods, "alt")
	}
	if winPressed() {
		mods = append(mods, "win")
	}
	if len(mods) == 0 {
		return "" // 没有修饰键的组合不允许注册为全局热键
	}
	name := vkToName(vk)
	if name == "" {
		return ""
	}
	return strings.Join(mods, "+") + "+" + name
}

const (
	vkShiftKey   = 0x10
	vkControlKey = 0x11
	vkMenu       = 0x12
	vkLWin       = 0x5B
	vkRWin       = 0x5C
)

var procGetKeyState = user32.NewProc("GetKeyState")

func getKeyState(vk uint32) bool {
	r, _, _ := procGetKeyState.Call(uintptr(vk))
	return uint16(r)&0x8000 != 0
}

func winPressed() bool { return getKeyState(vkLWin) || getKeyState(vkRWin) }

func vkToName(vk uint32) string {
	if vk >= 'A' && vk <= 'Z' {
		return string(rune(vk + 32))
	}
	if vk >= '0' && vk <= '9' {
		return string(rune(vk))
	}
	if vk >= 0x70 && vk <= 0x7B {
		return fmt.Sprintf("f%d", vk-0x6F)
	}
	for name, v := range vkByName {
		if v == vk {
			return name
		}
	}
	return ""
}

// ---------------------------------------------------------------------------
// 棰滆壊鑹插潡
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------

// DRAWITEMSTRUCT锛坸64锛夊竷灞€锛氳 winuser.h銆傚繀椤诲惈瀵归綈濉厖锛屽瓧娈甸敊浣嶆浘鑷存暣琛岀┖鐧姐€?
type DRAWITEMSTRUCT struct {
	CtlType    uint32
	CtlID      uint32
	ItemAction uint32
	ItemState  uint32
	_          uint32 // 瀵归綈濉厖
	HwndItem   syscall.Handle
	HDC        syscall.Handle
	ItemRC     RECT
	ClrText    uintptr
	ItemData   uintptr
}

const (
	bsOwnerDraw = 0x0000000B
	ssOwnerDraw = 0x00000064
	wmDrawItem  = 0x02B3
	dcBrush     = 8
	patCopy     = 0x00F00121
	srccopy     = 0x00CC0020
)

func drawSwatchItem(dis *DRAWITEMSTRUCT) {
	idx := int(dis.CtlID) - idColorBase
	if idx < 0 || idx >= len(colorSwatches) {
		return
	}
	drawSwatchAt(idx, dis.ItemRC, uintptr(dis.HDC))
}

// drawSwatchAt 鐢荤 idx 涓壊鍧楋紙绾壊濉厖 + 杈规锛岄€変腑鍔犵矖榛戞锛夈€?
func drawSwatchAt(idx int, rc RECT, hdc uintptr) {
	col := uintptr(colorSwatches[idx])
	c := cfgCopy()
	cur := c.CrossColor
	if c.Mode == "circle" {
		cur = c.CircleColor
	}
	br, _, _ := procCreateSolidBrush.Call(col)
	oldB, _, _ := procSelectObject.Call(hdc, br)
	penCol := uintptr(0x00808080)
	w := uintptr(1)
	if col == uintptr(cur) {
		penCol = 0x00000000
		w = 3
	}
	pen, _, _ := procCreatePen.Call(psSolidLine, w, penCol)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	// ★ Rectangle 右下参数为开区间；RECT.Right/Bottom 同为开区间坐标，
	//   需 +1 才能画出右边线与下边线（v20-v27 色块“缺两边”现象的根因）。
	procRectangle.Call(hdc, uintptr(rc.Left), uintptr(rc.Top), uintptr(rc.Right+1), uintptr(rc.Bottom+1))
	procSelectObject.Call(hdc, oldPen)
	procSelectObject.Call(hdc, oldB)
	procDeleteObject.Call(pen)
	procDeleteObject.Call(br)
}

// drawColorSwatches 闈㈡澘 WM_PAINT 涓撶敤锛氭棤瀛愭帶浠讹紝鐩存帴鎸夊竷灞€鍧愭爣鐢?8 涓璁捐壊鍧?+
// 鈥滆嚜瀹氫箟棰滆壊鈥濋瑙堝潡 + 璇存槑鏂囧瓧銆傛粦鍧楀悓娉曪紙drawSlider锛夊湪鏈満娓叉煋姝ｅ父鈥斺€旇繖鏄敮涓€
// 鍙璺緞锛堝け璐ヨ褰曡 buildSliders 娉ㄩ噴锛夈€?
func drawColorSwatches(hdc uintptr) {
	y := swatchRowY()

	oldBk, _, _ := procSetBkMode.Call(hdc, transparent)
	oldFont, _, _ := procSelectObject.Call(hdc, uintptr(fontUI))
	procSetTextColor.Call(hdc, 0x00404040)

	for i := 0; i < len(colorSwatches); i++ {
		rc := RECT{int32(swatchX(i)), int32(y), int32(swatchX(i) + swatchSize), int32(y + swatchSize)}
		drawSwatchAt(i, rc, hdc)
	}

	// 鈽?鏂板璋冭壊鐩稿叧锛氳嚜瀹氫箟棰滆壊棰勮鍧楋紙姘歌繙鏄剧ず褰撳墠妯″紡瀹為檯鐢熸晥鐨勯鑹诧級
	rcC := customSwatchRect()
	c := cfgCopy()
	cur := uintptr(c.CrossColor)
	if c.Mode == "circle" {
		cur = uintptr(c.CircleColor)
	}
	br, _, _ := procCreateSolidBrush.Call(cur)
	oldB, _, _ := procSelectObject.Call(hdc, br)
	pen, _, _ := procCreatePen.Call(psSolidLine, 1, 0x00606060)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	procRectangle.Call(hdc, uintptr(rcC.Left), uintptr(rcC.Top), uintptr(rcC.Right+1), uintptr(rcC.Bottom+1))
	procSelectObject.Call(hdc, oldPen)
	procSelectObject.Call(hdc, oldB)
	procDeleteObject.Call(pen)
	procDeleteObject.Call(br)

	// 鈽?TextOutW 鐨勯暱搴﹀弬鏁版槸 UTF-16 瀛楃鏁扳€斺€斿繀椤荤敤 UTF16FromString 鐨勫疄闄呴暱搴︼紝
	// 涓嶈兘鐢?len(string)锛堥偅鏄瓧鑺傛暟锛屼腑鏂囦細瓒呯敾锛夈€?
	s := "自定义颜色"
	u, _ := syscall.UTF16FromString(s)
	procTextOutW.Call(hdc, uintptr(rcC.Right+12), uintptr(y+6), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1))
	procSelectObject.Call(hdc, oldFont)
	procSetBkMode.Call(hdc, oldBk)
}

func swatchRowY() int {
	return cardColorY + 40
}

// hitSwatch锛氳壊鍧楁病鏈夊瓙鎺т欢锛堢函缁樺埗锛夛紝鐖剁獥鍙ｅ湪 WM_LBUTTONDOWN 閲屾寜甯冨眬鍧愭爣
// 鐩存帴鍛戒腑娴嬭瘯鈥斺€斿鎴峰尯鍧愭爣涓?swatchX/swatchRowY 鍚屼竴濂楁暟瀛︺€?
func hitSwatch(cx, cy int32) int {
	y := swatchRowY()
	for i := 0; i < len(colorSwatches); i++ {
		x := swatchX(i)
		if cx >= int32(x) && cx < int32(x+swatchSize) && cy >= int32(y) && cy < int32(y+swatchSize) {
			return i
		}
	}
	return -1
}

// ---------------------------------------------------------------------------
// 鍛戒护澶勭悊
// ---------------------------------------------------------------------------

// applySwatchClick 閫変腑绗?i 涓壊鍧楋細鍐欏叆褰撳墠妯″紡鐨勯鑹插苟鍗虫椂鐢熸晥銆?
func applySwatchClick(i int) {
	if i < 0 || i >= len(colorSwatches) {
		return
	}
	col := colorSwatches[i]
	updateCfg(func(c *Config) {
		if c.Mode == "cross" {
			c.CrossColor = col
		} else {
			c.CircleColor = col
		}
	})
}

func handleCommand(wParam, lParam uintptr) {
	id := int32(wParam & 0xFFFF)
	notify := uint16(wParam >> 16)
	// 名单编辑框的 EN_KILLFOCUS 已在 settingsWndProc 的 wmCommand 里就地处理
	// （hk 分支会提前 return，进不到这里），此处不再重复。

	switch {
	case (id == idHkToggle || id == idHkSwitch) && notify == enSetFocus:
		hkCapturing = id
		setEditText(id, "请按下快捷键…")
		return
	case (id == idHkToggle || id == idHkSwitch) && notify == enKillFocus:
		if hkCapturing == id {
			hkCapturing = 0
			restoreHkText(id)
		}
		return
	case (id == idHkToggle || id == idHkSwitch) && (notify == enChange || notify == enUpdate):
		// 鍙妗嗕笉浼氭湁鐪熷疄鏀瑰姩锛涘拷鐣ャ€?

	case id == idModeCross || id == idModeCircle:
		if notify == bnClicked {
			mode := "cross"
			if id == idModeCircle {
				mode = "circle"
			}
			rebuildForMode(mode)
		}

	case id == idChkEnable:
		if notify == bnClicked {
			toggleEnabled()
		}
	case id == idChkAuto:
		if notify == bnClicked {
			toggleAutostart()
		}
	case id == idBtnQuit:
		shutdownApp()
	}
}

func rebuildForMode(mode string) {
	old := cfgCopy().Mode
	if old == mode {
		return
	}
	// 閿€姣佹棫妯″紡鐨勬粦鍧楄锛堟爣绛炬寜浣嶇疆鎵撅紝鏁板€兼鎸?id 鎵撅級銆?
	for _, s := range sliderSpecs(old) {
		destroySliderRowControls(s.valueID)
		delete(sliders, s.id)
	}
	updateCfg(func(c *Config) { c.Mode = mode })
	panelMode = mode

	specs := sliderSpecs(mode)
	for row, s := range specs {
		y := paramRowY(row) // 鈽?v2锛氫笌 buildSliders/getSliderRect 鍚屼竴濂楄鏁板
		addCtl(settingsHwnd, "STATIC", s.label, ssLeft, ctlX, y+2, labelW, 18, 0)
		addCtl(settingsHwnd, "STATIC", "", ssRight|ssNoBk, panelW-margin-14-valueW, y+2, valueW, 18, s.valueID)
		sliders[s.id] = &sliderGeom{min: s.min, max: s.max, step: s.step}
	}
	syncSettingsControls()
}

// destroySliderRowControls 閿€姣佺粰瀹氳鐨勮鏍囩涓庢暟鍊兼銆?
func destroySliderRowControls(valueID int32) {
	row := -1
	switch valueID {
	case idValLen, idValOuter:
		row = 0
	case idValThick, idValRing:
		row = 1
	case idValAlpha, idValCAlpha:
		row = 2
	}
	if row >= 0 {
		y := paramRowY(row) + 9 // 鈽?v2锛氫笌鏍囩鍒涘缓鍧愭爣涓€鑷?
		h := childAtPoint(settingsHwnd, POINT{int32(ctlX + labelW/2), int32(y)})
		if h != 0 && ctlID(h) == 0 {
			procDestroyWindow.Call(uintptr(h))
		}
	}
	h := directChildByID(settingsHwnd, valueID)
	if h != 0 {
		procDestroyWindow.Call(uintptr(h))
	}
}

func destroyDlgItem(id int32) {
	h := directChildByID(settingsHwnd, id)
	if h != 0 {
		procDestroyWindow.Call(uintptr(h))
	}
}

func toggleEnabled() { updateCfg(func(c *Config) { c.Enabled = !c.Enabled }) }

func toggleAutostart() {
	want := !cfgCopy().Autostart
	if err := setAutostart(want); err != nil {
		messageBox("写入开机自启失败：" + err.Error())
		syncSettingsControls()
	}
	updateCfg(func(c *Config) { c.Autostart = want })
	check(idChkAuto, queryAutostart())
}

// ---------------------------------------------------------------------------

func syncSettingsControls() {
	if settingsHwnd == 0 {
		return
	}
	c := cfgCopy()
	check(idModeCross, c.Mode == "cross")
	check(idModeCircle, c.Mode == "circle")
	check(idChkEnable, c.Enabled)
	check(idChkAuto, c.Autostart)
	setEditText(idHkToggle, c.ToggleHotkey)
	setEditText(idHkSwitch, c.SwitchHotkey)
	for _, s := range sliderSpecs(panelMode) {
		setValText(s.valueID, s.fmt(s.get(c)))
	}
	procInvalidateRect.Call(uintptr(settingsHwnd), 0, 1)
}

func check(id int32, on bool) {
	u := uintptr(bstChecked)
	if !on {
		u = 0
	}
	procSendDlgItemMessageW.Call(uintptr(settingsHwnd), uintptr(id), bmSetCheck, u)
}

var procSendDlgItemMessageW = user32.NewProc("SendDlgItemMessageW")

// ---------------------------------------------------------------------------

func showSettings() {
	defer func() {
		if e := recover(); e != nil {
			messageBox("打开设置面板出错: " + fmt.Sprint(e))
		}
	}()
	if !windowAlive(settingsHwnd) {
		settingsHwnd = 0
	}
	if settingsHwnd == 0 {
		createSettingsWindow()
		if settingsHwnd == 0 {
			return
		}
	}
	procShowWindow.Call(uintptr(settingsHwnd), swShowNormal)
	bringToTop(settingsHwnd) // 缁曞紑鍓嶅彴閿佸畾锛氫粎 SetForegroundWindow 鍦ㄦ墭鐩樺洖璋冮噷浼氳蹇界暐
	syncSettingsControls()
}

// snapCfg 杩斿洖娓叉煋绾跨▼涓撶敤鐨勯厤缃揩鐓с€?
func snapCfg() *Config {
	if v, ok := renderSnap.Load().(*Config); ok && v != nil {
		return v
	}
	return cfgCopy()
}

var _ = time.Second
