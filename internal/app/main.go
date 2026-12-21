package app

import (
	"crypto/rand"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web/page.html
var pageFS embed.FS

// version 由编译时 -X main.version=1.6.0 注入
var version = "dev"

// mainWindow 由 runUI 填，托盘菜单用它把窗口叫回来
var mainWindow uintptr

const (
	appTitle = "PhoneRemote 手机遥控"
	appID    = "PhoneRemote"
)

type msg struct {
	T  string  `json:"t"`
	D  int     `json:"d"`
	K  string  `json:"k"`
	X  float64 `json:"x"`
	Y  float64 `json:"y"`
	DX int     `json:"dx"`
	DY int     `json:"dy"`
}

func handle(m msg) {
	switch m.T {
	case "wheel":
		wheelOut(m.D)
	case "key":
		keyOut(m.K)
	case "max":
		toggleMaximize()
	case "move":
		moveOut(m.DX, m.DY)
	case "click":
		clickOut()
	case "dblclick":
		doubleClick()
	case "tap":
		clickAt(m.X, m.Y)
	case "down":
		mouseDown()
	case "up":
		mouseUp()
	case "text":
		textOut(m.K)
	case "clipset":
		clipSet(m.K)
	}
}

func usable(ip string) bool {
	if ip == "" {
		return false
	}
	p := net.ParseIP(ip)
	if p == nil || p.IsLoopback() || p.IsLinkLocalUnicast() || p.IsUnspecified() {
		return false
	}
	return true
}

// primaryIP 取真正能通外网的那块网卡，避开虚拟网卡和 169.254
func primaryIP() string {
	cand := ""
	if c, err := net.Dial("udp", "8.8.8.8:80"); err == nil {
		if ua, ok := c.LocalAddr().(*net.UDPAddr); ok {
			cand = ua.IP.String()
		}
		c.Close()
	}
	if usable(cand) {
		return cand
	}
	var fallback string
	for _, ip := range allIPs() {
		if !usable(ip) {
			continue
		}
		p := net.ParseIP(ip)
		if p.IsPrivate() {
			return ip
		}
		if fallback == "" {
			fallback = ip
		}
	}
	if fallback != "" {
		return fallback
	}
	return cand
}

func allIPs() []string {
	var out []string
	seen := map[string]bool{}
	ifs, err := net.Interfaces()
	if err != nil {
		return out
	}
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipn.IP.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			s := ip4.String()
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return out
}

// watchNetwork 监听电脑换网：服务监听 0.0.0.0，换网后不用重启，
// 只要把展示用的局域网 IP 换掉，地址、二维码、备用地址和托盘提示就会一起刷新。
func watchNetwork() {
	last := currentLanIP()
	cand := last
	for range time.Tick(time.Second) {
		ip := primaryIP()
		if ip == last {
			cand = ip
			continue
		}
		if ip != cand {
			cand = ip
			continue // 连续两次一致再切换，躲开网卡切换瞬间的来回跳
		}
		old := setLanIP(ip)
		last = ip
		switch {
		case ip == "":
			addLog("网络已断开，正在等待重新联网…")
		case old == "":
			addLog("网络已连接，手机地址 %s（不用重启）", phoneURL())
		default:
			addLog("网络已切换，地址已自动更新为 %s（不用重启）", phoneURL())
		}
		refreshTrayTip()
	}
}

// 每次启动生成一个配对码，6 位数字，好念好打
func newToken() string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
	}
	n := 0
	for _, v := range b {
		n = (n*31 + int(v)) % 1000000
	}
	return fmt.Sprintf("%06d", n)
}

var (
	tokenMu   sync.RWMutex
	curToken  string
	tokenInit sync.Once
)

func token() string {
	tokenMu.RLock()
	defer tokenMu.RUnlock()
	return curToken
}

func initToken() {
	tokenInit.Do(func() {
		tokenMu.Lock()
		curToken = newToken()
		tokenMu.Unlock()
	})
}

func regenerateToken() string {
	t := newToken()
	tokenMu.Lock()
	curToken = t
	tokenMu.Unlock()
	addLog("配对码已更换，之前配对的手机要重新输入")
	return t
}

func remoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func authorized(r *http.Request) bool {
	t := token()
	if q := r.URL.Query().Get("k"); q != "" && q == t {
		return true
	}
	if c, err := r.Cookie("pr"); err == nil && c.Value == t {
		return true
	}
	return false
}

