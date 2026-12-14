//go:build windows

package main

import (
	"os/exec"
	"strconv"
	"syscall"
)

// tryAddFirewallRule 尝试自动放行端口；没有管理员权限时会失败，返回 false
func tryAddFirewallRule(port int) bool {
	// 先清掉同名旧规则：以前每次换端口就多堆一条，跑几次能攒出一串
	del := exec.Command("netsh", "advfirewall", "firewall", "delete", "rule", "name=PhoneRemote")
	del.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = del.Run()

	args := []string{
		"advfirewall", "firewall", "add", "rule",
		"name=PhoneRemote", "dir=in", "action=allow",
		"protocol=TCP", "localport=" + strconv.Itoa(port),
	}
	cmd := exec.Command("netsh", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		return false
	}
	return true
}
