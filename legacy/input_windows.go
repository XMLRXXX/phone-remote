//go:build windows

package main

import (
	"encoding/binary"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

const backendName = "windows"

var (
	user32        = syscall.NewLazyDLL("user32.dll")
	procMouse     = user32.NewProc("mouse_event")
	procKeybd     = user32.NewProc("keybd_event")
	procSendInput = user32.NewProc("SendInput")
	procSetPos    = user32.NewProc("SetCursorPos")
	procMetric    = user32.NewProc("GetSystemMetrics")
	procDPIAwar   = user32.NewProc("SetProcessDPIAware")

	procForeground = user32.NewProc("GetForegroundWindow")
	procIsZoomed   = user32.NewProc("IsZoomed")
	procShowWindow = user32.NewProc("ShowWindow")

	procOpenClip  = user32.NewProc("OpenClipboard")
	procCloseClip = user32.NewProc("CloseClipboard")
	procEmptyClip = user32.NewProc("EmptyClipboard")
	procGetClip   = user32.NewProc("GetClipboardData")
	procSetClip   = user32.NewProc("SetClipboardData")
	procGlobalAlloc  = kernel32.NewProc("GlobalAlloc")
	procGlobalLock   = kernel32.NewProc("GlobalLock")
	procGlobalUnlock = kernel32.NewProc("GlobalUnlock")
	procGlobalFree   = kernel32.NewProc("GlobalFree")
)

// ---------- 剪贴板 ----------

const cfUnicodeText = 13

func openClip(retries int) bool {
	for i := 0; i < retries; i++ {
		if r, _, _ := procOpenClip.Call(0); r != 0 {
			return true
		}
		time.Sleep(30 * time.Millisecond) // 别的程序正占着，等一下再试
	}
	return false
}

// clipGet 把电脑剪贴板里的文字读出来
func clipGet() string {
	if !openClip(8) {
		return ""
	}
	defer procCloseClip.Call()
	h, _, _ := procGetClip.Call(cfUnicodeText)
	if h == 0 {
		return ""
	}
	p, _, _ := procGlobalLock.Call(h)
	if p == 0 {
		return ""
	}
	defer procGlobalUnlock.Call(h)
	n := 0
	for n < 2000000 {
		if *(*uint16)(unsafe.Pointer(p + uintptr(n*2))) == 0 {
			break
		}
		n++
	}
	if n == 0 {
		return ""
	}
	buf := unsafe.Slice((*uint16)(unsafe.Pointer(p)), n)
	return string(utf16.Decode(buf))
}

// clipSet 写电脑剪贴板
func clipSet(text string) bool {
	u := utf16.Encode([]rune(text))
	u = append(u, 0)
	size := len(u) * 2
	h, _, _ := procGlobalAlloc.Call(0x0042, uintptr(size)) // GMEM_MOVEABLE|GMEM_ZEROINIT
	if h == 0 {
		return false
	}
	p, _, _ := procGlobalLock.Call(h)
	if p == 0 {
		procGlobalFree.Call(h)
		return false
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(u)), u)
	procGlobalUnlock.Call(h)

	if !openClip(8) {
		procGlobalFree.Call(h)
		return false
	}
	defer procCloseClip.Call()
	procEmptyClip.Call()
	if r, _, _ := procSetClip.Call(cfUnicodeText, h); r == 0 {
		procGlobalFree.Call(h)
		return false
	}
	return true // 交出去的内存归系统，不要再释放
}

func init() {
	// 不做 DPI 感知的话，125% 缩放下抓屏和点击坐标都会错位
	procDPIAwar.Call()
}

type keyDef struct {
	vk   uint16
	scan uint16
	ext  bool
}

