//go:build !windows

package main

func startTray() {}

func copyText(s string) bool { return false }

func showMainWindow() {}
