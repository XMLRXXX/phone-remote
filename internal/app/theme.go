package app

// 统一桌面主题：Apple HIG 纸面层级 + Spotify Desktop 的克制中性色。
// 颜色与 MusicSorter 2.7.0 同源，TinyTools 四个 GDI 工具各自维护一份。

type themeMode string

const (
	modeSystem themeMode = "system"
	modeLight  themeMode = "light"
	modeDark   themeMode = "dark"
)

type theme struct {
	// 纸面层级
	bg       uint32 // 窗口底
	surface  uint32 // 主卡片 / 面板
	surface2 uint32 // 内嵌区域 / 分组底
	hover    uint32 // 悬停底色
	active   uint32 // 按下底色
	line     uint32 // 分割线 / 描边

	// 文字
	text   uint32 // 主文字
	muted  uint32 // 次文字
	muted2 uint32 // 次文字（值 / 说明）
	muted3 uint32 // 三级弱提示

	// 品牌蓝与语义色
	accent      uint32 // 链接 / 焦点 / 描边
	accentFill  uint32 // 主按钮实心
	accentHover uint32 // 主按钮悬停
	onAccent    uint32 // 主按钮文字
	accentSoft  uint32 // 浅蓝底（编号 / 选中）
	accent2     uint32 // 轻强调（图标）
	ink         uint32 // 兼容旧字段：浅蓝底上的深色
	ok          uint32
	warn        uint32
	bad         uint32

	toastBg   uint32
	toastText uint32
}

func rgb(r, g, b byte) uint32 { return uint32(r) | uint32(g)<<8 | uint32(b)<<16 }

var lightTheme = theme{
	bg:          rgb(0xF5, 0xF5, 0xF7),
	surface:     rgb(0xFF, 0xFF, 0xFF),
	surface2:    rgb(0xFA, 0xFA, 0xFC),
	hover:       rgb(0xF0, 0xF1, 0xF4),
	active:      rgb(0xE8, 0xE9, 0xED),
	line:        rgb(0xDD, 0xDD, 0xE3),
	text:        rgb(0x1D, 0x1D, 0x1F),
	muted:       rgb(0x6E, 0x6E, 0x73),
	muted2:      rgb(0x55, 0x55, 0x5A),
	muted3:      rgb(0x8E, 0x8E, 0x93),
	accent:      rgb(0x0A, 0x84, 0xFF),
	accentFill:  rgb(0x00, 0x66, 0xCC),
	accentHover: rgb(0x00, 0x71, 0xE3),
	onAccent:    rgb(0xFF, 0xFF, 0xFF),
	accentSoft:  rgb(0xE7, 0xF2, 0xFF),
	accent2:     rgb(0x2A, 0x96, 0xFF),
	ink:         rgb(0x06, 0x3A, 0x7A),
	ok:          rgb(0x24, 0x8A, 0x3D),
	warn:        rgb(0xB2, 0x50, 0x00),
	bad:         rgb(0xD7, 0x00, 0x15),
	toastBg:     rgb(0x1D, 0x1D, 0x1F),
	toastText:   rgb(0xFF, 0xFF, 0xFF),
}

var darkTheme = theme{
	bg:          rgb(0x0D, 0x0D, 0x10),
	surface:     rgb(0x18, 0x18, 0x1C),
	surface2:    rgb(0x20, 0x20, 0x24),
	hover:       rgb(0x24, 0x24, 0x28),
	active:      rgb(0x2C, 0x2C, 0x30),
	line:        rgb(0x30, 0x30, 0x36),
	text:        rgb(0xF5, 0xF5, 0xF7),
	muted:       rgb(0xA1, 0xA1, 0xA6),
	muted2:      rgb(0xC7, 0xC7, 0xCC),
	muted3:      rgb(0x86, 0x86, 0x8C),
	accent:      rgb(0x40, 0x9C, 0xFF),
	accentFill:  rgb(0x40, 0x9C, 0xFF),
	accentHover: rgb(0x5A, 0xAE, 0xFF),
	onAccent:    rgb(0x06, 0x12, 0x1F),
	accentSoft:  rgb(0x13, 0x28, 0x3E),
	accent2:     rgb(0x64, 0xAE, 0xFF),
	ink:         rgb(0x06, 0x12, 0x1F),
	ok:          rgb(0x30, 0xD1, 0x58),
	warn:        rgb(0xFF, 0x9F, 0x0A),
	bad:         rgb(0xFF, 0x45, 0x3A),
	toastBg:     rgb(0xF5, 0xF5, 0xF7),
	toastText:   rgb(0x1D, 0x1D, 0x1F),
}

// th 是当前绘制使用的主题；切换深浅色时整体替换。
var th = lightTheme

func parseThemeMode(s string) themeMode {
	switch s {
	case "light":
		return modeLight
	case "dark":
		return modeDark
	default:
		return modeSystem
	}
}

// cycleTheme 顶栏外观按钮的顺序：跟随系统 → 浅色 → 深色 → 跟随系统。
func cycleTheme(m themeMode) themeMode {
	switch m {
	case modeSystem:
		return modeLight
	case modeLight:
		return modeDark
	default:
		return modeSystem
	}
}

func themeLabel(m themeMode) string {
	switch m {
	case modeLight:
		return "浅色"
	case modeDark:
		return "深色"
	default:
		return "跟随系统"
	}
}

func resolveTheme(m themeMode, systemLight bool) (theme, bool) {
	switch m {
	case modeLight:
		return lightTheme, false
	case modeDark:
		return darkTheme, true
	default:
		if systemLight {
			return lightTheme, false
		}
		return darkTheme, true
	}
}
