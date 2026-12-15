//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

// 数据目录、日志、单实例这些跟界面画法无关的东西，原生化以后原样保留。

var mutexHandle uintptr

// 托盘那边沿用了 u32 / k32 的短名字，这里给个别名，别改那边已经跑通的代码
var (
	u32 = user32
	k32 = kernel32
)

func dataDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	d := filepath.Join(base, "TinyTools", appID)
	_ = os.MkdirAll(d, 0o755)
	return d
}

func logPath() string { return filepath.Join(dataDir(), "run.log") }

func logf(format string, a ...any) {
	line := fmt.Sprintf("%s  %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, a...))
	if f, err := os.OpenFile(logPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		_, _ = f.WriteString(line)
		_ = f.Close()
	}
}

// singleInstance 第一个进程拿到互斥体返回 true，后开的返回 false
func singleInstance() bool {
	name, _ := syscall.UTF16PtrFromString(`Local\TinyTools_` + appID)
	h, _, err := pCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return true
	}
	if errno, ok := err.(syscall.Errno); ok && errno == 183 {
		return false
	}
	mutexHandle = h
	return true
}

// activateExisting 把已经开着的窗口叫到前面
func activateExisting() bool {
	h, _, _ := pFindWindowW.Call(0, uintptr(unsafe.Pointer(utf16p(appTitle))))
	if h == 0 {
		return false
	}
	pShowWindow.Call(h, swRestore)
	pSetForegroundWnd.Call(h)
	return true
}

func osTouchDpiAware() {
	// 让系统别做位图拉伸：窗口按物理像素画，字体清晰
	if p := user32.NewProc("SetProcessDpiAwarenessContext"); p.Find() == nil {
		p.Call(uintptr(^uintptr(3))) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = -4
	}
}