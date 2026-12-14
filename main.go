package main

import (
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
	case "click":
		clickOut()
	case "tap":
		clickAt(m.X, m.Y)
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

func main() {
	port := flag.Int("port", 8000, "监听端口")
	flag.Parse()

	page, _ := pageFS.ReadFile("page.html")

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/favicon.ico" {
			w.WriteHeader(204)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(page)
	})
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, "ok")
	})
	// 看屏幕：实时抓屏，返回缩放后的 JPEG
	mux.HandleFunc("/shot", func(w http.ResponseWriter, r *http.Request) {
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
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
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
	fmt.Println("     手机遥控电脑  v3   已启动")
	fmt.Println("  ===========================================")
	fmt.Println()
	if ip != "" {
		fmt.Println("  手机浏览器打开这个地址：")
		fmt.Println()
		fmt.Println("     " + color("1;36", url))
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
		fmt.Println("  上面那个打不开，就挨个试这些：")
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
	fmt.Println("  关了黑窗口 = 停止，不写注册表、不装服务")
	fmt.Println("  -------------------------------------------")
	fmt.Println()

	_ = (&http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}).Serve(ln)
}
