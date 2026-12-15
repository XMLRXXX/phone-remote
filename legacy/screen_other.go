//go:build !windows

package main

import "errors"

type winRect struct{ L, T, R, B int32 }

func grabMonitor(idx, maxW, quality int) ([]byte, error) {
	return nil, errors.New("仅 Windows 支持看屏幕")
}

func grabJPEG(maxW, quality int) ([]byte, error) {
	return nil, errors.New("仅 Windows 支持看屏幕")
}

func monitors() []winRect { return nil }

func shotRect() winRect { return winRect{} }

func setViewMon(i int) {}

func screenOK() bool { return false }