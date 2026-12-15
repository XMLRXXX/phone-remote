//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	kernel32     = syscall.NewLazyDLL("kernel32.dll")
	procOutputCP = kernel32.NewProc("SetConsoleOutputCP")
	procInputCP  = kernel32.NewProc("SetConsoleCP")
)

func init() {
	// 让黑窗口能正常显示中文
	procOutputCP.Call(65001)
	procInputCP.Call(65001)
}

// setConsoleTitle 改掉黑窗口标题栏里的那一长串路径
func setConsoleTitle(s string) {
	t, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		return
	}
	kernel32.NewProc("SetConsoleTitleW").Call(uintptr(unsafe.Pointer(t)))
}

func onWindowsConsole() bool { return true }