func setAuthCookie(w http.ResponseWriter, t string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "pr",
		Value:    t,
		Path:     "/",
		MaxAge:   86400 * 7,
		SameSite: http.SameSiteLaxMode,
	})
}

const pairHTML = `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>配对</title><style>
*{margin:0;padding:0;box-sizing:border-box}
body{height:100vh;display:flex;align-items:center;justify-content:center;
background:#0b0e14;color:#e8eef7;font-family:-apple-system,"PingFang SC","Microsoft YaHei",sans-serif}
.box{width:100%;max-width:320px;padding:24px;text-align:center}
h1{font-size:17px;font-weight:600;margin-bottom:6px}
p{font-size:12.5px;color:#6f7d92;line-height:1.7;margin-bottom:20px}
input{width:100%;height:54px;border-radius:14px;border:1px solid #253347;background:#111823;
color:#e8eef7;font-size:26px;text-align:center;letter-spacing:8px;font-family:inherit}
input:focus{outline:none;border-color:#3b6ea8}
button{width:100%;height:48px;margin-top:14px;border:0;border-radius:14px;background:#1d4ed8;
color:#fff;font-size:15px;font-family:inherit}
.err{color:#f87171;font-size:12.5px;margin-top:12px}
</style></head><body><div class="box">
<h1>这台电脑要配对码</h1>
<p>看电脑上的 PhoneRemote 窗口，<br>上面 6 个数字就是配对码<br>（关掉窗口了就从托盘图标叫回来）</p>
<form method="get" action="/pair">
<input name="k" inputmode="numeric" pattern="[0-9]*" maxlength="6" autofocus placeholder="······">
<button type="submit">连接</button>
</form>
</div></body></html>`

