//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows/registry"
)

var (
	u32         = syscall.NewLazyDLL("user32.dll")
	k32         = syscall.NewLazyDLL("kernel32.dll")
	pMessageBox = u32.NewProc("MessageBoxW")

	mutexHandle uintptr
	origWndProc uintptr
	wndProcRef  uintptr
)

func messageBox(title, text string) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	pMessageBox.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10)
}

func dataDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	d := filepath.Join(base, "TinyTools", appID)
	_ = os.MkdirAll(d, 0o755)
	return d
}

func logPath() string { return filepath.Join(dataDir(), "run.log") }

func logf(format string, a ...any) {
	line := fmt.Sprintf("%s  %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, a...))
	if f, err := os.OpenFile(logPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		_, _ = f.WriteString(line)
		_ = f.Close()
	}
}

/* ---------------- 单实例 ---------------- */

// singleInstance 第一个进程拿到互斥体返回 true，后开的返回 false
func singleInstance() bool {
	name, _ := syscall.UTF16PtrFromString(`Local\TinyTools_` + appID)
	h, _, err := k32.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return true // 出错就别拦着用户
	}
	if errno, ok := err.(syscall.Errno); ok && errno == 183 {
		return false
	}
	mutexHandle = h
	return true
}

// activateExisting 把已经开着的窗口叫到前面
func activateExisting() bool {
	title, _ := syscall.UTF16PtrFromString(appTitle)
	h, _, _ := u32.NewProc("FindWindowW").Call(0, uintptr(unsafe.Pointer(title)))
	if h == 0 {
		return false
	}
	u32.NewProc("ShowWindow").Call(h, 9) // SW_RESTORE
	u32.NewProc("SetForegroundWindow").Call(h)
	return true
}

/* ---------------- 窗口修饰 ---------------- */

type minmaxinfo struct {
	ptReserved     [2]int32
	ptMaxSize      [2]int32
	ptMaxPosition  [2]int32
	ptMinTrackSize [2]int32
	ptMaxTrackSize [2]int32
}

// setupWindow 深色标题栏 + 最小尺寸限制
func setupWindow(hwnd uintptr, minW, minH int32) {
	// 标题栏跟随深色：Win10 20H1 用 20，早期版本用 19
	if dwm, err := syscall.LoadDLL("dwmapi.dll"); err == nil {
		if p, e := dwm.FindProc("DwmSetWindowAttribute"); e == nil {
			one := int32(1)
			hr, _, _ := p.Call(hwnd, 20, uintptr(unsafe.Pointer(&one)), 4)
			if hr != 0 {
				p.Call(hwnd, 19, uintptr(unsafe.Pointer(&one)), 4)
			}
		}
	}

	setWndProc := u32.NewProc("SetWindowLongPtrW")
	callWndProc := u32.NewProc("CallWindowProcW")

	cb := syscall.NewCallback(func(h, msg, wp, lp uintptr) uintptr {
		if msg == 0x0024 { // WM_GETMINMAXINFO
			mi := (*minmaxinfo)(unsafe.Pointer(lp))
			mi.ptMinTrackSize[0] = minW
			mi.ptMinTrackSize[1] = minH
		}
		r, _, _ := callWndProc.Call(origWndProc, h, msg, wp, lp)
		return r
	})
	wndProcRef = cb // 必须留着，否则回调被 GC 掉会崩

	old, _, _ := setWndProc.Call(hwnd, ^uintptr(3), cb) // GWLP_WNDPROC = -4
	origWndProc = old
}

// dpiScale 屏幕缩放比，125% 就是 1.25
func dpiScale() float64 {
	if p := u32.NewProc("GetDpiForSystem"); p.Find() == nil {
		if dpi, _, _ := p.Call(); dpi >= 96 {
			return float64(dpi) / 96.0
		}
	}
	return 1
}

