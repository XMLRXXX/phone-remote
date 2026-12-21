//go:build windows

package app

import (
	"syscall"
	"unsafe"
)

// 原生窗口需要的 Win32 声明与 GDI 绘制助手。
// 这套是从 ChatClean 那边验证过的实现搬过来的，只留这个工具用得到的部分。

var (
	ole32    = syscall.NewLazyDLL("ole32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")

	pRegisterClassExW     = user32.NewProc("RegisterClassExW")
	pCreateWindowExW      = user32.NewProc("CreateWindowExW")
	pDefWindowProcW       = user32.NewProc("DefWindowProcW")
	pShowWindow           = user32.NewProc("ShowWindow")
	pUpdateWindow         = user32.NewProc("UpdateWindow")
	pGetMessageW          = user32.NewProc("GetMessageW")
	pDispatchMessageW     = user32.NewProc("DispatchMessageW")
	pPostQuitMessage      = user32.NewProc("PostQuitMessage")
	pSetWindowTextW       = user32.NewProc("SetWindowTextW")
	pGetClientRect        = user32.NewProc("GetClientRect")
	pInvalidateRect       = user32.NewProc("InvalidateRect")
	pBeginPaint           = user32.NewProc("BeginPaint")
	pEndPaint             = user32.NewProc("EndPaint")
	pLoadCursorW          = user32.NewProc("LoadCursorW")
	pLoadImageW           = user32.NewProc("LoadImageW")
	pSetCursor            = user32.NewProc("SetCursor")
	pMessageBoxW          = user32.NewProc("MessageBoxW")
	pDrawTextW            = user32.NewProc("DrawTextW")
	pFillRect             = user32.NewProc("FillRect")
	pSetTimer             = user32.NewProc("SetTimer")
	pKillTimer            = user32.NewProc("KillTimer")
	pGetDpiForWindow      = user32.NewProc("GetDpiForWindow")
	pSystemParametersInfo = user32.NewProc("SystemParametersInfoW")
	pAdjustWindowRectEx   = user32.NewProc("AdjustWindowRectEx")
	pGetWindowRect        = user32.NewProc("GetWindowRect")
	pSetForegroundWnd     = user32.NewProc("SetForegroundWindow")
	pFindWindowW          = user32.NewProc("FindWindowW")
	pScreenToClient       = user32.NewProc("ScreenToClient")
	pSetCapture           = user32.NewProc("SetCapture")
	pReleaseCapture       = user32.NewProc("ReleaseCapture")
	pTrackMouseEvent      = user32.NewProc("TrackMouseEvent")
	pCreateMutexW         = kernel32.NewProc("CreateMutexW")
	pGetModuleHandleW     = kernel32.NewProc("GetModuleHandleW")

	pCreateFontW            = gdi32.NewProc("CreateFontW")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pCreatePen              = gdi32.NewProc("CreatePen")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pRoundRect              = gdi32.NewProc("RoundRect")
	pLineTo                 = gdi32.NewProc("LineTo")
	pMoveToEx               = gdi32.NewProc("MoveToEx")
	pEllipse                = gdi32.NewProc("Ellipse")
	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pCreateRoundRectRgn     = gdi32.NewProc("CreateRoundRectRgn")
	pSelectClipRgn          = gdi32.NewProc("SelectClipRgn")
	pGetTextExtentPoint     = gdi32.NewProc("GetTextExtentPoint32W")
	pSetPixelV              = gdi32.NewProc("SetPixelV")
	pRectangle              = gdi32.NewProc("Rectangle")

	pDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	pRegGetValueW          = advapi32.NewProc("RegGetValueW")

	pShellExecuteW = shell32.NewProc("ShellExecuteW")
	pOleInitialize = ole32.NewProc("OleInitialize")
)

