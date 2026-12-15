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
var shotBufPool = sync.Pool{New: func() any { return new(bytes.Buffer) }}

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

	img := scaleBGRA(buf, w, h, tw, th)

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

// scaleBGRA 把 BitBlt 抓到的 32 位 BGRA 转成 RGBA，同时缩到 tw×th。
//
// 缩放用面积平均：每个目标像素对应源图上的一小块矩形，块里每个源像素按「被覆盖的面积」
// 加权平均。原来是最近邻——每个目标点直接取一个源像素，缩小 2560→1920 时三分之一的
// 像素被整块丢掉，文字边缘会断、细线会消失、画面一动就闪。面积平均把丢掉的信息摊回来，
// 同样分辨率下明显更干净。
//
// 权重用 8.8 定点（分母 256）：行列权重各归一到 256，两者相乘恰好 65536，累加后右移 16 位
// 得到 0-255，不会因为逐项取整而整体偏暗。
func scaleBGRA(buf []byte, sw, sh, tw, th int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, tw, th))
	if tw == sw && th == sh {
		// 不缩放：只做通道交换
		for y := 0; y < th; y++ {
			src := buf[y*sw*4 : (y+1)*sw*4]
			dst := img.Pix[y*img.Stride:]
			for x := 0; x < tw; x++ {
				dst[x*4] = src[x*4+2]
				dst[x*4+1] = src[x*4+1]
				dst[x*4+2] = src[x*4]
				dst[x*4+3] = 255
			}
		}
		return img
	}

	ci, cw, cs := tapTable(tw, sw)
	ri, rw, rs := tapTable(th, sh)

	for y := 0; y < th; y++ {
		dst := img.Pix[y*img.Stride:]
		y0, y1 := rs[y], rs[y+1]
		for x := 0; x < tw; x++ {
			var r, g, b uint32
			x0, x1 := cs[x], cs[x+1]
			for ky := y0; ky < y1; ky++ {
				wy := uint32(rw[ky])
				rowOff := int(ri[ky]) * sw * 4
				for kx := x0; kx < x1; kx++ {
					wp := wy * uint32(cw[kx]) // 最大 256*256 = 65536
					p := rowOff + int(ci[kx])*4
					b += wp * uint32(buf[p])
					g += wp * uint32(buf[p+1])
					r += wp * uint32(buf[p+2])
				}
			}
			dst[x*4] = byte(r >> 16)
			dst[x*4+1] = byte(g >> 16)
			dst[x*4+2] = byte(b >> 16)
			dst[x*4+3] = 255
		}
	}
	return img
}

// tapTable 为一维缩放准备抽头：目标第 i 个采样点覆盖源区间 [i*s, (i+1)*s)，
// 按源像素的整数边界切成若干段，每段权重 = 覆盖长度 / s，用 8.8 定点表示（总和 256）。
func tapTable(dn, sn int) (idx []int32, wt []uint16, start []int32) {
	start = make([]int32, dn+1)
	scale := float64(sn) / float64(dn)
	for i := 0; i < dn; i++ {
		start[i] = int32(len(idx))
		a := float64(i) * scale
		b := float64(i+1) * scale
		for j := int(a); float64(j) < b; j++ {
			lo, hi := a, b
			if float64(j) > lo {
				lo = float64(j)
			}
			if float64(j+1) < hi {
				hi = float64(j + 1)
			}
			if hi <= lo {
				continue
			}
			wq := (hi - lo) / scale * 256
			if wq < 1 {
				wq = 1
			}
			jj := j
			if jj >= sn {
				jj = sn - 1
			}
			idx = append(idx, int32(jj))
			wt = append(wt, uint16(wq))
		}
	}
	start[dn] = int32(len(idx))
	// 取整会让每行权重总和偏离 256，差多少补到最大的那一项上，保证亮度不偏
	for i := 0; i < dn; i++ {
		var sum int
		mi := int(start[i])
		for k := start[i]; k < start[i+1]; k++ {
			sum += int(wt[k])
			if wt[k] > wt[mi] {
				mi = int(k)
			}
		}
		if sum == 0 || sum == 256 {
			continue
		}
		nv := int(wt[mi]) + (256 - sum)
		if nv < 1 {
			nv = 1
		}
		if nv > 256 {
			nv = 256
		}
		wt[mi] = uint16(nv)
	}
	return
}
