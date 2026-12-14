package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed desk
var deskFS embed.FS

var (
	phonePort int
	fwOK      bool
	lanIP     string

	lastSeen   atomic.Int64
	lastClient atomic.Value // string

	logMu sync.Mutex
	logs  []logEntry
)

type logEntry struct {
	T string `json:"t"`
	M string `json:"m"`
}

// addLog 同时写内存（给界面看）和 run.log（给排查用）
func addLog(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	logf("%s", msg)
	logMu.Lock()
	logs = append(logs, logEntry{T: time.Now().Format("15:04:05"), M: msg})
	if len(logs) > 80 {
		logs = logs[len(logs)-80:]
	}
	logMu.Unlock()
}

func logsSnapshot() []logEntry {
	logMu.Lock()
	defer logMu.Unlock()
	out := make([]logEntry, len(logs))
	copy(out, logs)
	return out
}

func markSeen(ip string) {
	lastSeen.Store(time.Now().UnixNano())
	if ip != "" {
		lastClient.Store(ip)
	}
}

func humanAgo(d time.Duration) string {
	switch {
	case d < 4*time.Second:
		return "刚刚"
	case d < time.Minute:
		return fmt.Sprintf("%d 秒前", int(d.Seconds()))
	default:
		return fmt.Sprintf("%d 分钟前", int(d.Minutes()))
	}
}

func clientState() (bool, string, string) {
	ns := lastSeen.Load()
	if ns == 0 {
		return false, "", ""
	}
	ago := time.Since(time.Unix(0, ns))
	if ago > 15*time.Second {
		return false, "", ""
	}
	ip, _ := lastClient.Load().(string)
	return true, ip, humanAgo(ago)
}

func phoneURL() string {
	if lanIP == "" {
		return fmt.Sprintf("http://127.0.0.1:%d", phonePort)
	}
	return fmt.Sprintf("http://%s:%d", lanIP, phonePort)
}

// startDeskServer 桌面界面只监听本机回环，手机那边打不开
func startDeskServer() (string, error) {
	sub, err := fs.Sub(deskFS, "desk")
	if err != nil {
		return "", err
	}
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(sub)))

	mux.HandleFunc("/__api/desk", func(w http.ResponseWriter, r *http.Request) {
		conn, ip, ago := clientState()
		others := []string{}
		for _, a := range allIPs() {
			if a != lanIP {
				others = append(others, a)
			}
		}
		st := map[string]any{
			"version":   version,
			"url":       phoneURL(),
			"port":      phonePort,
			"token":     token(),
			"ips":       others,
			"fw":        fwOK,
			"connected": conn,
			"client":    ip,
			"agoText":   ago,
			"logs":      logsSnapshot(),
			"logFile":   logPath(),
			"trayHwnd":  trayHWND,
			"trayOK":    trayOK,
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(st)
	})

	mux.HandleFunc("/__api/newcode", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		regenerateToken()
		w.WriteHeader(http.StatusNoContent)
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	go func() { _ = http.Serve(ln, mux) }()
	return "http://" + ln.Addr().String() + "/", nil
}