const (
	wsOverlappedWindow = 0x00CF0000
	wsVisible          = 0x10000000
	wsClipChildren     = 0x02000000
	wsClipSiblings     = 0x04000000
	wsExAppWindow      = 0x00040000

	csHRedraw = 0x0002
	csVRedraw = 0x0001

	cwUseDefault = 0x80000000
	idcArrow     = 32512
	idcHand      = 32649

	swShow    = 5
	swRestore = 9

	swpNoZOrder = 0x0004

	psSolid = 0
	nullPen = 8

	dtLeft        = 0x00000000
	dtCenter      = 0x00000001
	dtRight       = 0x00000002
	dtVCenter     = 0x00000004
	dtSingleLine  = 0x00000020
	dtEndEllipsis = 0x00008000
	dtNoPrefix    = 0x00000800

	wmCreate          = 0x0001
	wmDestroy         = 0x0002
	wmPaint           = 0x000F
	wmClose           = 0x0010
	wmEraseBkgnd      = 0x0014
	wmGetMinMaxInfo   = 0x0024
	wmSetCursor       = 0x0020
	wmLButtonDown     = 0x0201
	wmMouseMove       = 0x0200
	wmMouseLeave      = 0x02A3
	wmCaptureChanged  = 0x0215
	wmSettingChange   = 0x001A
	wmDwmColorChanged = 0x0320
	wmTimer           = 0x0113
	wmDpiChanged      = 0x02E0
	wmQuit            = 0x0012

	mbOK       = 0x00000000
	mbYesNo    = 0x00000004
	mbIconInfo = 0x00000040
	mbIconWarn = 0x00000030

	idYes = 6

	dpiAwarePerMonitorV2 = -4

	transparent = 1

	tmeLeave        = 0x00000002
	rrfRtRegDWORD   = 0x00000010
	hkeyCurrentUser = 0x80000001
)

type rect struct{ Left, Top, Right, Bottom int32 }

func (r rect) w() int32 { return r.Right - r.Left }
func (r rect) h() int32 { return r.Bottom - r.Top }

type msgStruct struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type paintStruct struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     rect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type trackMouseEvent struct {
	CbSize      uint32
	DwFlags     uint32
	HwndTrack   uintptr
	DwHoverTime uint32
}

type minMaxInfo struct {
	PtReserved     point
	PtMaxSize      point
	PtMaxPosition  point
	PtMinTrackSize point
	PtMaxTrackSize point
}

func utf16p(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func lerpColor(a, b uint32, t float64) uint32 {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	ar, ag, ab := float64(a&0xFF), float64((a>>8)&0xFF), float64((a>>16)&0xFF)
	br, bg, bb := float64(b&0xFF), float64((b>>8)&0xFF), float64((b>>16)&0xFF)
	return uint32(ar+(br-ar)*t) | uint32(ag+(bg-ag)*t)<<8 | uint32(ab+(bb-ab)*t)<<16
}

func createFont(px int32, weight int32, face string) uintptr {
	h, _, _ := pCreateFontW.Call(
		uintptr(-px), 0, 0, 0, uintptr(weight), 0, 0, 0,
		1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(utf16p(face))),
	)
	return h
}

type gfx struct{ hdc uintptr }

func (g *gfx) fillRect(r rect, color uint32) {
	br, _, _ := pCreateSolidBrush.Call(uintptr(color))
	pFillRect.Call(g.hdc, uintptr(unsafe.Pointer(&r)), br)
	pDeleteObject.Call(br)
}

func (g *gfx) roundRect(r rect, radius int32, fill, border uint32) {
	br, _, _ := pCreateSolidBrush.Call(uintptr(fill))
	pen, _, _ := pCreatePen.Call(psSolid, 1, uintptr(border))
	oldB, _, _ := pSelectObject.Call(g.hdc, br)
	oldP, _, _ := pSelectObject.Call(g.hdc, pen)
	pRoundRect.Call(g.hdc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom),
		uintptr(radius*2), uintptr(radius*2))
	pSelectObject.Call(g.hdc, oldB)
	pSelectObject.Call(g.hdc, oldP)
	pDeleteObject.Call(br)
	pDeleteObject.Call(pen)
}

func (g *gfx) text(s string, r rect, font uintptr, color uint32, flags uint32) {
	old, _, _ := pSelectObject.Call(g.hdc, font)
	pSetBkMode.Call(g.hdc, transparent)
	pSetTextColor.Call(g.hdc, uintptr(color))
	u := syscall.StringToUTF16(s)
	pDrawTextW.Call(g.hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1),
		uintptr(unsafe.Pointer(&r)), uintptr(flags))
	pSelectObject.Call(g.hdc, old)
}

