//go:build !windows

package app

// runShot 只在 Windows 原生构建里可用；其他平台保留空实现，方便在 Linux 上跑单测。
func runShot(string) {}
