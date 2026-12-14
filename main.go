package main

import (
	"crypto/rand"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"time"

)

//go:embed page.html
var pageFS embed.FS

// version 由编译时 -X main.version=1.5.0 注入
var version = "dev"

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
	case "move":
		moveOut(m.DX, m.DY)
	case "moveabs":
		moveAbsTo(m.X, m.Y)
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

func color(code, s string) string {
	if onWindowsConsole() {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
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

func authorized(r *http.Request, token string) bool {
	if q := r.URL.Query().Get("k"); q != "" && q == token {
		return true
	}
	if c, err := r.Cookie("pr"); err == nil && c.Value == token {
		return true
	}
	return false
}

func setAuthCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "pr",
		Value:    token,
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
<p>看电脑上的黑窗口，<br>上面 6 个数字就是配对码</p>
<form method="get" action="/pair">
<input name="k" inputmode="numeric" pattern="[0-9]*" maxlength="6" autofocus placeholder="······">
<button type="submit">连接</button>
</form>
</div></body></html>`

func main() {
	showVer := flag.Bool("version", false, "看版本")
	flag.BoolVar(showVer, "v", false, "看版本")
	port := flag.Int("port", 8000, "监听端口")
	flag.Parse()

	if *showVer {
		fmt.Printf("PhoneRemote 手机遥控 v%s\n", version)
		return
	}

	setConsoleTitle("PhoneRemote v" + version)

	go func() {
		for range time.Tick(time.Second) {
			forceUpIfStale()
		}
	}()

	page, _ := pageFS.ReadFile("page.html")
	token := newToken()

	guard := func(w http.ResponseWriter, r *http.Request) bool {
		if authorized(r, token) {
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
			if q != token {
				w.WriteHeader(http.StatusForbidden)
				io.WriteString(w, "配对码不对，重新看电脑上的窗口")
				return
			}
			setAuthCookie(w, token)
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
		if !authorized(r, token) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			io.WriteString(w, pairHTML)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(page)
	})
	mux.HandleFunc("/pair", func(w http.ResponseWriter, r *http.Request) {
		k := r.URL.Query().Get("k")
		if k == "" {
			k = r.FormValue("k")
		}
		if k != token {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, pairHTML)
			return
		}
		setAuthCookie(w, token)
		http.Redirect(w, r, "/", http.StatusFound)
	})
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, "ok "+version)
	})
	// 看屏幕：实时抓屏，返回缩放后的 JPEG
	mux.HandleFunc("/shot", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		q := r.URL.Query().Get("q")
		quality := 55
		if q == "hq" {
			quality = 80
		}
		b, err := grabJPEG(1080, quality)
		if err != nil {
			w.WriteHeader(503)
			io.WriteString(w, err.Error())
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "no-store, max-age=0")
		w.Write(b)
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
		fmt.Println("端口都被占用了，加参数 --port 8100 换个端口")
		time.Sleep(6 * time.Second)
		return
	}

	fwOK := tryAddFirewallRule(p)

	ip := primaryIP()
	url := fmt.Sprintf("http://%s:%d", ip, p)

	fmt.Println()
	fmt.Println("  ===========================================")
	fmt.Printf("     PhoneRemote  v%s   已启动\n", version)
	fmt.Println("  ===========================================")
	fmt.Println()
	if ip != "" {
		fmt.Println("  手机浏览器打开这个地址：")
		fmt.Println()
		fmt.Println("     " + color("1;36", url))
		fmt.Println()
		fmt.Println("  配对码：" + color("1;33", token))
		fmt.Println("  手机打开地址后填这 6 位数字就行")
		fmt.Println()
	} else {
		fmt.Println("  [!] 没找到可用的局域网 IP，确认电脑连着 Wi-Fi 或网线")
		fmt.Println()
	}
	others := allIPs()
	var extra []string
	for _, a := range others {
		if a != ip {
			extra = append(extra, a)
		}
	}
	if len(extra) > 0 {
		fmt.Println("  上面那个打不开，就挨个试这些（配对码一样）：")
		for _, a := range extra {
			fmt.Printf("     http://%s:%d\n", a, p)
		}
		fmt.Println()
	}
	if !fwOK {
		fmt.Println("  [!] 防火墙没放行，右键 exe 选「以管理员身份运行」重开一次")
		fmt.Printf("      或手动执行：netsh advfirewall firewall add rule name=\"PhoneRemote\" dir=in action=allow protocol=TCP localport=%d\n", p)
		fmt.Println()
	}
	fmt.Println("  手机必须和电脑连同一个 Wi-Fi（别连访客网络）")
	fmt.Println("  指针模式下按住屏幕 = 按住左键，可以拖窗口、拖滚动条")
	fmt.Println("  右上角「打字」可以把手机里的中文直接打进电脑")
	fmt.Println("  微信/QQ 里操作用不了：它们会判定环境异常，要求\"确保安全重新登录\"")
	fmt.Println("  这是微信自己的风控，跟这个工具无关，从这边没法绕，建议只用来控浏览器、")
	fmt.Println("  播放器这类普通窗口")
	fmt.Println("  关了黑窗口 = 停止，不写注册表、不装服务")
	fmt.Println("  -------------------------------------------")
	fmt.Println()

	_ = (&http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}).Serve(ln)
}