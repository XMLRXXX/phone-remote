//go:build windows

package main

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

var (
	gdi32 = syscall.NewLazyDLL("gdi32.dll")

	pGetDC        = user32.NewProc("GetDC")
	pReleaseDC    = user32.NewProc("ReleaseDC")
	pCreateDC     = gdi32.NewProc("CreateCompatibleDC")
	pSelectObj    = gdi32.NewProc("SelectObject")
	pBitBlt       = gdi32.NewProc("BitBlt")
	pDeleteObj    = gdi32.NewProc("DeleteObject")
	pDeleteDC     = gdi32.NewProc("DeleteDC")
	pCreateDIBSec = gdi32.NewProc("CreateDIBSection")
	pEnumMon      = user32.NewProc("EnumDisplayMonitors")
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

type winRect struct{ L, T, R, B int32 }

const srcCopy = 0x00CC0020

// 当前「看屏幕」锁定的显示器序号：抓屏和点击映射都用它，看到哪块就点到哪块
var viewMon int32

func sysMetric(i int) int {
	v, _, _ := procMetric.Call(uintptr(i))
	return int(v)
}

// 显示器列表按系统顺序（主屏在前，副屏按位置排）
var enumSink []winRect

var enumCB = syscall.NewCallback(func(hMon uintptr, hdc uintptr, r *winRect, data uintptr) uintptr {
	if r != nil {
		enumSink = append(enumSink, *r)
	}
	return 1
})

func monitors() []winRect {
	enumSink = enumSink[:0]
	pEnumMon.Call(0, 0, enumCB, 0)
	if len(enumSink) == 0 {
		w, h := sysMetric(0), sysMetric(1)
		if w <= 0 || h <= 0 {
			return nil
		}
		enumSink = append(enumSink, winRect{0, 0, int32(w), int32(h)})
	}
	out := make([]winRect, len(enumSink))
	copy(out, enumSink)
	return out
}

// shotRect 返回当前抓屏显示器在虚拟桌面里的位置
func shotRect() winRect {
	ms := monitors()
	if len(ms) == 0 {
		return winRect{}
	}
	i := int(atomic.LoadInt32(&viewMon))
	if i < 0 || i >= len(ms) {
		i = 0
	}
	return ms[i]
}

func setViewMon(i int) {
	ms := monitors()
	if i < 0 || i >= len(ms) {
		i = 0
	}
	atomic.StoreInt32(&viewMon, int32(i))
}

// grabMonitor 抓指定显示器并压成 JPEG；maxW 为最大宽度（等比缩小）
var (
	shotXs      = sync.Pool{New: func() any { b := make([]int32, 0); return &b }}
	shotYs      = sync.Pool{New: func() any { b := make([]int32, 0); return &b }}
	shotBufPool = sync.Pool{New: func() any { return new(bytes.Buffer) }}
)

func grabMonitor(idx, maxW, quality int) ([]byte, error) {
	setViewMon(idx)
	r := shotRect()
	w, h := int(r.R-r.L), int(r.B-r.T)
	x0, y0 := int(r.L), int(r.T)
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

	// 直接建 DIB 段，像素指针归我们所有：不再依赖 GetDIBits
	bi := bmpInfo{}
	bi.Hdr.Size = uint32(unsafe.Sizeof(bi.Hdr))
	bi.Hdr.Width = int32(w)
	bi.Hdr.Height = -int32(h) // 负数 = 自上而下
	bi.Hdr.Planes = 1
	bi.Hdr.BitCount = 32
	bi.Hdr.Compress = 0
	bi.Hdr.SizeImg = uint32(w * h * 4)

	var bits unsafe.Pointer
	bmp, _, _ := pCreateDIBSec.Call(srcDC, uintptr(unsafe.Pointer(&bi)), 0,
		uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		return nil, errors.New("CreateDIBSection failed")
	}
	defer pDeleteObj.Call(bmp)

	old, _, _ := pSelectObj.Call(memDC, bmp)
	ok, _, _ := pBitBlt.Call(memDC, 0, 0, uintptr(w), uintptr(h), srcDC,
		uintptr(uint32(int32(x0))), uintptr(uint32(int32(y0))), srcCopy)
	pSelectObj.Call(memDC, old)
	if ok == 0 {
		return nil, errors.New("BitBlt failed")
	}

	buf := unsafe.Slice((*byte)(bits), w*h*4)

	tw := maxW
	if tw <= 0 || tw > w {
		tw = w
	}
	th := h * tw / w
	if th < 1 {
		th = 1
	}

	img := image.NewRGBA(image.Rect(0, 0, tw, th))
	// 10 80 万像素的循环里每点两次浮点乘太浪费，x 方向的源偏移先算成表；
	// y 方向的整行偏移也提前算好，内层只剩加法。
	xs := shotXs.Get().(*[]int32)
	if cap(*xs) < tw {
		*xs = make([]int32, tw)
	}
	xo := (*xs)[:tw]
	sx := float64(w) / float64(tw)
	for x := 0; x < tw; x++ {
		xo[x] = int32(int(float64(x)*sx) * 4)
	}
	ys := shotYs.Get().(*[]int32)
	if cap(*ys) < th {
		*ys = make([]int32, th)
	}
	yo := (*ys)[:th]
	sy := float64(h) / float64(th)
	for y := 0; y < th; y++ {
		yo[y] = int32(int(float64(y)*sy) * w * 4)
	}

	for y := 0; y < th; y++ {
		so := int(yo[y])
		do := y * img.Stride
		row := buf[so : so+w*4]
		for x := 0; x < tw; x++ {
			p := int(xo[x])
			q := do + x*4
			img.Pix[q] = row[p+2]   // B -> R
			img.Pix[q+1] = row[p+1] // G
			img.Pix[q+2] = row[p]   // R -> B
			img.Pix[q+3] = 255
		}
	}
	shotXs.Put(xs)
	shotYs.Put(ys)

	bufp := shotBufPool.Get().(*bytes.Buffer)
	bufp.Reset()
	enc := jpeg.Options{Quality: quality}
	if err := jpeg.Encode(bufp, img, &enc); err != nil {
		shotBufPool.Put(bufp)
		return nil, err
	}
	out := make([]byte, bufp.Len())
	copy(out, bufp.Bytes())
	shotBufPool.Put(bufp)
	return out, nil
}

// 兼容老调用：抓主屏
func grabJPEG(maxW, quality int) ([]byte, error) {
	return grabMonitor(0, maxW, quality)
}

func screenOK() bool { return true }
