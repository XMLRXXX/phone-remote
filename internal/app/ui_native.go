//go:build windows

package app

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

// 原生窗口：Win32 + GDI 自绘。
// 页面上的东西全部按 96dpi 的逻辑坐标写，绘制时统一乘缩放比。

const (
	designW = 640
	designH = 640

	timerPoll = 1
)

type fontSet struct {
	name   uintptr // 16 bold
	h2     uintptr // 15 semibold
	sub    uintptr // 12
	label  uintptr // 12 semibold
	body   uintptr // 14
	small  uintptr // 13
	tiny   uintptr // 12
	mono   uintptr // 13
	monoSm uintptr // 12
	code   uintptr // 32 bold
}

type hit struct {
	id   string
	r    rect
	hand bool
}

type ui struct {
	hwnd      uintptr
	scale     float64
	dpi       uint32
	fonts     fontSet
	hover     string
	pressed   string
	lastMouse point
	tracking  bool
	dark      bool
	toast     string
	toastAt   time.Time

	hits []hit

	// 上一次画出来的状态，用来判断要不要重绘
	lastKey string
	lastQR  string
	qrCells [][]bool
	qrN     int
}

var (
	theUI      *ui
	wndProcRef uintptr
)

func (u *ui) s(v int32) int32 { return int32(float64(v)*u.scale + 0.5) }

// r 把逻辑坐标的矩形换算成物理像素
func (u *ui) r(x, y, w, h int32) rect {
	return rect{u.s(x), u.s(y), u.s(x + w), u.s(y + h)}
}

func (u *ui) buildFonts() {
	if u.fonts.name != 0 {
		u.fonts = fontSet{}
	}
	mk := func(px int32, weight int32, face string) uintptr {
		return createFont(u.s(px), weight, face)
	}
	u.fonts.name = mk(16, 700, "Microsoft YaHei UI")
	u.fonts.h2 = mk(15, 600, "Microsoft YaHei UI")
	u.fonts.sub = mk(12, 400, "Microsoft YaHei UI")
	u.fonts.label = mk(12, 600, "Microsoft YaHei UI")
	u.fonts.body = mk(14, 400, "Microsoft YaHei UI")
	u.fonts.small = mk(13, 400, "Microsoft YaHei UI")
	u.fonts.tiny = mk(12, 400, "Microsoft YaHei UI")
	u.fonts.mono = mk(13, 400, "Consolas")
	u.fonts.monoSm = mk(12, 400, "Consolas")
	u.fonts.code = mk(32, 700, "Consolas")
}

/* ---------------- 入口 ---------------- */

func runUI() {
	osTouchDpiAware()

	appThemeMode = loadThemeMode()
	u := &ui{scale: 1}
	hInst, _, _ := pGetModuleHandleW.Call(0)

	className := utf16p("PhoneRemoteNativeWnd")
	proc := syscall.NewCallback(wndProc)
	wndProcRef = proc
	icon := loadIcon(hInst)
	cur := mustCursor(idcArrow)
	wc := wndClassEx{
		Style:         csHRedraw | csVRedraw,
		LpfnWndProc:   proc,
		HInstance:     hInst,
		HIcon:         icon,
		HCursor:       cur,
		LpszClassName: className,
	}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	logf("wndclass: cbSize=%d proc=%#x inst=%#x icon=%#x cursor=%#x", wc.CbSize, proc, hInst, icon, cur)
	if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		logf("register class failed: %v", err)
		wc2 := wndClassEx{LpfnWndProc: proc, HInstance: hInst, LpszClassName: className}
		wc2.CbSize = uint32(unsafe.Sizeof(wc2))
		if r2, _, err2 := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc2))); r2 == 0 {
			logf("register class minimal failed: %v", err2)
			messageBox(appTitle, "窗口类注册失败："+err2.Error())
			return
		}
		logf("register class ok (minimal fallback)")
	}

	hwnd, _, err := pCreateWindowExW.Call(
		wsExAppWindow,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16p(appTitle))),
		wsOverlappedWindow|wsClipChildren|wsClipSiblings,
		0, 0, 100, 100,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		messageBox(appTitle, "窗口创建失败："+err.Error())
		return
	}
	u.hwnd = hwnd
	theUI = u
	mainWindow = hwnd
	u.dark = applyTheme(hwnd)

	u.dpi = dpiOf(hwnd)
	u.scale = float64(u.dpi) / 96.0
	u.buildFonts()
	fitWindow(hwnd, u)
	logf("native window up, dpi=%d scale=%.2f", u.dpi, u.scale)

	pShowWindow.Call(hwnd, swShow)
	pUpdateWindow.Call(hwnd)
	pSetForegroundWnd.Call(hwnd)
	pSetTimer.Call(hwnd, timerPoll, 1200, 0)

	var m msgStruct
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	logf("window closed")
}

