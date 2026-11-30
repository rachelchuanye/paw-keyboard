package main

import (
	"encoding/binary"
	"time"
)

// The system supplies one temporary RAWINPUT packet. Only transition flags
// are interpreted. The sink receives timing and mouse transitions.
type eventSink interface {
	Tap(time.Time)
	Button(time.Time, uint16, bool)
}

func decodeInput(bytes []byte, now time.Time, target eventSink) {
	if len(bytes) < 30 {
		return
	}
	switch binary.LittleEndian.Uint32(bytes[:4]) {
	case 1:
		if bytes[26]&1 == 0 {
			target.Tap(now)
		}
	case 0:
		flags := uint16(bytes[28]) | uint16(bytes[29])<<8
		for i := uint16(0); i < 5; i++ {
			mask := uint16(1) << i
			if flags&(1<<(2*i)) != 0 {
				target.Button(now, mask, true)
			}
			if flags&(2<<(2*i)) != 0 {
				target.Button(now, mask, false)
			}
		}
	}
}
