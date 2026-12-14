//go:build !windows

package main

import (
	"os/exec"
	"strings"
)

const backendName = "其它系统(仅调试)"

func run(args ...string) {
	if len(args) == 0 {
		return
	}
	c := exec.Command("xdotool", args...)
	_ = c.Run()
}

func wheelOut(delta int) {
	if delta > 0 {
		run("click", "4")
	} else {
		run("click", "5")
	}
}

func moveOut(dx, dy int) {
	run("mousemove_relative", "--", itoa(dx), itoa(dy))
}

func clickOut() {
	run("click", "1")
}

func clipGet() string {
	out, err := exec.Command("xclip", "-selection", "clipboard", "-o").Output()
	if err != nil {
		return ""
	}
	return string(out)
}

func clipSet(t string) bool {
	c := exec.Command("xclip", "-selection", "clipboard")
	c.Stdin = strings.NewReader(t)
	return c.Run() == nil
}

func doubleClick()      { run("click", "--repeat", "2", "--delay", "60", "1") }
func mouseDown()        { run("mousedown", "1") }
func mouseUp()          { run("mouseup", "1") }
func touchPointer()     {}
func forceUpIfStale()   {}

func moveAbsTo(fx, fy float64) {
	run("mousemove", itoa(int(fx*1920)), itoa(int(fy*1080)))
}

func clickAt(fx, fy float64) {
	run("mousemove", itoa(int(fx*1920)), itoa(int(fy*1080)))
	run("click", "1")
}

func keyOut(combo string) {
	m := map[string]string{"space": "space", "up": "Up", "down": "Down",
		"left": "Left", "right": "Right", "comma": "comma", "period": "period",
		"shift": "shift", "f": "f", "enter": "Return", "esc": "Escape",
		"pageup": "Prior", "pagedown": "Next", "home": "Home", "end": "End",
		"f11": "F11", "tab": "Tab"}
	var args []string
	cur := ""
	push := func() {
		if cur == "" {
			return
		}
		if v, ok := m[cur]; ok {
			args = append(args, v)
		} else {
			args = append(args, cur)
		}
		cur = ""
	}
	for i := 0; i <= len(combo); i++ {
		if i == len(combo) || combo[i] == '+' {
			push()
			continue
		}
		cur += string(combo[i])
	}
	run(append([]string{"key", "--clearmodifiers"}, args...)...)
}

// textOut 在非 Windows 上只是尽力而为
func textOut(s string) {
	if s == "" {
		return
	}
	run("type", "--clearmodifiers", s)
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b []byte
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	if neg {
		return "-" + string(b)
	}
	return string(b)
}