func (g *gfx) line(x1, y1, x2, y2 int32, color uint32, width int32) {
	pen, _, _ := pCreatePen.Call(psSolid, uintptr(width), uintptr(color))
	old, _, _ := pSelectObject.Call(g.hdc, pen)
	pMoveToEx.Call(g.hdc, uintptr(x1), uintptr(y1), 0)
	pLineTo.Call(g.hdc, uintptr(x2), uintptr(y2))
	pSelectObject.Call(g.hdc, old)
	pDeleteObject.Call(pen)
}

func (g *gfx) circle(r rect, fill, border uint32) {
	br, _, _ := pCreateSolidBrush.Call(uintptr(fill))
	pen, _, _ := pCreatePen.Call(psSolid, 1, uintptr(border))
	ob, _, _ := pSelectObject.Call(g.hdc, br)
	op, _, _ := pSelectObject.Call(g.hdc, pen)
	pEllipse.Call(g.hdc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom))
	pSelectObject.Call(g.hdc, ob)
	pSelectObject.Call(g.hdc, op)
	pDeleteObject.Call(br)
	pDeleteObject.Call(pen)
}

func (g *gfx) dot(cx, cy, rad int32, color uint32) {
	g.circle(rect{cx - rad, cy - rad, cx + rad, cy + rad}, color, color)
}

// gradRoundRect 圆角矩形内横向渐变
func (g *gfx) gradRoundRect(r rect, radius int32, c1, c2 uint32) {
	rgn, _, _ := pCreateRoundRectRgn.Call(uintptr(r.Left), uintptr(r.Top), uintptr(r.Right+1), uintptr(r.Bottom+1),
		uintptr(radius*2), uintptr(radius*2))
	pSelectClipRgn.Call(g.hdc, rgn)
	w := r.w()
	if w < 1 {
		w = 1
	}
	for x := int32(0); x < w; x += 2 {
		c := lerpColor(c1, c2, float64(x)/float64(w))
		g.fillRect(rect{r.Left + x, r.Top, r.Left + x + 2, r.Bottom}, c)
	}
	pSelectClipRgn.Call(g.hdc, 0)
	pDeleteObject.Call(rgn)
}

type sizeS struct{ CX, CY int32 }

func measureText(hdc, font uintptr, s string) int32 {
	old, _, _ := pSelectObject.Call(hdc, font)
	u := syscall.StringToUTF16(s)
	var sz sizeS
	pGetTextExtentPoint.Call(hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&sz)))
	pSelectObject.Call(hdc, old)
	return sz.CX
}

func messageBox(title, text string) {
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(utf16p(text))), uintptr(unsafe.Pointer(utf16p(title))), mbOK|mbIconInfo)
}

func askYesNo(title, text string) bool {
	r, _, _ := pMessageBoxW.Call(0, uintptr(unsafe.Pointer(utf16p(text))), uintptr(unsafe.Pointer(utf16p(title))),
		mbYesNo|mbIconWarn)
	return int(r) == idYes
}

func openURL(u string) {
	pShellExecuteW.Call(0, uintptr(unsafe.Pointer(utf16p("open"))), uintptr(unsafe.Pointer(utf16p(u))), 0, 0, swShow)
}

// systemPrefersLight 读取 Windows「应用」深浅色开关，读不到时默认浅色。
func systemPrefersLight() bool {
	var val uint32
	var size uint32 = 4
	r, _, _ := pRegGetValueW.Call(
		hkeyCurrentUser,
		uintptr(unsafe.Pointer(utf16p(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`))),
		uintptr(unsafe.Pointer(utf16p("AppsUseLightTheme"))),
		0, rrfRtRegDWORD, uintptr(unsafe.Pointer(&val)), uintptr(unsafe.Pointer(&size)),
	)
	if r != 0 {
		return true
	}
	return val != 0
}

// setDarkTitleBar 让 Windows 10/11 的标题栏跟随内容深浅色；旧系统失败时静默忽略。
func setDarkTitleBar(hwnd uintptr, dark bool) {
	if hwnd == 0 {
		return
	}
	var v uintptr
	if dark {
		v = 1
	}
	for _, attr := range []uintptr{20, 19} { // DWMWA_USE_IMMERSIVE_DARK_MODE（新版/旧版）
		if r, _, _ := pDwmSetWindowAttribute.Call(hwnd, attr, uintptr(unsafe.Pointer(&v)), 4); r == 0 {
			return
		}
	}
}
