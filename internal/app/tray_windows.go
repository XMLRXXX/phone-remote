//go:build windows

package app

import (
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	nimAdd     = 0
	nimModify  = 1
	nimDelete  = 2
	nifMessage = 0x1
	nifIcon    = 0x2
	nifTip     = 0x4
	nifInfo    = 0x10

	trayMsg     = 0x8000 + 17 // WM_APP+17
	wmLButtonUp = 0x0202
	wmRButtonUp = 0x0205
	wmCommand   = 0x0111
	wmNull      = 0x0000

	mfString       = 0x0000
	mfSeparator    = 0x0800
	tpmRightButton = 0x0002
	tpmBottomAlign = 0x0020

	cmdShow    = 1001
	cmdCopy    = 1002
	cmdNewCode = 1003
	cmdExit    = 1004

	imageIcon     = 1
	lrDefaultSize = 0x0040
	idApp         = 32512
)

type notifyIconData struct {
	CBSize            uint32
	HWnd              uintptr
	UID               uint32
	UFlags            uint32
	UCallbackMessage  uint32
	HIcon             uintptr
	SzTip             [128]uint16
	DwState           uint32
	DwStateMask       uint32
	SzInfo            [256]uint16
	UTimeoutOrVersion uint32
	SzInfoTitle       [64]uint16
	DwInfoFlags       uint32
	GuidItem          [16]byte
	HBalloonIcon      uintptr
}

type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type point struct{ X, Y int32 }

type winMsg struct {
	HWnd     uintptr
	Message  uint32
	WParam   uintptr
	LParam   uintptr
	Time     uint32
	Pt       point
	LPrivate uint32
}

var (
	shell32           = syscall.NewLazyDLL("shell32.dll")
	pShellNotifyIcon  = shell32.NewProc("Shell_NotifyIconW")
	pCreatePopupMenu  = u32.NewProc("CreatePopupMenu")
	pAppendMenuW      = u32.NewProc("AppendMenuW")
	pTrackPopupMenu   = u32.NewProc("TrackPopupMenu")
	pDestroyMenu      = u32.NewProc("DestroyMenu")
	pGetCursorPos     = u32.NewProc("GetCursorPos")
	pSetForeground    = u32.NewProc("SetForegroundWindow")
	pPostMessage      = u32.NewProc("PostMessageW")
	pRegisterClassEx  = u32.NewProc("RegisterClassExW")
	pCreateWindowEx   = u32.NewProc("CreateWindowExW")
	pDefWindowProc    = u32.NewProc("DefWindowProcW")
	pGetMessage       = u32.NewProc("GetMessageW")
	pTranslateMessage = u32.NewProc("TranslateMessage")
	pDispatchMessage  = u32.NewProc("DispatchMessageW")
	pLoadImage        = u32.NewProc("LoadImageW")
	pLoadIcon         = u32.NewProc("LoadIconW")
	pOpenClipboard    = u32.NewProc("OpenClipboard")
	pCloseClipboard   = u32.NewProc("CloseClipboard")
	pEmptyClipboard   = u32.NewProc("EmptyClipboard")
	pSetClipboardData = u32.NewProc("SetClipboardData")

	pGlobalAlloc  = k32.NewProc("GlobalAlloc")
	pGlobalLock   = k32.NewProc("GlobalLock")
	pGlobalUnlock = k32.NewProc("GlobalUnlock")
	pGetModule    = k32.NewProc("GetModuleHandleW")

	trayHWND     uintptr
	trayOK       bool
	trayNID      notifyIconData
	trayCallback uintptr
	trayClass    = "PhoneRemoteTrayWnd"
)

func utf16z(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func loadAppIcon() uintptr {
	hInst, _, _ := pGetModule.Call(0)
	if hInst != 0 {
		for _, id := range []uintptr{1, 2} {
			if h, _, _ := pLoadImage.Call(hInst, id, imageIcon, 0, 0, lrDefaultSize); h != 0 {
				return h
			}
		}
	}
	h, _, _ := pLoadIcon.Call(0, idApp)
	return h
}

func startTray() {
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		trayLoop()
	}()
}

