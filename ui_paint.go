//go:build windows

package main

import (
	"fmt"
	"unsafe"
)

// 所有绘制都在这里。坐标是 96dpi 下的逻辑像素，u.r() 负责乘缩放。

const (
	dtWordBreak = 0x0010
)

func (u *ui) paint(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	var cr rect
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))

	memDC, _, _ := pCreateCompatibleDC.Call(hdc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, uintptr(cr.Right), uintptr(cr.Bottom))
	old, _, _ := pSelectObject.Call(memDC, bmp)

	g := &gfx{hdc: memDC}
	u.draw(g, int32(float64(cr.Right)/u.scale), int32(float64(cr.Bottom)/u.scale))

	pBitBlt.Call(hdc, 0, 0, uintptr(cr.Right), uintptr(cr.Bottom), memDC, 0, 0, 0x00CC0020)
	pSelectObject.Call(memDC, old)
	pDeleteObject.Call(bmp)
	pDeleteObject.Call(memDC)
}

func (u *ui) draw(g *gfx, W, H int32) {
	u.hits = u.hits[:0]
	g.fillRect(u.r(0, 0, W, H), th.bg)

	u.drawAppbar(g, W)
	u.drawHero(g, W)
	u.drawStats(g, W)
	u.drawAlt(g, W)
	u.drawNote(g, W)
	logTop := int32(446)
	logH := H - 46 - logTop
	if logH > 224 { // 窗口拉高时别把日志卡撑成一整片空框
		logH = 224
	}
	u.drawLogs(g, W, logTop, logH)
	u.drawFoot(g, W, H)

	if u.toast != "" {
		u.drawToast(g, W, H)
	}
}

/* ---------------- 顶栏 ---------------- */

func (u *ui) drawAppbar(g *gfx, W int32) {
	// 品牌方块：青到靛的渐变
	g.gradRoundRect(u.r(16, 14, 30, 30), u.s(9), th.accent, th.accent2)
	g.text("PR", u.r(16, 14, 30, 30), u.fonts.label, th.ink, dtCenter|dtVCenter|dtSingleLine)

	g.text("PhoneRemote", u.r(56, 12, 200, 22), u.fonts.name, th.text, dtLeft|dtVCenter|dtSingleLine)
	g.text("手机遥控", u.r(56, 32, 120, 16), u.fonts.tiny, th.muted, dtLeft|dtVCenter|dtSingleLine)

	// 右边两个胶囊，从右往左排
	verText := "v" + version
	vw := measureText(g.hdc, u.fonts.tiny, verText) + u.s(20)
	vx := W - 16 - int32(float64(vw)/u.scale)
	g.roundRect(u.r(vx, 18, int32(float64(vw)/u.scale), 24), u.s(12), th.surface, th.line)
	g.text(verText, u.r(vx, 18, int32(float64(vw)/u.scale), 24), u.fonts.tiny, th.muted2, dtCenter|dtVCenter|dtSingleLine)

	stText := "运行中"
	sw := measureText(g.hdc, u.fonts.tiny, stText) + u.s(36)
	sx := vx - 8 - int32(float64(sw)/u.scale)
	g.roundRect(u.r(sx, 18, int32(float64(sw)/u.scale), 24), u.s(12), th.surface, th.line)
	g.dot(u.s(sx)+u.s(14), u.s(30), u.s(3), th.ok)
	g.text(stText, u.r(sx+22, 18, int32(float64(sw)/u.scale)-22, 24), u.fonts.tiny, th.muted2, dtLeft|dtVCenter|dtSingleLine)
}

/* ---------------- 主卡：二维码 + 地址 + 配对码 ---------------- */