// 全部带扫描码：Chromium / Electron 认的是扫描码，只给 VK 容易变成小键盘数字
var keys = map[string]keyDef{
	"space":    {0x20, 0x39, false},
	"enter":    {0x0D, 0x1C, false},
	"esc":      {0x1B, 0x01, false},
	"tab":      {0x0F, 0x0F, false},
	"up":       {0x26, 0x48, true},
	"down":     {0x28, 0x50, true},
	"left":     {0x25, 0x4B, true},
	"right":    {0x27, 0x4D, true},
	"shift":    {0x10, 0x2A, false},
	"ctrl":     {0x11, 0x1D, false},
	"alt":      {0x12, 0x38, false},
	"comma":    {0xBC, 0x33, false},
	"period":   {0xBE, 0x34, false},
	"volumeup":   {0xAF, 0x00, false},
	"volumedown": {0xAE, 0x00, false},
	"mute":       {0xAD, 0x00, false},
	"playpause":  {0xB3, 0x00, false},
	"nexttrack":  {0xB0, 0x00, false},
	"prevtrack":  {0xB1, 0x00, false},
	"pageup":   {0x21, 0x49, true},
	"pagedown": {0x22, 0x51, true},
	"home":     {0x24, 0x47, true},
	"end":      {0x23, 0x4F, true},
	"f11":      {0x7A, 0x57, false},
	"f5":       {0x74, 0x3F, false},
	"win":      {0x5B, 0x5B, true},
	"a":        {0x41, 0x1E, false},
	"d":        {0x44, 0x20, false},
	"s":        {0x53, 0x1F, false},
	"v":        {0x56, 0x2F, false},
	"w":        {0x57, 0x11, false},
	"x":        {0x58, 0x2D, false},
	"f":        {0x46, 0x21, false},
	"z":        {0x5A, 0x2C, false},
	"b":        {0x42, 0x30, false},
	"c":        {0x43, 0x2E, false},
}

func wheelOut(delta int) {
	if delta == 0 {
		return
	}
	procMouse.Call(0x0800, 0, 0, uintptr(int32(delta)), 0)
}

func moveOut(dx, dy int) {
	if dx == 0 && dy == 0 {
		return
	}
	touchPointer()
	procMouse.Call(0x0001, uintptr(int32(dx)), uintptr(int32(dy)), 0, 0)
}

func clickOut() {
	procMouse.Call(0x0002, 0, 0, 0, 0)
	procMouse.Call(0x0004, 0, 0, 0, 0)
}

// 双击：两次完整点击，间隔要小于系统的双击判定时间
func doubleClick() {
	clickOut()
	time.Sleep(60 * time.Millisecond)
	clickOut()
}

// 按住不放 / 松开，手机那边就是一个"真的左键"，能拖着窗口和滚动条走
var (
	leftDown int32
	lastMsg  int64
)

func touchPointer() { atomic.StoreInt64(&lastMsg, time.Now().UnixNano()) }

func mouseDown() {
	atomic.StoreInt64(&lastMsg, time.Now().UnixNano())
	if !atomic.CompareAndSwapInt32(&leftDown, 0, 1) {
		return
	}
	procMouse.Call(0x0002, 0, 0, 0, 0)
}

func mouseUp() {
	atomic.StoreInt64(&lastMsg, time.Now().UnixNano())
	if atomic.SwapInt32(&leftDown, 0) == 0 {
		return
	}
	procMouse.Call(0x0004, 0, 0, 0, 0)
}

// forceUpIfStale 手机上划走了、断网了，左键不能一直按着
func forceUpIfStale() {
	if atomic.LoadInt32(&leftDown) == 0 {
		return
	}
	if time.Since(time.Unix(0, atomic.LoadInt64(&lastMsg))) > 4*time.Second {
		mouseUp()
	}
}

func screenSize() (int, int) {
	w, _, _ := procMetric.Call(0)
	h, _, _ := procMetric.Call(1)
	return int(w), int(h)
}

// toggleMaximize 把前台窗口最大化，已经最大化的就还原。对浏览器、播放器、记事本都成立
func toggleMaximize() {
	h, _, _ := procForeground.Call()
	if h == 0 {
		return
	}
	if z, _, _ := procIsZoomed.Call(h); z != 0 {
		procShowWindow.Call(h, 9) // SW_RESTORE
	} else {
		procShowWindow.Call(h, 3) // SW_MAXIMIZE
	}
}

