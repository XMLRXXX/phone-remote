package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// 界面上要显示的状态，原来靠一个本地 HTTP 接口喂给网页，
// 现在窗口和后台在同一个进程里，直接读内存就行。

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

func otherIPs() []string {
	var out []string
	for _, a := range allIPs() {
		if a != lanIP {
			out = append(out, a)
		}
	}
	return out
}