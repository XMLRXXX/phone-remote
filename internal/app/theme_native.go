//go:build windows

package app

import (
	"os"
	"path/filepath"
	"strings"
)

// appThemeMode 是用户在顶栏选的外观偏好；实际绘制用解析后的 th。
var appThemeMode = modeSystem

func themePrefPath() string { return filepath.Join(dataDir(), "theme.txt") }

func loadThemeMode() themeMode {
	b, err := os.ReadFile(themePrefPath())
	if err != nil {
		return modeSystem
	}
	return parseThemeMode(strings.TrimSpace(string(b)))
}

func saveThemeMode(m themeMode) {
	_ = os.WriteFile(themePrefPath(), []byte(string(m)+"\n"), 0o644)
}

// applyTheme 解析当前偏好并刷新标题栏；返回是否处于深色。
func applyTheme(hwnd uintptr) bool {
	t, dark := resolveTheme(appThemeMode, systemPrefersLight())
	th = t
	setDarkTitleBar(hwnd, dark)
	return dark
}
