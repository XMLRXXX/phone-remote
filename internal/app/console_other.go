//go:build !windows

package app

func setConsoleTitle(s string) {}

func onWindowsConsole() bool { return false }
