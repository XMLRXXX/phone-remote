//go:build windows

package main

import "syscall"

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

func onWindowsConsole() bool { return true }