func (u *ui) drawHero(g *gfx, W int32) {
	const cardY, cardH = int32(62), int32(230)
	g.roundRect(u.r(16, cardY, W-32, cardH), u.s(18), th.surface, th.line)

	// 二维码白块
	g.roundRect(u.r(32, cardY+14, 200, 200), u.s(14), rgb(0xff, 0xff, 0xff), rgb(0xff, 0xff, 0xff))
	u.drawQR(g, u.r(52, cardY+26, 160, 160))
	g.text("手机扫码打开 · 免输配对码", u.r(32, cardY+188, 200, 18), u.fonts.tiny, rgb(0x54, 0x61, 0x7a),
		dtCenter|dtVCenter|dtSingleLine)

	right := int32(248)
	rightW := W - 32 - right

	g.text("手机浏览器打开（要和电脑同一个 Wi-Fi）", u.r(right, cardY+14, rightW, 16),
		u.fonts.label, th.muted, dtLeft|dtVCenter|dtSingleLine)

	// 地址行
	addrY := cardY + 34
	g.roundRect(u.r(right, addrY, rightW, 40), u.s(12), th.surface2, th.line)
	url := phoneURL()
	g.text(url, u.r(right+11, addrY, rightW-52, 40), u.fonts.mono, rgb(0xdf, 0xf6, 0xfb),
		dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)

	// 复制按钮
	btn := u.r(right+rightW-40, addrY+6, 28, 28)
	bc := th.line
	if u.hover == "copy" {
		bc = rgb(0x3b, 0x6e, 0xa8)
	}
	g.roundRect(btn, u.s(8), rgb(0x16, 0x20, 0x2e), bc)
	u.drawCopyIcon(g, btn)
	u.hits = append(u.hits, hit{"copy", btn, true})

	// 配对码
	g.text("配对码（6 位）", u.r(right, cardY+84, 160, 16), u.fonts.label, th.muted,
		dtLeft|dtVCenter|dtSingleLine)
	u.drawCode(g, right, cardY+100)

	// 换一个
	nb := u.r(right+rightW-64, cardY+102, 64, 28)
	nbc := rgb(0x29, 0x40, 0x5a)
	if u.hover == "newcode" {
		nbc = th.accent
	}
	g.roundRect(nb, u.s(8), rgb(0x0d, 0x1d, 0x24), nbc)
	g.text("换一个", nb, u.fonts.tiny, rgb(0x9f, 0xe9, 0xf6), dtCenter|dtVCenter|dtSingleLine)
	u.hits = append(u.hits, hit{"newcode", nb, true})

	// 两步说明
	u.drawStep(g, right, cardY+150, "1", "手机连和电脑同一个 Wi-Fi，别连访客网络")
	u.drawStep(g, right, cardY+174, "2", "打开上面的地址，或用微信「扫一扫」扫码")
}

func (u *ui) drawStep(g *gfx, x, y int32, n, text string) {
	g.circle(u.r(x, y, 16, 16), rgb(0x0d, 0x2b, 0x33), rgb(0x1d, 0x4a, 0x55))
	g.text(n, u.r(x, y, 16, 16), u.fonts.tiny, th.accent, dtCenter|dtVCenter|dtSingleLine)
	g.text(text, u.r(x+24, y-2, 300, 20), u.fonts.small, th.muted2, dtLeft|dtVCenter|dtSingleLine)
}

func (u *ui) drawCode(g *gfx, x, y int32) {
	code := token()
	// 逐字画，手动加字距（GDI 没有 letter-spacing）
	cx := u.s(x)
	cy := u.r(x, y, 10, 34)
	for i := 0; i < len(code); i++ {
		ch := string(code[i])
		g.text(ch, rect{cx, cy.Top, cx + u.s(40), cy.Bottom}, u.fonts.code, th.text,
			dtLeft|dtVCenter|dtSingleLine)
		cx += measureText(g.hdc, u.fonts.code, ch) + u.s(5)
	}
}

func (u *ui) drawCopyIcon(g *gfx, r rect) {
	// 两个重叠的小方框，表示复制
	tr := rgb(0x9f, 0xb2, 0xc9)
	base := rgb(0x16, 0x20, 0x2e)
	o := u.s(4)
	g.roundRect(rect{r.Left + o, r.Top + o, r.Left + o + u.s(9), r.Top + o + u.s(9)}, u.s(1), base, tr)
	g.roundRect(rect{r.Left + u.s(8), r.Top + u.s(8), r.Left + u.s(8) + u.s(9), r.Top + u.s(8) + u.s(9)}, u.s(1), base, tr)
}

