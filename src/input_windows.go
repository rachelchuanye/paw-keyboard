package main

import (
	"time"
	"unsafe"
)

type device struct {
	Page, Usage uint16
	Flags       uint32
	Target      uintptr
}

var register = user.NewProc("RegisterRawInputDevices")
var readRaw = user.NewProc("GetRawInputData")

func listen(enable bool) error {
	target, flags := hwnd, uint32(0x100) // RIDEV_INPUTSINK
	if !enable {
		target, flags = 0, 1
	} // RIDEV_REMOVE
	devices := [2]device{{1, 6, flags, target}, {1, 2, flags, target}}
	ok, _, e := register.Call(uintptr(unsafe.Pointer(&devices[0])), 2, unsafe.Sizeof(devices[0]))
	if ok == 0 {
		return e
	}
	return nil
}
func input(handle uintptr) {
	// Both supported architectures use a 24-byte RAWINPUTHEADER.
	// Read only the device type and transition flags. No key identity crosses
	// this adapter, and cursor coordinates are sampled separately on frame ticks.
	var buf [8]uint64
	size := uint32(unsafe.Sizeof(buf))
	n, _, _ := readRaw.Call(handle, 0x10000003, uintptr(unsafe.Pointer(&buf)), uintptr(unsafe.Pointer(&size)), 24)
	if n < 30 || n > uintptr(unsafe.Sizeof(buf)) {
		return
	}
	bytes := (*[64]byte)(unsafe.Pointer(&buf))
	decodeInput(bytes[:n], time.Now(), &motion)
}
