//go:build !windows

package app

func tryAddFirewallRule(port int) bool { return true }
