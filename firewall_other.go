//go:build !windows

package main

func tryAddFirewallRule(port int) bool { return true }
