//go:build windows

package main

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"syscall"
	"unsafe"
)

var (
	gdi32 = syscall.NewLazyDLL("gdi32.dll")

	pGetDC        = user32.NewProc("GetDC")
	pReleaseDC    = user32.NewProc("ReleaseDC")
	pCreateDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateBmp    = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObj    = gdi32.NewProc("SelectObject")
	pBitBlt       = gdi32.NewProc("BitBlt")
	pGetDIBits    = gdi32.NewProc("GetDIBits")
	pDeleteObj    = gdi32.NewProc("DeleteObject")
	pDeleteDC     = gdi32.NewProc("DeleteDC")
	pStretchBlt   = gdi32.NewProc("StretchBlt")
	pSetStretchMd = gdi32.NewProc("SetStretchBltMode")
)

type bmpHeader struct {
	Size     uint32
	Width    int32
	Height   int32
	Planes   uint16
	BitCount uint16
	Compress uint32
	SizeImg  uint32
	XPPM     int32
	YPPM     int32
	ClrUsed  uint32
	ClrImp   uint32
}

type bmpInfo struct {
	Hdr    bmpHeader
	Colors [3]uint32
}

const srcCopy = 0x00CC0020

func sysMetric(i int) int {
	v, _, _ := procMetric.Call(uintptr(i))
	return int(v)
}

// grabJPEG 抓主屏并压成 JPEG；maxW 为最大宽度（等比缩小）
func grabJPEG(maxW, quality int) ([]byte, error) {
	w, h := sysMetric(0), sysMetric(1)
	if w <= 0 || h <= 0 {
		return nil, errors.New("no screen")
	}

	srcDC, _, _ := pGetDC.Call(0)
	if srcDC == 0 {
		return nil, errors.New("GetDC failed")
	}
	defer pReleaseDC.Call(0, srcDC)

	memDC, _, _ := pCreateDC.Call(srcDC)
	if memDC == 0 {
		return nil, errors.New("CreateCompatibleDC failed")
	}
	defer pDeleteDC.Call(memDC)

	bmp, _, _ := pCreateBmp.Call(srcDC, uintptr(w), uintptr(h))
	if bmp == 0 {
		return nil, errors.New("CreateCompatibleBitmap failed")
	}
	defer pDeleteObj.Call(bmp)

	pSelectObj.Call(memDC, bmp)
	pBitBlt.Call(memDC, 0, 0, uintptr(w), uintptr(h), srcDC, 0, 0, srcCopy)

	bi := bmpInfo{}
	bi.Hdr.Size = uint32(unsafe.Sizeof(bi.Hdr))
	bi.Hdr.Width = int32(w)
	bi.Hdr.Height = -int32(h) // 负数 = 自上而下
	bi.Hdr.Planes = 1
	bi.Hdr.BitCount = 32
	bi.Hdr.Compress = 0

	buf := make([]byte, w*h*4)
	r, _, _ := pGetDIBits.Call(memDC, bmp, 0, uintptr(h),
		uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bi)), 0)
	if r == 0 {
		return nil, errors.New("GetDIBits failed")
	}

	tw := maxW
	if tw <= 0 || tw > w {
		tw = w
	}
	th := h * tw / w
	if th < 1 {
		th = 1
	}

	img := image.NewRGBA(image.Rect(0, 0, tw, th))
	sx := float64(w) / float64(tw)
	sy := float64(h) / float64(th)
	for y := 0; y < th; y++ {
		so := int(float64(y)*sy) * w * 4
		do := y * img.Stride
		for x := 0; x < tw; x++ {
			p := so + int(float64(x)*sx)*4
			q := do + x*4
			img.Pix[q] = buf[p+2]
			img.Pix[q+1] = buf[p+1]
			img.Pix[q+2] = buf[p]
			img.Pix[q+3] = 255
		}
	}

	var out bytes.Buffer
	enc := jpeg.Options{Quality: quality}
	if err := jpeg.Encode(&out, img, &enc); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func screenOK() bool { return true }