func trayLoop() {
	hInst, _, _ := pGetModule.Call(0)
	cls := utf16z(trayClass)

	wc := wndClassEx{
		LpfnWndProc:   syscall.NewCallback(trayWndProc),
		HInstance:     hInst,
		LpszClassName: cls,
	}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	trayCallback = wc.LpfnWndProc

	if r, _, err := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		logf("tray: RegisterClassEx failed: %v", err)
		return
	}

	// 普通隐藏窗口：消息窗口（HWND_MESSAGE）收不到任务栏通知区的鼠标消息，别用
	hwnd, _, err := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(utf16z("PhoneRemoteTray"))),
		0, 0, 0, 0, 0, 0, 0, hInst, 0)
	if hwnd == 0 {
		logf("tray: CreateWindowEx failed: %v", err)
		return
	}
	trayHWND = hwnd

	trayNID = notifyIconData{
		HWnd:             hwnd,
		UID:              1,
		UFlags:           nifMessage | nifIcon | nifTip,
		UCallbackMessage: trayMsg,
		HIcon:            loadAppIcon(),
	}
	trayNID.CBSize = uint32(unsafe.Sizeof(trayNID))
	copy(trayNID.SzTip[:], syscall.StringToUTF16(trayTip()))
	updateTrayIcon(nimAdd)
	logf("tray: icon added")

	var m winMsg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func trayTip() string {
	v := version
	if len(v) > 12 {
		v = v[:12]
	}
	return "PhoneRemote v" + v + " · " + phoneURL()
}

func refreshTrayTip() {
	updateTrayIcon(nimModify)
}

func updateTrayIcon(action uintptr) {
	if trayNID.HWnd == 0 {
		return
	}
	copy(trayNID.SzTip[:], syscall.StringToUTF16(trayTip()))
	r, _, _ := pShellNotifyIcon.Call(action, uintptr(unsafe.Pointer(&trayNID)))
	if action == nimAdd {
		trayOK = r != 0
		if !trayOK {
			logf("tray: Shell_NotifyIcon failed")
		}
	}
}

func trayWndProc(hwnd, msg, wp, lp uintptr) uintptr {
	switch msg {
	case trayMsg:
		switch lp {
		case wmLButtonUp:
			showMainWindow()
		case wmRButtonUp:
			trayMenu(hwnd)
		}
		return 0
	case wmCommand:
		switch wp & 0xffff {
		case cmdShow:
			showMainWindow()
		case cmdCopy:
			if copyText(phoneURL()) {
				addLog("已复制手机地址到剪贴板")
			}
		case cmdNewCode:
			t := regenerateToken()
			updateTrayIcon(1) // NIM_MODIFY 刷一下 tip
			balloon("配对码已更换", "新配对码："+t)
		case cmdExit:
			updateTrayIcon(nimDelete)
			logf("exit from tray")
			os.Exit(0)
		}
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wp, lp)
	return r
}

func trayMenu(hwnd uintptr) {
	h, _, _ := pCreatePopupMenu.Call()
	if h == 0 {
		return
	}
	defer pDestroyMenu.Call(h)

	appendItem(h, mfString, cmdShow, "打开界面")
	appendItem(h, mfString, cmdCopy, "复制手机地址")
	appendItem(h, mfString, cmdNewCode, "换一个配对码")
	appendItem(h, mfSeparator, 0, "")
	appendItem(h, mfString, cmdExit, "退出")

	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForeground.Call(hwnd)
	pTrackPopupMenu.Call(h, tpmRightButton|tpmBottomAlign, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0)
	pPostMessage.Call(hwnd, wmNull, 0, 0)
}

func appendItem(hmenu, flags, id uintptr, text string) {
	var tp uintptr
	if text != "" {
		tp = uintptr(unsafe.Pointer(utf16z(text)))
	}
	pAppendMenuW.Call(hmenu, flags, id, tp)
}

func showMainWindow() {
	if mainWindow == 0 {
		return
	}
	u32.NewProc("ShowWindow").Call(mainWindow, 9) // SW_RESTORE
	u32.NewProc("SetForegroundWindow").Call(mainWindow)
}

func balloon(title, text string) {
	n := trayNID
	n.UFlags |= nifInfo
	n.SzInfoTitle = [64]uint16{}
	n.SzInfo = [256]uint16{}
	copy(n.SzInfoTitle[:], syscall.StringToUTF16(title))
	copy(n.SzInfo[:], syscall.StringToUTF16(text))
	n.DwInfoFlags = 1                                     // NIIF_INFO
	pShellNotifyIcon.Call(1, uintptr(unsafe.Pointer(&n))) // NIM_MODIFY
}

func copyText(s string) bool {
	if r, _, _ := pOpenClipboard.Call(0); r == 0 {
		return false
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()

	u, err := syscall.UTF16FromString(s)
	if err != nil {
		return false
	}
	h, _, _ := pGlobalAlloc.Call(0x0042, uintptr(len(u)*2)) // GMEM_MOVEABLE
	if h == 0 {
		return false
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		return false
	}
	dst := unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(u))
	copy(dst, u)
	pGlobalUnlock.Call(h)
	if r, _, _ := pSetClipboardData.Call(13, h); r == 0 { // CF_UNICODETEXT
		return false
	}
	return true
}
