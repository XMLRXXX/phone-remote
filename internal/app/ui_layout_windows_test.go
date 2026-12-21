//go:build windows

package app

import "testing"

func heroRightWidthForTest(W int32) (mx, rightW int32) {
	mx = int32(24)
	if heroCompact(W) {
		mx = 16
	}
	cardW := W - mx*2
	right := mx + 16 + heroQRSize(W) + 16
	return mx, mx + cardW - 16 - right
}

// 最小窗口 460×560 下，地址栏与两步说明都必须完整落在主卡右侧可用列内。
func TestHeroNarrowLayout(t *testing.T) {
	if got := heroQRSize(640); got != 176 {
		t.Fatalf("宽窗二维码应为 176，实际 %d", got)
	}
	if got := heroQRSize(460); got != 144 {
		t.Fatalf("窄窗二维码应为 144，实际 %d", got)
	}
	mx, rightW := heroRightWidthForTest(460)
	if mx != 16 || rightW != 236 {
		t.Fatalf("460 宽主卡右侧列计算错误：mx=%d rightW=%d", mx, rightW)
	}
	// 最长 URL：http://255.255.255.255:65535 = 28 字符；12px Consolas 单字符约 6.6px
	if addrW := rightW - 48; addrW < 185 {
		t.Fatalf("地址文本区太窄会截断端口：%d", addrW)
	}
	// 步骤说明文本区 rightW-26；窄窗短句必须能放下
	if stepW := rightW - 26; stepW < 150 {
		t.Fatalf("步骤文本区太窄：%d", stepW)
	}
	for _, s := range []string{"连同一个 Wi-Fi，别连访客网络", "打开地址，或用微信扫一扫"} {
		if n := len([]rune(s)); n > 18 {
			t.Fatalf("窄窗步骤短句过长（%d 字）：%s", n, s)
		}
	}
	if _, wideW := heroRightWidthForTest(640); wideW != 368 {
		t.Fatalf("640 宽右侧列应为 368，实际 %d", wideW)
	}
}