func loadIcon(hInst uintptr) uintptr {
	h, _, _ := pLoadImageW.Call(hInst, 1, 1, 0, 0, 0x00008000) // IMAGE_ICON, LR_SHARED
	if h != 0 {
		return h
	}
	h2, _, _ := pLoadImageW.Call(hInst, 32512, 1, 0, 0, 0x00008000) // IDI_APPLICATION 兜底
	return h2
}

func mustCursor(id uintptr) uintptr {
	h, _, _ := pLoadCursorW.Call(0, id)
	return h
}

func dpiOf(hwnd uintptr) uint32 {
	if d, _, _ := pGetDpiForWindow.Call(hwnd); d >= 96 {
		return uint32(d)
	}
	return 96
}

// fitWindow 按设计尺寸乘缩放设窗口大小，并且一定放进工作区
func fitWindow(hwnd uintptr, u *ui) {
	var wa rect
	pSystemParametersInfo.Call(0x0030, 0, uintptr(unsafe.Pointer(&wa)), 0)
	maxW := wa.w() - u.s(24)
	maxH := wa.h() - u.s(56)
	cw, ch := u.s(designW), u.s(designH)
	if maxW > u.s(420) && cw > maxW {
		cw = maxW
	}
	if maxH > u.s(420) && ch > maxH {
		ch = maxH
	}
	var wr rect
	wr.Right, wr.Bottom = cw, ch
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&wr)), wsOverlappedWindow, 0, wsExAppWindow)
	w, h := wr.w(), wr.h()
	x := wa.Left + (wa.w()-w)/2
	y := wa.Top + (wa.h()-h)/2
	if y < wa.Top {
		y = wa.Top
	}
	pMoveWin(hwnd, x, y, w, h)
}

func pMoveWin(hwnd uintptr, x, y, w, h int32) {
	user32.NewProc("MoveWindow").Call(hwnd, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 1)
}

/* ---------------- 窗口过程 ---------------- */

func wndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	u := theUI
	switch msg {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		if u != nil {
			u.paint(hwnd)
		}
		return 0
	case wmGetMinMaxInfo:
		if u != nil {
			mi := (*minMaxInfo)(unsafe.Pointer(lParam))
			mi.PtMinTrackSize.X = u.s(460)
			mi.PtMinTrackSize.Y = u.s(560)
		}
		return 0
	case wmTimer:
		if u != nil {
			u.tick()
		}
		return 0
	case wmSettingChange, wmDwmColorChanged:
		if u != nil && appThemeMode == modeSystem {
			u.dark = applyTheme(hwnd)
			u.invalidate()
		}
		return 0
	case wmSetCursor:
		if u != nil && u.hover != "" {
			h := u.hitAt(int32(u.lastMouse.X), int32(u.lastMouse.Y))
			if h.id != "" && h.hand {
				pSetCursor.Call(mustCursor(idcHand))
				return 1
			}
		}
		r, _, _ := pDefWindowProcW.Call(hwnd, msg, wParam, lParam)
		return r
	case wmMouseMove:
		if u != nil {
			var pt point
			pt.X, pt.Y = int32(lParam&0xFFFF), int32((lParam>>16)&0xFFFF)
			pScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
			u.mouseMove(pt.X, pt.Y)
		}
		return 0
	case wmMouseLeave:
		if u != nil {
			u.tracking = false
			if u.hover != "" {
				u.hover = ""
				u.invalidate()
			}
		}
		return 0
	case wmLButtonDown:
		if u != nil {
			x, y := int32(lParam&0xFFFF), int32((lParam>>16)&0xFFFF)
			h := u.hitAt(x, y)
			u.pressed = h.id
			if h.id != "" {
				pSetCapture.Call(hwnd)
				u.invalidate()
			}
		}
		return 0
	case wmLButtonUp:
		if u != nil {
			x, y := int32(lParam&0xFFFF), int32((lParam>>16)&0xFFFF)
			p := u.pressed
			u.pressed = ""
			pReleaseCapture.Call()
			if p != "" {
				h := u.hitAt(x, y)
				if h.id == p {
					u.click(x, y)
				}
				u.invalidate()
			}
		}
		return 0
	case wmCaptureChanged:
		if u != nil && u.pressed != "" {
			u.pressed = ""
			u.invalidate()
		}
		return 0
	case wmDpiChanged:
		if u != nil {
			u.dpi = uint32(wParam & 0xFFFF)
			u.scale = float64(u.dpi) / 96.0
			u.buildFonts()
			pMoveWin(hwnd, 0, 0, u.s(designW), u.s(designH))
			fitWindow(hwnd, u)
			u.invalidate()
		}
		return 0
	case wmClose:
		saveWindowPos(hwnd)
		pKillTimer.Call(hwnd, timerPoll)
		pPostQuitMessage.Call(0)
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

func saveWindowPos(hwnd uintptr) {
	var r rect
	pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	logf("window closed at %d,%d %dx%d", r.Left, r.Top, r.w(), r.h())
}

/* ---------------- 交互 ---------------- */

func (u *ui) hitAt(x, y int32) hit {
	for _, h := range u.hits {
		if x >= h.r.Left && x < h.r.Right && y >= h.r.Top && y < h.r.Bottom {
			return h
		}
	}
	return hit{}
}

func (u *ui) toastNow(msg string) {
	u.toast = msg
	u.toastAt = time.Now()
	u.invalidate()
}

func (u *ui) mouseMove(x, y int32) {
	u.lastMouse = point{X: x, Y: y}
	if !u.tracking {
		u.tracking = true
		tme := trackMouseEvent{CbSize: uint32(unsafe.Sizeof(trackMouseEvent{})), DwFlags: tmeLeave}
		tme.HwndTrack = u.hwnd
		pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
	}
	id := u.hitAt(x, y).id
	if id != u.hover {
		u.hover = id
		u.invalidate()
	}
	if h := u.hitAt(x, y); h.id != "" && h.hand {
		pSetCursor.Call(mustCursor(idcHand))
	} else {
		pSetCursor.Call(mustCursor(idcArrow))
	}
}

func (u *ui) click(x, y int32) {
	h := u.hitAt(x, y)
	switch {
	case h.id == "theme":
		appThemeMode = cycleTheme(appThemeMode)
		saveThemeMode(appThemeMode)
		u.dark = applyTheme(u.hwnd)
		u.toastNow("外观：" + themeLabel(appThemeMode))
	case h.id == "copy":
		if clipSet(phoneURL()) {
			u.toastNow("地址已复制")
		} else {
			u.toastNow("复制失败，手动选一下吧")
		}
	case h.id == "newcode":
		if askYesNo(appTitle, "换一个配对码？\n已经连上的手机需要重新配对。") {
			regenerateToken()
			u.toastNow("配对码已更换")
		}
	case len(h.id) > 4 && h.id[:4] == "ip: ":
		if clipSet(h.id[4:]) {
			u.toastNow("已复制 " + h.id[4:])
		}
	case h.id == "logfile":
		openURL(logPath())
	}
}

func (u *ui) invalidate() {
	pInvalidateRect.Call(u.hwnd, 0, 1)
}

// tick 每 1.2 秒看一次状态，变了才重绘，省得一直闪
func (u *ui) tick() {
	if appThemeMode == modeSystem {
		if dark := !systemPrefersLight(); dark != u.dark {
			u.dark = applyTheme(u.hwnd)
			u.invalidate()
		}
	}
	if u.toast != "" && time.Since(u.toastAt) > 1500*time.Millisecond {
		u.toast = ""
		u.invalidate()
		return
	}
	conn, ip, ago := clientState()
	lg := logsSnapshot()
	key := fmt.Sprintf("%v|%s|%s|%s|%d|%v|%d|%s", conn, ip, ago, token(), phonePort, fwOK, len(lg), currentLanIP())
	if key != u.lastKey {
		u.lastKey = key
		u.invalidate()
	}
}
