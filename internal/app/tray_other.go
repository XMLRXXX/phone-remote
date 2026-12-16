//go:build !windows

package app

func startTray() {}

func copyText(s string) bool { return false }

func showMainWindow() {}

func refreshTrayTip() {}
