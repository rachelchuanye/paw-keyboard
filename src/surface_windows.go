package main

import (
	"image"
	"syscall"
	"unsafe"
)

var gdi = syscall.NewLazyDLL("gdi32.dll")
var makeDC = gdi.NewProc("CreateCompatibleDC")
var makeDIB = gdi.NewProc("CreateDIBSection")
var selectObj = gdi.NewProc("SelectObject")
var deleteObj = gdi.NewProc("DeleteObject")
var deleteDC = gdi.NewProc("DeleteDC")
var updateLayer = user.NewProc("UpdateLayeredWindow")

type bitmapInfo struct {
	Size                   uint32
	W, H                   int32
	Planes, Bits           uint16
	Compression, ImageSize uint32
	X, Y                   int32
	Used, Important, Color uint32
}
type surface struct {
	dc, bitmap, old uintptr
	pixels          unsafe.Pointer
	w, h            int
}

func (s *surface) close() {
	if s.dc != 0 {
		if s.old != 0 {
			selectObj.Call(s.dc, s.old)
		}
		if s.bitmap != 0 {
			deleteObj.Call(s.bitmap)
		}
		deleteDC.Call(s.dc)
		*s = surface{}
	}
}
func (s *surface) paint(frame *image.RGBA) error {
	w, h := frame.Rect.Dx(), frame.Rect.Dy()
	if s.w != w || s.h != h {
		s.close()
		var e error
		s.dc, _, e = makeDC.Call(0)
		if s.dc == 0 {
			return e
		}
		info := bitmapInfo{Size: 40, W: int32(w), H: -int32(h), Planes: 1, Bits: 32}
		s.bitmap, _, e = makeDIB.Call(s.dc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&s.pixels)), 0, 0)
		if s.bitmap == 0 {
			s.close()
			return e
		}
		s.old, _, _ = selectObj.Call(s.dc, s.bitmap)
		s.w, s.h = w, h
	}
	dst := unsafe.Slice((*byte)(s.pixels), len(frame.Pix))
	for i := 0; i < len(dst); i += 4 {
		dst[i], dst[i+1], dst[i+2], dst[i+3] = frame.Pix[i+2], frame.Pix[i+1], frame.Pix[i], frame.Pix[i+3]
	}
	pos, origin, size := point{cfg.X, cfg.Y}, point{}, point{int32(w), int32(h)}
	blend := [4]byte{0, 0, 255, 1}
	ok, _, e := updateLayer.Call(hwnd, 0, uintptr(unsafe.Pointer(&pos)), uintptr(unsafe.Pointer(&size)), s.dc, uintptr(unsafe.Pointer(&origin)), 0, uintptr(unsafe.Pointer(&blend)), 2)
	if ok == 0 {
		return e
	}
	return nil
}
