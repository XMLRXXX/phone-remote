//go:build !windows

package main

import "errors"

func grabJPEG(maxW, quality int) ([]byte, error) {
	return nil, errors.New("仅 Windows 支持看屏幕")
}

func screenOK() bool { return false }
