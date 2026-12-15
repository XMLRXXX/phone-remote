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

func webview2Version() string { return "" }

func runUI(url string) {
	fmt.Println(url)
	time.Sleep(time.Hour)
}