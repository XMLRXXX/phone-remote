//go:build windows

package app

import (
	"fmt"
	"unsafe"
)

// 所有绘制都在这里。坐标是 96dpi 下的逻辑像素，u.r() 负责乘缩放。
// 视觉：Apple HIG 的纸面层级与排版 + Spotify Desktop 的克制中性面板；主色统一品牌蓝。

const (
	dtWordBreak = 0x0010
	pageTop     = int32(56) // 顶栏高度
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

func (u *ui) margin(W int32) int32 {
	if W < 560 {
		return 16
	}
	return 24
}

func (u *ui) draw(g *gfx, W, H int32) {
	u.hits = u.hits[:0]
	g.fillRect(u.r(0, 0, W, H), th.bg)

	mx := u.margin(W)
	u.drawAppbar(g, W, mx)
	u.drawHero(g, W, mx)
	u.drawStats(g, W, mx)
	u.drawAlt(g, W, mx)
	u.drawNote(g, W, mx)
	logTop := int32(456)
	logH := H - 46 - logTop
	if logH < 60 {
		logH = 60
	}
	if logH > 224 { // 窗口拉高时别把日志卡撑成一整片空框
		logH = 224
	}
	u.drawLogs(g, W, mx, logTop, logH)
	u.drawFoot(g, W, H, mx)

	if u.toast != "" {
		u.drawToast(g, W, H, mx)
	}
}

/* ---------------- 顶栏 ---------------- */

func (u *ui) drawAppbar(g *gfx, W, mx int32) {
	g.fillRect(u.r(0, 0, W, pageTop), th.bg)
	g.line(u.s(0), u.s(pageTop-1), u.s(W), u.s(pageTop-1), th.line, 1)

	// 平铺品牌蓝方块，不再用青到靛的渐变
	icon := u.r(mx, 14, 28, 28)
	g.roundRect(icon, u.s(8), th.accentFill, th.accentFill)
	g.text("PR", icon, u.fonts.label, th.onAccent, dtCenter|dtVCenter|dtSingleLine|dtNoPrefix)

	g.text("PhoneRemote", u.r(mx+38, 11, 220, 22), u.fonts.name, th.text, dtLeft|dtVCenter|dtSingleLine|dtNoPrefix)
	g.text("手机遥控", u.r(mx+38, 32, 160, 16), u.fonts.tiny, th.muted, dtLeft|dtVCenter|dtSingleLine)

	// 右侧：版本 / 外观 / 连接状态，从右往左排
	verText := "v" + version
	vw := u.scaleW(g, u.fonts.tiny, verText) + 20
	vx := W - mx - vw
	g.roundRect(u.r(vx, 15, vw, 26), u.s(13), th.surface2, th.line)
	g.text(verText, u.r(vx, 15, vw, 26), u.fonts.tiny, th.muted, dtCenter|dtVCenter|dtSingleLine)

	themeText := themeLabel(appThemeMode)
	tw := u.scaleW(g, u.fonts.tiny, themeText) + 38
	tx := vx - 8 - tw
	tfill, tborder, ttext := th.surface, th.line, th.muted2
	if u.hover == "theme" {
		tfill, tborder, ttext = th.hover, th.accent, th.accent
	}
	if u.pressed == "theme" {
		tfill = th.active
	}
	g.roundRect(u.r(tx, 14, tw, 28), u.s(10), tfill, tborder)
	// 小外观图标：浅蓝底 + 蓝色圆心
	ic := u.r(tx+10, 22, 12, 12)
	g.circle(ic, th.accentSoft, th.accent)
	g.dot(u.s(tx+16), u.s(28), u.s(2), th.accent)
	g.text(themeText, u.r(tx+26, 14, tw-30, 28), u.fonts.tiny, ttext, dtLeft|dtVCenter|dtSingleLine)
	u.hits = append(u.hits, hit{"theme", u.r(tx, 14, tw, 28), true})

	conn, ip, ago := clientState()
	stText := "等待连接"
	dotColor := th.muted3
	if conn {
		stText = "已连接"
		dotColor = th.ok
	}
	sw := u.scaleW(g, u.fonts.tiny, stText) + 32
	sx := tx - 8 - sw
	g.roundRect(u.r(sx, 15, sw, 26), u.s(13), th.surface2, th.line)
	g.dot(u.s(sx+14), u.s(28), u.s(3), dotColor)
	g.text(stText, u.r(sx+23, 15, sw-27, 26), u.fonts.tiny, th.muted2, dtLeft|dtVCenter|dtSingleLine)
	_ = ip
	_ = ago
}

// scaleW 把 measureText 的物理像素结果换算成逻辑宽度
func (u *ui) scaleW(g *gfx, font uintptr, s string) int32 {
	w := measureText(g.hdc, font, s)
	return int32(float64(w)/u.scale + 0.5)
}

/* ---------------- 主卡：二维码 + 地址 + 配对码 ---------------- */

// heroCompact 最小窗宽 460 附近启用窄窗排版
func heroCompact(W int32) bool { return W < 560 }

// heroQRSize 窄窗缩二维码，给右侧地址和步骤留足宽度
func heroQRSize(W int32) int32 {
	if heroCompact(W) {
		return 144
	}
	return 176
}

func (u *ui) drawHero(g *gfx, W, mx int32) {
	const cardY, cardH = int32(64), int32(218)
	cardX := mx
	cardW := W - mx*2
	g.roundRect(u.r(cardX, cardY, cardW, cardH), u.s(18), th.surface, th.line)

	compact := heroCompact(W)
	qrSize := heroQRSize(W)
	qrX := cardX + 16
	qrY := cardY + 16
	// 二维码白块（始终白底黑码，保证可扫）
	g.roundRect(u.r(qrX, qrY, qrSize, qrSize), u.s(14), rgb(0xFF, 0xFF, 0xFF), th.line)
	inner := qrSize - 24
	u.drawQR(g, u.r(qrX+12, qrY+12, inner, inner))
	g.text("手机扫码打开 · 免输配对码", u.r(qrX-4, qrY+qrSize+4, qrSize+8, 18), u.fonts.tiny, th.muted,
		dtCenter|dtVCenter|dtSingleLine)

	right := qrX + qrSize + 16
	rightW := cardX + cardW - 16 - right

	openHint := "手机浏览器打开（和电脑同一个 Wi-Fi）"
	if rightW < 300 {
		openHint = "同一 Wi-Fi 下用手机打开"
	}
	g.text(openHint, u.r(right, cardY+12, rightW, 18), u.fonts.label, th.muted,
		dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)

	// 地址行
	addrY := cardY + 34
	addrFill, addrBorder := th.surface2, th.line
	g.roundRect(u.r(right, addrY, rightW, 40), u.s(10), addrFill, addrBorder)
	url := phoneURL()
	addrFont := u.fonts.mono
	if compact {
		addrFont = u.fonts.monoSm
	}
	g.text(url, u.r(right+12, addrY, rightW-48, 40), addrFont, th.text,
		dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)

	// 复制按钮 32×32
	btn := u.r(right+rightW-36, addrY+4, 32, 32)
	bfill, bborder, bicon := th.surface, th.line, th.muted
	if u.hover == "copy" {
		bfill, bborder, bicon = th.hover, th.accent, th.accent
	}
	if u.pressed == "copy" {
		bfill = th.active
	}
	g.roundRect(btn, u.s(8), bfill, bborder)
	u.drawCopyIcon(g, btn, bicon)
	u.hits = append(u.hits, hit{"copy", btn, true})

	// 配对码行：标签 + “换一个”次级按钮
	rowY := cardY + 84
	g.text("配对码（6 位）", u.r(right, rowY, rightW-80, 18), u.fonts.label, th.muted,
		dtLeft|dtVCenter|dtSingleLine)

	nb := u.r(right+rightW-68, rowY-4, 68, 28)
	nfill, nborder, ntext := th.surface, th.line, th.muted2
	if u.hover == "newcode" {
		nfill, nborder, ntext = th.hover, th.accent, th.accent
	}
	if u.pressed == "newcode" {
		nfill = th.active
	}
	g.roundRect(nb, u.s(10), nfill, nborder)
	g.text("换一个", nb, u.fonts.tiny, ntext, dtCenter|dtVCenter|dtSingleLine)
	u.hits = append(u.hits, hit{"newcode", nb, true})

	u.drawCode(g, right, cardY+108)

	// 两步说明：窄窗用短句，且始终限制在右侧可用宽度内（不再写死 380）
	stepFont := u.fonts.small
	if rightW < 260 {
		stepFont = u.fonts.tiny
	}
	step1, step2 := "手机连和电脑同一个 Wi-Fi，别连访客网络", "打开上面的地址，或用微信「扫一扫」扫码"
	if rightW < 320 {
		step1 = "连同一个 Wi-Fi，别连访客网络"
		step2 = "打开地址，或用微信扫一扫"
	}
	u.drawStep(g, stepFont, right, cardY+148, rightW, "1", step1)
	u.drawStep(g, stepFont, right, cardY+174, rightW, "2", step2)
}

func (u *ui) drawStep(g *gfx, font uintptr, x, y, maxW int32, n, text string) {
	g.circle(u.r(x, y+1, 18, 18), th.accentSoft, th.accentSoft)
	g.text(n, u.r(x, y+1, 18, 18), u.fonts.tiny, th.accent, dtCenter|dtVCenter|dtSingleLine)
	if maxW < 27 {
		maxW = 27
	}
	g.text(text, u.r(x+26, y-1, maxW-26, 20), font, th.muted, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
}

func (u *ui) drawCode(g *gfx, x, y int32) {
	code := token()
	// 逐字画，手动加字距（GDI 没有 letter-spacing）
	cx := u.s(x)
	cy := u.r(x, y, 10, 38)
	for i := 0; i < len(code); i++ {
		ch := string(code[i])
		g.text(ch, rect{cx, cy.Top, cx + u.s(40), cy.Bottom}, u.fonts.code, th.text,
			dtLeft|dtVCenter|dtSingleLine)
		cx += measureText(g.hdc, u.fonts.code, ch) + u.s(5)
	}
}

func (u *ui) drawCopyIcon(g *gfx, r rect, color uint32) {
	// 两个重叠的小方框，表示复制
	base := r
	o := u.s(5)
	g.roundRect(rect{r.Left + o, r.Top + o, r.Left + o + u.s(10), r.Top + o + u.s(10)}, u.s(2), baseFill(base, color), color)
	g.roundRect(rect{r.Left + u.s(10), r.Top + u.s(10), r.Left + u.s(10) + u.s(10), r.Top + u.s(10) + u.s(10)}, u.s(2), baseFill(base, color), color)
}

// baseFill 用按钮底色盖住重叠的内部，避免另一个方框被描边穿过
func baseFill(r rect, _ uint32) uint32 {
	if theUI != nil && theUI.hover == "copy" {
		return th.hover
	}
	return th.surface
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
	dark := rgb(0x11, 0x11, 0x13)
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

/* ---------------- 状态三格（单卡三列，不再卡套卡） ---------------- */

func (u *ui) drawStats(g *gfx, W, mx int32) {
	const y, h = int32(294), int32(60)
	cardW := W - mx*2
	g.roundRect(u.r(mx, y, cardW, h), u.s(16), th.surface, th.line)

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
	bw := cardW / 3
	if bw < 180 {
		// 最小窗口 460 宽时每格只有 142px，文字区 102px，提示要短到能完整放下
		fwV = "需管理员放行"
		if fwOK {
			fwV = "已放行 " + fmt.Sprint(phonePort)
		}
		if conn {
			phoneV = ip
		}
	}
	for i := int32(1); i < 3; i++ {
		x := mx + bw*i
		g.line(u.s(x), u.s(y+12), u.s(x), u.s(y+h-12), th.line, 1)
	}
	u.statCol(g, mx, y, bw, "手机", phoneV, phoneC)
	u.statCol(g, mx+bw, y, bw, "防火墙", fwV, fwC)
	u.statCol(g, mx+bw*2, y, bw, "监听", "0.0.0.0:"+fmt.Sprint(phonePort), th.accent)
}

func (u *ui) statCol(g *gfx, x, y, w int32, label, value string, dotColor uint32) {
	g.text(label, u.r(x+16, y+8, w-24, 16), u.fonts.tiny, th.muted, dtLeft|dtVCenter|dtSingleLine)
	g.dot(u.s(x+19), u.s(y+40), u.s(3), dotColor)
	g.text(value, u.r(x+29, y+28, w-40, 22), u.fonts.small, th.text,
		dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
}

/* ---------------- 备用地址 ---------------- */

func (u *ui) drawAlt(g *gfx, W, mx int32) {
	const y = int32(364)
	label := "打不开就试这些"
	g.text(label, u.r(mx, y, 110, 22), u.fonts.tiny, th.muted, dtLeft|dtVCenter|dtSingleLine)
	x := mx + u.scaleW(g, u.fonts.tiny, label) + 8
	for _, ip := range otherIPs() {
		t := ip
		tw := u.scaleW(g, u.fonts.monoSm, t) + 18
		if x+tw > W-mx || tw > 160 {
			break
		}
		box := u.r(x, y, tw, 24)
		fill, border, text := th.surface2, th.line, th.muted2
		if u.hover == "ip: "+t {
			fill, border, text = th.hover, th.accent, th.accent
		}
		if u.pressed == "ip: "+t {
			fill = th.active
		}
		g.roundRect(box, u.s(8), fill, border)
		g.text(t, box, u.fonts.monoSm, text, dtCenter|dtVCenter|dtSingleLine)
		u.hits = append(u.hits, hit{"ip: " + t, box, true})
		x += tw + 6
	}
}

/* ---------------- 提示条 ---------------- */

func (u *ui) drawNote(g *gfx, W, mx int32) {
	const y, h = int32(398), int32(46)
	g.roundRect(u.r(mx, y, W-mx*2, h), u.s(12), th.surface2, th.line)
	g.roundRect(u.r(mx+12, y+10, 3, 26), u.s(1), th.accent, th.accent)

	line1 := "微信 / QQ 控不了——它们会判定环境异常，要求「确保安全重新登录」，这是对方风控，绕不过。"
	line2 := "鼠标、键盘、剪贴板只在浏览器、播放器、资源管理器这类普通窗口上正常工作。"
	if W < 560 {
		line1 = "微信 / QQ 有环境风控，控不了。"
		line2 = "鼠标、键盘、剪贴板在普通窗口可用。"
	}
	g.text(line1, u.r(mx+25, y+4, W-mx*2-37, 18), u.fonts.tiny, th.muted2,
		dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
	g.text(line2, u.r(mx+25, y+23, W-mx*2-37, 18), u.fonts.tiny, th.muted,
		dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
}

/* ---------------- 运行记录 ---------------- */

func (u *ui) drawLogs(g *gfx, W, mx, y, h int32) {
	if h < 60 {
		h = 60
	}
	cardW := W - mx*2
	g.roundRect(u.r(mx, y, cardW, h), u.s(16), th.surface, th.line)
	g.text("运行记录", u.r(mx+16, y+7, 120, 20), u.fonts.h2, th.text,
		dtLeft|dtVCenter|dtSingleLine)
	g.text("看一眼就知道卡在哪", u.r(mx+16, y+7, cardW-32, 20), u.fonts.tiny, th.muted,
		dtRight|dtVCenter|dtSingleLine)
	g.line(u.s(mx+16), u.s(y+33), u.s(mx+cardW-16), u.s(y+33), th.line, 1)

	lg := logsSnapshot()
	if len(lg) > 5 {
		lg = lg[len(lg)-5:]
	}
	ly := y + 40
	if len(lg) == 0 {
		g.text("等待手机连接…", u.r(mx+16, ly, cardW-32, 18), u.fonts.monoSm, th.muted3,
			dtLeft|dtVCenter|dtSingleLine)
		return
	}
	for _, e := range lg {
		if ly+18 > y+h-4 {
			break
		}
		g.text(e.T, u.r(mx+16, ly, 64, 18), u.fonts.monoSm, th.muted3, dtLeft|dtVCenter|dtSingleLine)
		g.text(e.M, u.r(mx+84, ly, cardW-100, 18), u.fonts.monoSm, th.muted2,
			dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
		ly += 18
	}
}

/* ---------------- 底栏 ---------------- */

func (u *ui) drawFoot(g *gfx, W, H, mx int32) {
	y := H - 30
	g.line(u.s(mx), u.s(y-8), u.s(W-mx), u.s(y-8), th.line, 1)
	g.text("关窗口 = 停止 · 不写注册表 · 不装服务", u.r(mx, y, 320, 20), u.fonts.tiny, th.muted,
		dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)

	r := u.r(W-mx-92, y, 92, 20)
	lbl := "日志 run.log"
	c := th.muted
	if u.hover == "logfile" {
		c = th.accent
	}
	g.text(lbl, r, u.fonts.tiny, c, dtRight|dtVCenter|dtSingleLine)
	u.hits = append(u.hits, hit{"logfile", r, true})
}

/* ---------------- toast ---------------- */

func (u *ui) drawToast(g *gfx, W, H, mx int32) {
	tw := u.scaleW(g, u.fonts.tiny, u.toast) + 28
	x := W - mx - tw
	y := H - 72
	g.roundRect(u.r(x, y, tw, 28), u.s(14), th.toastBg, th.toastBg)
	g.text(u.toast, u.r(x, y, tw, 28), u.fonts.tiny, th.toastText,
		dtCenter|dtVCenter|dtSingleLine)
}
