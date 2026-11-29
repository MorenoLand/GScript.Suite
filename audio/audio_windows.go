//go:build windows

package audio

import (
	"sync"
	"syscall"
	"unsafe"
)

var (
	winmm     = syscall.NewLazyDLL("winmm.dll")
	playSound = winmm.NewProc("PlaySoundW")
	mu        sync.Mutex
	keep      [][]byte
)

func play(data []byte, rate float64) {
	if len(data) == 0 {
		return
	}
	mu.Lock()
	keep = append(keep, data)
	if len(keep) > 64 {
		keep = keep[len(keep)-64:]
	}
	mu.Unlock()
	ptr := unsafe.Pointer(&data[0])
	const flags = 0x0001 | 0x0004 | 0x0002 // async | memory | nodefault
	playSound.Call(uintptr(ptr), 0, flags)
}
