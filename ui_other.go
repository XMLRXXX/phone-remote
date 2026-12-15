//go:build !windows

package main

import (
	"fmt"
	"time"
)

func messageBox(title, text string) { fmt.Println(title + ": " + text) }

func dataDir() string { return "" }

func logPath() string { return "" }

func logf(format string, a ...any) { fmt.Printf(format+"\n", a...) }

func singleInstance() bool { return true }

func activateExisting() bool { return false }

// runUI 在非 Windows 上只是把地址打出来，方便在别的系统上跑服务端调试
func runUI() {
	fmt.Println(phoneURL())
	time.Sleep(time.Hour)
}