// Run 启动整个程序：解析命令行、起 HTTP 服务、开窗口。
// 由 cmd/phoneremote 调用，版本号由那边传进来，保证 -ldflags -X main.version 只作用一个地方。
func Run(v string) {
	version = v

	showVer := flag.Bool("version", false, "看版本")
	flag.BoolVar(showVer, "v", false, "看版本")
	port := flag.Int("port", 8000, "监听端口")
	shot := flag.String("shot", "", "（调试）离屏渲染界面到 PNG 后退出")
	flag.Parse()

	if *showVer {
		messageBox(appTitle, appTitle+" v"+version)
		return
	}

	runtime.LockOSThread()
	if *shot != "" {
		runShot(*shot)
		return
	}

	if !singleInstance() {
		if !activateExisting() {
			messageBox(appTitle, "已经开着一个了，看任务栏或右下角托盘。")
		}
		return
	}

	defer func() {
		if r := recover(); r != nil {
			logf("main panic: %v", r)
			messageBox(appTitle, "启动失败，日志已写到：\n"+logPath())
		}
	}()

	initToken()
	go func() {
		for range time.Tick(time.Second) {
			forceUpIfStale()
		}
	}()

	page, _ := pageFS.ReadFile("web/page.html")
	// 把 __VER__ 换成编译时注入的版本号，页面顶栏显示的版本永远跟电脑端一致
	pageHTML := strings.ReplaceAll(string(page), "__VER__", version)

	guard := func(w http.ResponseWriter, r *http.Request) bool {
		if authorized(r) {
			markSeen(remoteIP(r))
			return true
		}
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, "need-pair")
		return false
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/favicon.ico" {
			w.WriteHeader(204)
			return
		}
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			http.NotFound(w, r)
			return
		}
		// 扫码进来的地址带 ?k=，验过就换成 cookie，再把地址擦干净
		if q := r.URL.Query().Get("k"); q != "" {
			if q != token() {
				w.WriteHeader(http.StatusForbidden)
				io.WriteString(w, "配对码不对，重新看电脑上的窗口")
				return
			}
			setAuthCookie(w, token())
			markSeen(remoteIP(r))
			addLog("手机 %s 配对成功", remoteIP(r))
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
		if !authorized(r) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			io.WriteString(w, pairHTML)
			return
		}
		markSeen(remoteIP(r))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, pageHTML)
	})
	mux.HandleFunc("/pair", func(w http.ResponseWriter, r *http.Request) {
		k := r.URL.Query().Get("k")
		if k == "" {
			k = r.FormValue("k")
		}
		if k != token() {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, pairHTML)
			return
		}
		setAuthCookie(w, token())
		markSeen(remoteIP(r))
		addLog("手机 %s 配对成功", remoteIP(r))
		http.Redirect(w, r, "/", http.StatusFound)
	})
	// 手机每 3 秒问一次，用来判断断线；带 cookie 的顺带记成"在用"
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		if authorized(r) {
			markSeen(remoteIP(r))
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, "ok "+version)
	})
	// 看屏幕：实时抓屏，返回缩放后的 JPEG
	// q=low|mid|high 画质档；m=显示器序号（0 为主屏），点击映射跟着这块屏走
	mux.HandleFunc("/shot", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		// 三档按「宽度 + JPEG 质量」定：高清档对齐 1080P（1920 宽，等比）
		maxW, quality := 1440, 68
		switch r.URL.Query().Get("q") {
		case "low":
			maxW, quality = 960, 50
		case "high":
			maxW, quality = 2560, 88
		}
		mi, _ := strconv.Atoi(r.URL.Query().Get("m"))
		b, err := grabMonitor(mi, maxW, quality)
		if err != nil {
			w.WriteHeader(503)
			io.WriteString(w, err.Error())
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "no-store, max-age=0")
		w.Header().Set("Content-Length", strconv.Itoa(len(b)))
		w.Write(b)
	})
	// 本机自测：量各档单帧耗时，只有 127.0.0.1 能调
	mux.HandleFunc("/bench", func(w http.ResponseWriter, r *http.Request) {
		if ip := remoteIP(r); ip != "127.0.0.1" && ip != "::1" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		cases := []struct {
			name          string
			maxW, quality int
		}{{"low", 960, 50}, {"mid", 1440, 68}, {"high", 2560, 88}}
		var b strings.Builder
		for _, c := range cases {
			var best, worst, total int64
			var size int
			const n = 6
			for i := 0; i < n; i++ {
				t0 := time.Now()
				img, err := grabMonitor(0, c.maxW, c.quality)
				d := time.Since(t0).Milliseconds()
				if err != nil {
					fmt.Fprintf(&b, "%s error %v\n", c.name, err)
					break
				}
				if i == 0 || d < best {
					best = d
				}
				if d > worst {
					worst = d
				}
				total += d
				size = len(img)
			}
			fmt.Fprintf(&b, "%-5s %4dpx q%-3d  avg %3dms  min %3dms  max %3dms  %6dKB\n",
				c.name, c.maxW, c.quality, total/n, best, worst, size/1024)
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, b.String())
	})
	// 显示器清单：页面据此决定要不要显示「屏 1 / 屏 2」
	mux.HandleFunc("/monitors", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		ms := monitors()
		type item struct {
			I int `json:"i"`
			W int `json:"w"`
			H int `json:"h"`
		}
		out := make([]item, 0, len(ms))
		for i, m := range ms {
			out = append(out, item{i, int(m.R - m.L), int(m.B - m.T)})
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(out)
	})
	// 读电脑剪贴板里的文字，手机那边拿去一贴
	mux.HandleFunc("/clip", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, clipGet())
	})
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		if r.Method == http.MethodPost {
			b, _ := io.ReadAll(io.LimitReader(r.Body, 4096))
			var m msg
			if json.Unmarshal(b, &m) == nil {
				handle(m)
			}
		}
		w.WriteHeader(204)
	})

	var ln net.Listener
	var err error
	p := *port
	for i := 0; i < 12; i++ {
		ln, err = net.Listen("tcp", ":"+strconv.Itoa(p))
		if err == nil {
			break
		}
		p++
	}
	if err != nil {
		messageBox(appTitle, "端口都被占用了，关掉占用的程序再开，或者用 --port 8100。")
		return
	}

	phonePort = p
	setLanIP(primaryIP())
	fwOK = tryAddFirewallRule(p)

	addLog("服务已启动，监听 0.0.0.0:%d", p)
	if fwOK {
		addLog("防火墙已放行 %d 端口", p)
	} else {
		addLog("防火墙没放行，手机可能连不上（右键以管理员身份运行）")
	}
	if currentLanIP() == "" {
		addLog("没找到局域网 IP，确认电脑连着 Wi-Fi 或网线")
	} else {
		addLog("手机地址 %s", phoneURL())
	}

	go func() { _ = (&http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}).Serve(ln) }()
	go watchNetwork()

	startTray()
	runUI()
}
