package app

import (
	"math"
	"testing"
)

func TestThemeCycleAndLabels(t *testing.T) {
	if parseThemeMode("") != modeSystem || parseThemeMode("light") != modeLight || parseThemeMode("dark") != modeDark {
		t.Fatal("parseThemeMode mismatch")
	}
	steps := []themeMode{modeSystem, modeLight, modeDark, modeSystem}
	for i := 0; i < 3; i++ {
		if got := cycleTheme(steps[i]); got != steps[i+1] {
			t.Fatalf("cycleTheme(%s)=%s want %s", steps[i], got, steps[i+1])
		}
	}
	if themeLabel(modeSystem) != "跟随系统" || themeLabel(modeLight) != "浅色" || themeLabel(modeDark) != "深色" {
		t.Fatal("theme labels mismatch")
	}
}

func TestResolveTheme(t *testing.T) {
	if th, dark := resolveTheme(modeLight, false); th != lightTheme || dark {
		t.Fatal("light mode should stay light")
	}
	if th, dark := resolveTheme(modeDark, true); th != darkTheme || !dark {
		t.Fatal("dark mode should stay dark")
	}
	if th, dark := resolveTheme(modeSystem, true); th != lightTheme || dark {
		t.Fatal("system+light should use light theme")
	}
	if th, dark := resolveTheme(modeSystem, false); th != darkTheme || !dark {
		t.Fatal("system+dark should use dark theme")
	}
}

func luminance(c uint32) float64 {
	ch := func(v uint32) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(c&0xFF) + 0.7152*ch((c>>8)&0xFF) + 0.0722*ch((c>>16)&0xFF)
}

func contrast(a, b uint32) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func TestThemeContrast(t *testing.T) {
	for name, th := range map[string]theme{"light": lightTheme, "dark": darkTheme} {
		for _, bg := range []uint32{th.bg, th.surface, th.surface2} {
			if c := contrast(th.text, bg); c < 7 {
				t_Fatalf(t, "%s primary text contrast %.2f < 7", name, c)
			}
			if c := contrast(th.muted, bg); c < 4.5 {
				t_Fatalf(t, "%s secondary text contrast %.2f < 4.5", name, c)
			}
		}
		if c := contrast(th.onAccent, th.accentFill); c < 4.5 {
			t_Fatalf(t, "%s onAccent contrast %.2f < 4.5", name, c)
		}
		if c := contrast(th.accent, th.surface); c < 3 {
			t_Fatalf(t, "%s accent contrast %.2f < 3", name, c)
		}
	}
}

func t_Fatalf(t *testing.T, format string, args ...any) {
	t.Helper()
	t.Fatalf(format, args...)
}
