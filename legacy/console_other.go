//go:build !windows

package main

func setConsoleTitle(s string) {}

func onWindowsConsole() bool { return false }