/* ---------------- 二维码 ---------------- */

func (u *ui) drawQR(g *gfx, box rect) {
	content := phoneURL() + "?k=" + token()
	if content != u.lastQR || u.qrCells == nil {
		if m, ok := qrMatrix(content); ok {
			u.qrCells = m
			u.qrN = len(m)
			u.lastQR = content
		}
	}
	n := u.qrN
	if n == 0 || n > len(u.qrCells) {
		return
	}
	// 按浮点边界均分，避免个别格子宽窄不一积成锯齿
	side := box.w()
	if box.h() < side {
		side = box.h()
	}
	if side < int32(n) {
		return
	}
	ox := box.Left + (box.w()-side)/2
	oy := box.Top + (box.h()-side)/2
	edge := func(i int) int32 {
		return int32(float64(i)*float64(side)/float64(n) + 0.5)
	}
	dark := rgb(0x0b, 0x12, 0x20)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if !u.qrCells[r][c] {
				continue
			}
			x0 := ox + edge(c)
			x1 := ox + edge(c+1)
			y0 := oy + edge(r)
			y1 := oy + edge(r+1)
			g.fillRect(rect{x0, y0, x1, y1}, dark)
		}
	}
}

/* ---------------- 状态三格 ---------------- */

func (u *ui) drawStats(g *gfx, W int32) {
	const y, h = int32(302), int32(54)
	gap := int32(8)
	bw := (W - 32 - gap*2) / 3

	conn, ip, ago := clientState()
	phoneV := "还没连上"
	phoneC := th.warn
	if conn {
		phoneV = ip + " · " + ago
		phoneC = th.ok
	}
	fwV := "已放行 " + fmt.Sprint(phonePort)
	fwC := th.ok
	if !fwOK {
		fwV = "没放行，右键管理员运行"
		fwC = th.bad
	}
	u.statCard(g, 16, y, bw, h, "手机", phoneV, phoneC)
	u.statCard(g, 16+bw+gap, y, bw, h, "防火墙", fwV, fwC)
	u.statCard(g, 16+(bw+gap)*2, y, bw, h, "监听", "0.0.0.0:"+fmt.Sprint(phonePort), th.muted)
}