// clickAt 按比例把点映射到「当前看的那块屏」；fx/fy 取值 0~1
func clickAt(fx, fy float64) {
	r := shotRect()
	w, h := int(r.R-r.L), int(r.B-r.T)
	x0, y0 := int(r.L), int(r.T)
	if w <= 0 || h <= 0 {
		w, h = screenSize()
		x0, y0 = 0, 0
	}
	if w <= 0 || h <= 0 {
		return
	}
	x := x0 + int(fx*float64(w))
	y := y0 + int(fy*float64(h))
	if x < x0 {
		x = x0
	}
	if y < y0 {
		y = y0
	}
	if x > x0+w-1 {
		x = x0 + w - 1
	}
	if y > y0+h-1 {
		y = y0 + h - 1
	}
	// 副屏可以落在主屏左边/上边，坐标是负数；按 32 位有符号传给 SetCursorPos
	procSetPos.Call(uintptr(uint32(int32(x))), uintptr(uint32(int32(y))))
	time.Sleep(12 * time.Millisecond)
	clickOut()
}

func pressOnce(k keyDef) {
	var downFlags, upFlags uintptr
	if k.ext {
		downFlags |= 0x0001
		upFlags |= 0x0001
	}
	procKeybd.Call(uintptr(k.vk), uintptr(k.scan), downFlags, 0)
	time.Sleep(18 * time.Millisecond)
	procKeybd.Call(uintptr(k.vk), uintptr(k.scan), upFlags|0x0002, 0)
}

func keyOut(combo string) {
	var list []keyDef
	cur := ""
	for i := 0; i <= len(combo); i++ {
		if i == len(combo) || combo[i] == '+' {
			if cur != "" {
				if c, ok := keys[cur]; ok {
					list = append(list, c)
				}
			}
			cur = ""
			continue
		}
		cur += string(combo[i])
	}
	if len(list) == 0 {
		return
	}
	// 修饰键按住 → 敲主键 → 逆序松开
	for i := 0; i < len(list)-1; i++ {
		f := uintptr(0)
		if list[i].ext {
			f |= 0x0001
		}
		procKeybd.Call(uintptr(list[i].vk), uintptr(list[i].scan), f, 0)
		time.Sleep(8 * time.Millisecond)
	}
	pressOnce(list[len(list)-1])
	for i := len(list) - 2; i >= 0; i-- {
		f := uintptr(0x0002)
		if list[i].ext {
			f |= 0x0001
		}
		procKeybd.Call(uintptr(list[i].vk), uintptr(list[i].scan), f, 0)
		time.Sleep(6 * time.Millisecond)
	}
}

// INPUT 在 amd64 上是 40 字节：4 字节类型 + 4 字节对齐 + 32 字节联合体
type winInput struct {
	Type uint32
	_    uint32
	Data [32]byte
}

func makeKeyInput(scan uint16, flags uint32) winInput {
	var in winInput
	in.Type = 1 // INPUT_KEYBOARD
	binary.LittleEndian.PutUint16(in.Data[0:], 0)    // wVk
	binary.LittleEndian.PutUint16(in.Data[2:], scan) // wScan
	binary.LittleEndian.PutUint32(in.Data[4:], flags)
	return in
}

func sendInputs(ins []winInput) {
	if len(ins) == 0 {
		return
	}
	procSendInput.Call(uintptr(len(ins)), uintptr(unsafe.Pointer(&ins[0])), unsafe.Sizeof(ins[0]))
}

// textOut 把整段文字（中文、emoji 都行）当 Unicode 事件打进当前焦点窗口，
// 绕开输入法，所以手机上打什么电脑上就出什么
func textOut(s string) {
	if s == "" {
		return
	}
	batch := make([]winInput, 0, 16)
	for _, u := range utf16.Encode([]rune(s)) {
		switch u {
		case '\n', '\r':
			if k, ok := keys["enter"]; ok {
				pressOnce(k)
			}
			continue
		}
		batch = append(batch, makeKeyInput(u, 0x0004), makeKeyInput(u, 0x0006))
		if len(batch) >= 16 {
			sendInputs(batch)
			batch = batch[:0]
			time.Sleep(4 * time.Millisecond)
		}
	}
	sendInputs(batch)
}