// windowSize 窗口按设计尺寸乘上缩放比，再夹到桌面工作区内
func windowSize() (uint, uint) {
	scale := dpiScale()
	w := uint(640 * scale)
	h := uint(720 * scale)

	var r struct{ Left, Top, Right, Bottom int32 }
	if ret, _, _ := u32.NewProc("SystemParametersInfoW").Call(0x0030, 0, uintptr(unsafe.Pointer(&r)), 0); ret != 0 {
		availW := uint(r.Right - r.Left)
		availH := uint(r.Bottom - r.Top)
		if availW > 80 && w > availW-60 {
			w = availW - 60
		}
		if availH > 80 && h > availH-60 {
			h = availH - 60
		}
	}
	return w, h
}

/* ---------------- 界面 ---------------- */

func runUI(url string) {
	logf("ui start, url=%s", url)

	// 别在这儿加"几秒没请求就开浏览器"的兜底：
	// WebView2 第一次启动要建用户数据目录、冷启动常常超过 10 秒，
	// 结果就是自家窗口起来了、同时又弹出个浏览器窗口。

	ver, ok := webview2Info()
	if !ok {
		logf("webview2 runtime not found, fallback")
		runEdgeApp(url)
		return
	}

	winW, winH := windowSize()
	scale := dpiScale()
	logf("creating webview2 window %dx%d (dpi %.2f, runtime %s)", winW, winH, scale, ver)

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  filepath.Join(dataDir(), "EBWebView"),
		WindowOptions: webview2.WindowOptions{
			Title:  appTitle,
			Width:  winW,
			Height: winH,
			IconId: 1,
			Center: true,
		},
	})
	if w == nil {
		logf("webview2 window failed, fallback to edge app")
		runEdgeApp(url)
		return
	}

	mainWindow = uintptr(w.Window())
	setupWindow(mainWindow, int32(560*scale), int32(600*scale))
	logf("webview2 window up v%s, navigating", version)

	w.Navigate(url)
	w.Run()
	logf("window closed")
}

// runEdgeApp 没有 WebView2 时用 Edge/Chrome 的应用模式顶一下
func runEdgeApp(url string) {
	exe := findChromium()
	if exe == "" {
		logf("no chromium either, show address in a message box")
		openDefault(url)
		return
	}
	logf("launch %s", exe)
	cmd := exec.Command(exe,
		"--app="+url,
		"--window-size=660,760",
		"--user-data-dir="+filepath.Join(dataDir(), "browser"),
		"--no-first-run",
		"--no-default-browser-check",
		"--no-proxy-server",
		"--disable-background-mode",
		"--disable-component-update",
	)
	// 不要设 SysProcAttr.HideWindow：会连浏览器窗口一起藏掉
	if err := cmd.Start(); err != nil {
		logf("start failed: %v", err)
		openDefault(url)
		return
	}
	_ = cmd.Wait()
	logf("browser window closed, exit")
	os.Exit(0)
}

func openDefault(url string) {
	msg := "界面起不来，先在浏览器打开这个地址：\n" + url + "\n\n日志：" + logPath()
	messageBox(appTitle, msg)
	time.Sleep(120 * time.Second)
	os.Exit(0)
}

func findChromium() string {
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		base := os.Getenv(env)
		if base == "" {
			continue
		}
		for _, rel := range []string{
			`Microsoft\Edge\Application\msedge.exe`,
			`Google\Chrome\Application\chrome.exe`,
		} {
			p := filepath.Join(base, rel)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	return ""
}

/* ---------------- WebView2 运行时探测 ---------------- */

func webview2Info() (string, bool) {
	keys := []struct {
		root registry.Key
		path string
	}{
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`},
		{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`},
		{registry.CURRENT_USER, `SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`},
	}

	version := ""
	for _, k := range keys {
		key, err := registry.OpenKey(k.root, k.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		v, _, err := key.GetStringValue("pv")
		_ = key.Close()
		if err == nil && strings.TrimSpace(v) != "" {
			version = strings.TrimSpace(v)
			break
		}
	}
	if version == "" {
		logf("webview2 registry: none")
		return "", false
	}

	candidates := []string{
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "EdgeWebView", "Application", version, "msedgewebview2.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "EdgeWebView", "Application", version, "msedgewebview2.exe"),
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return version, true
		}
	}
	logf("webview2 exe not at %v", candidates)
	return version, false
}

func webview2Version() string {
	v, ok := webview2Info()
	if !ok {
		return ""
	}
	return v
}