func (u *ui) statCard(g *gfx, x, y, w, h int32, label, value string, dotColor uint32) {
	g.roundRect(u.r(x, y, w, h), u.s(12), th.bg, th.line)
	g.text(label, u.r(x+12, y+7, w-24, 14), u.fonts.tiny, th.muted, dtLeft|dtVCenter|dtSingleLine)
	g.dot(u.s(x+16), u.s(y+34), u.s(3), dotColor)
	g.text(value, u.r(x+26, y+24, w-36, 20), u.fonts.small, rgb(0xdb, 0xe7, 0xf5),
		dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
}

/* ---------------- 备用地址 ---------------- */

func (u *ui) drawAlt(g *gfx, W int32) {
	const y = int32(366)
	label := "打不开就试这些"
	g.text(label, u.r(16, y, 110, 20), u.fonts.small, th.muted, dtLeft|dtVCenter|dtSingleLine)
	x := 16 + int32(float64(measureText(g.hdc, u.fonts.small, label))/u.scale) + 10
	for _, ip := range otherIPs() {
		t := ip
		tw := int32(float64(measureText(g.hdc, u.fonts.monoSm, t))/u.scale) + 16
		if x+tw > W-16 || tw > 160 {
			break
		}
		box := u.r(x, y, tw, 22)
		border := rgb(0x22, 0x32, 0x4a)
		if u.hover == "ip: "+t {
			border = th.accent
		}
		g.roundRect(box, u.s(7), rgb(0x11, 0x1a, 0x27), border)
		g.text(t, box, u.fonts.monoSm, rgb(0xa9, 0xbd, 0xd2), dtCenter|dtVCenter|dtSingleLine)
		u.hits = append(u.hits, hit{"ip: " + t, box, true})
		x += tw + 6
	}
}

/* ---------------- 提示条 ---------------- */

func (u *ui) drawNote(g *gfx, W int32) {
	const y = int32(398)
	g.fillRect(u.r(16, y+2, 2, 36), rgb(0x6b, 0x51, 0x22))
	g.text("微信 / QQ 控不了——它们会判定环境异常，要求「确保安全重新登录」，这是对方风控，绕不过。",
		u.r(26, y, W-52, 18), u.fonts.tiny, rgb(0x8b, 0x9c, 0xb3), dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
	g.text("鼠标、键盘、剪贴板只在浏览器、播放器、资源管理器这类普通窗口上正常工作。",
		u.r(26, y+19, W-52, 18), u.fonts.tiny, rgb(0x8b, 0x9c, 0xb3), dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
}

/* ---------------- 运行记录 ---------------- */

func (u *ui) drawLogs(g *gfx, W, y, h int32) {
	if h < 60 {
		h = 60
	}
	g.roundRect(u.r(16, y, W-32, h), u.s(16), th.surface, th.line)
	g.text("运行记录", u.r(30, y+8, 120, 18), u.fonts.small, rgb(0xc8, 0xd7, 0xe8),
		dtLeft|dtVCenter|dtSingleLine)
	g.text("看一眼就知道卡在哪", u.r(30, y+8, W-60, 18), u.fonts.tiny, rgb(0x6f, 0x80, 0x98),
		dtRight|dtVCenter|dtSingleLine)
	g.line(u.s(30), u.s(y+32), u.s(W-30), u.s(y+32), rgb(0x14, 0x1d, 0x2a), 1)

	lg := logsSnapshot()
	if len(lg) > 5 {
		lg = lg[len(lg)-5:]
	}
	ly := y + 40
	for _, e := range lg {
		g.text(e.T, u.r(30, ly, 62, 18), u.fonts.monoSm, rgb(0x5d, 0x71, 0x88), dtLeft|dtVCenter|dtSingleLine)
		g.text(e.M, u.r(96, ly, W-126, 18), u.fonts.monoSm, th.muted2, dtLeft|dtVCenter|dtSingleLine)
		ly += 18
	}
}

/* ---------------- 底栏 ---------------- */

func (u *ui) drawFoot(g *gfx, W, H int32) {
	y := H - 30
	g.line(u.s(16), u.s(y-4), u.s(W-16), u.s(y-4), rgb(0x14, 0x1d, 0x2a), 1)
	g.text("关窗口 = 停止 · 不写注册表 · 不装服务", u.r(16, y, 300, 20), u.fonts.tiny, rgb(0x6f, 0x80, 0x98),
		dtLeft|dtVCenter|dtSingleLine)

	r := u.r(W-116, y, 100, 20)
	lbl := "日志 run.log"
	c := rgb(0x6f, 0x80, 0x98)
	if u.hover == "logfile" {
		c = th.accent
	}
	g.text(lbl, r, u.fonts.tiny, c, dtRight|dtVCenter|dtSingleLine)
	u.hits = append(u.hits, hit{"logfile", r, true})
}

/* ---------------- toast ---------------- */

func (u *ui) drawToast(g *gfx, W, H int32) {
	tw := int32(float64(measureText(g.hdc, u.fonts.small, u.toast))/u.scale) + 24
	x := W - 18 - tw
	y := H - 62
	g.roundRect(u.r(x, y, tw, 26), u.s(13), rgb(0x12, 0x30, 0x3a), rgb(0x2d, 0x6a, 0x7a))
	g.text(u.toast, u.r(x, y, tw, 26), u.fonts.small, rgb(0x9f, 0xe9, 0xf6),
		dtCenter|dtVCenter|dtSingleLine)
}
