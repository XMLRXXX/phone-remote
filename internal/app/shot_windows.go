//go:build windows

package app

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"
	"unsafe"
)

// runShot 是隐藏的离屏截图入口：--shot out.png
// 不启动 HTTP 服务、不创建窗口、不弹托盘，直接把主界面按逻辑尺寸画进位图存成 PNG。
// 可用环境变量：
//
//	PR_LOGICAL=640x640     逻辑尺寸（最小 420x420）
//	PR_SHOT_THEME=light|dark|system  覆盖主题（默认读 theme.txt）
func runShot(path string) {
	initToken()
	// 截图用固定配对码，避免每次截图二维码和数字都不一样，便于前后对比
	tokenMu.Lock()
	curToken = "246810"
	tokenMu.Unlock()
	phonePort = 8000
	if v := strings.TrimSpace(os.Getenv("PR_SHOT_PORT")); v != "" {
		if _, err := fmt.Sscanf(v, "%d", &phonePort); err != nil || phonePort <= 0 {
			phonePort = 8000
		}
	}
	if ip := strings.TrimSpace(os.Getenv("PR_SHOT_IP")); ip != "" {
		setLanIP(ip)
	} else {
		setLanIP(primaryIP())
	}
	if v := os.Getenv("PR_SHOT_FW"); v == "0" {
		fwOK = false
	} else {
		fwOK = true
	}

	mode := loadThemeMode()
	if v := strings.TrimSpace(os.Getenv("PR_SHOT_THEME")); v != "" {
		mode = parseThemeMode(v)
	}
	appThemeMode = mode
	t, dark := resolveTheme(mode, systemPrefersLight())
	th = t
	u := &ui{scale: 1, dark: dark}
	u.buildFonts()

	W, H := int32(designW), int32(designH)
	if v := os.Getenv("PR_LOGICAL"); v != "" {
		var fw, fh int32
		if _, err := fmt.Sscanf(v, "%dx%d", &fw, &fh); err == nil && fw >= 420 && fh >= 420 {
			W, H = fw, fh
		}
	}
	if err := renderShot(u, W, H, path); err != nil {
		fmt.Fprintln(os.Stderr, "shot:", err)
		os.Exit(1)
	}
}

func renderShot(u *ui, W, H int32, path string) error {
	screen, _, _ := pGetDC.Call(0)
	if screen == 0 {
		return fmt.Errorf("GetDC failed")
	}
	dc, _, _ := pCreateDC.Call(screen)
	pReleaseDC.Call(0, screen)
	if dc == 0 {
		return fmt.Errorf("CreateCompatibleDC failed")
	}
	defer pDeleteDC.Call(dc)
	defer func() {
		for _, h := range []uintptr{u.fonts.name, u.fonts.h2, u.fonts.sub, u.fonts.label, u.fonts.body, u.fonts.small, u.fonts.tiny, u.fonts.mono, u.fonts.monoSm, u.fonts.code} {
			if h != 0 {
				pDeleteObject.Call(h)
			}
		}
	}()

	bi := bmpInfo{}
	bi.Hdr.Size = uint32(unsafe.Sizeof(bi.Hdr))
	bi.Hdr.Width = W
	bi.Hdr.Height = -H // 负数 = 自上而下
	bi.Hdr.Planes = 1
	bi.Hdr.BitCount = 32
	bi.Hdr.Compress = 0
	var bits unsafe.Pointer
	bmp, _, _ := pCreateDIBSec.Call(dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		return fmt.Errorf("CreateDIBSection failed")
	}
	old, _, _ := pSelectObj.Call(dc, bmp)
	defer func() {
		pSelectObj.Call(dc, old)
		pDeleteObject.Call(bmp)
	}()

	u.draw(&gfx{hdc: dc}, W, H)

	img := image.NewRGBA(image.Rect(0, 0, int(W), int(H)))
	src := unsafe.Slice((*uint32)(bits), int(W)*int(H))
	for i, v := range src {
		img.Pix[i*4+0] = byte(v >> 16)
		img.Pix[i*4+1] = byte(v >> 8)
		img.Pix[i*4+2] = byte(v)
		img.Pix[i*4+3] = 255
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
