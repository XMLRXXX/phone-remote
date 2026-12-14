//go:build windows

package main

import (
	"syscall"
	"time"
)

const backendName = "windows"

var (
	user32      = syscall.NewLazyDLL("user32.dll")
	procMouse   = user32.NewProc("mouse_event")
	procKeybd   = user32.NewProc("keybd_event")
	procSetPos  = user32.NewProc("SetCursorPos")
	procMetric  = user32.NewProc("GetSystemMetrics")
	procDPIAwar = user32.NewProc("SetProcessDPIAware")
)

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
	"pageup":   {0x21, 0x49, true},
	"pagedown": {0x22, 0x51, true},
	"home":     {0x24, 0x47, true},
	"end":      {0x23, 0x4F, true},
	"f11":      {0x7A, 0x57, false},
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
	procMouse.Call(0x0001, uintptr(int32(dx)), uintptr(int32(dy)), 0, 0)
}

func clickOut() {
	procMouse.Call(0x0002, 0, 0, 0, 0)
	procMouse.Call(0x0004, 0, 0, 0, 0)
}

func screenSize() (int, int) {
	w, _, _ := procMetric.Call(0)
	h, _, _ := procMetric.Call(1)
	return int(w), int(h)
}

// clickAt 按比例把点映射到屏幕像素；fx/fy 取值 0~1
func clickAt(fx, fy float64) {
	w, h := screenSize()
	if w <= 0 || h <= 0 {
		return
	}
	x := int(fx * float64(w))
	y := int(fy * float64(h))
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x > w-1 {
		x = w - 1
	}
	if y > h-1 {
		y = h - 1
	}
	procSetPos.Call(uintptr(x), uintptr(y))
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
