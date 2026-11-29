//go:build windows

package main

import (
	"os"
	"syscall"
	"time"
	"unsafe"

	suiteapp "github.com/MorenoLand/GScript.Suite2/app"
)

const wmDropFiles = 0x0233

var (
	user32                    = syscall.NewLazyDLL("user32.dll")
	shell32                   = syscall.NewLazyDLL("shell32.dll")
	procEnumWindows           = user32.NewProc("EnumWindows")
	procGetWindowThreadPID    = user32.NewProc("GetWindowThreadProcessId")
	procGetWindowTextLengthW  = user32.NewProc("GetWindowTextLengthW")
	procDwmSetWindowAttribute = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	procIsWindowVisible       = user32.NewProc("IsWindowVisible")
	procSetWindowLongPtrW     = user32.NewProc("SetWindowLongPtrW")
	procCallWindowProcW       = user32.NewProc("CallWindowProcW")
	procDragAcceptFiles       = shell32.NewProc("DragAcceptFiles")
	procDragQueryFileW        = shell32.NewProc("DragQueryFileW")
	procDragFinish            = shell32.NewProc("DragFinish")
	dropApp                   *suiteapp.App
	oldWindowProc             uintptr
)

func setupDragDrop(a *suiteapp.App) {
	dropApp = a
	go func() {
		hwnd := findAppWindow(uint32(os.Getpid()))
		if hwnd == 0 {
			return
		}
		for attribute, value := range map[uintptr]uint32{20: 1, 34: 0xFFFFFFFE} {
			procDwmSetWindowAttribute.Call(hwnd, attribute, uintptr(unsafe.Pointer(&value)), unsafe.Sizeof(value))
		}
		procDragAcceptFiles.Call(hwnd, 1)
		proc := syscall.NewCallback(dropMessageProc)
		gwlpWndProc := ^uintptr(3)
		old, _, _ := procSetWindowLongPtrW.Call(hwnd, gwlpWndProc, proc)
		oldWindowProc = old
	}()
}

func findAppWindow(pid uint32) uintptr {
	var found uintptr
	cb := syscall.NewCallback(func(hwnd, lparam uintptr) uintptr {
		var windowPID uint32
		procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&windowPID)))
		if windowPID != pid {
			return 1
		}
		visible, _, _ := procIsWindowVisible.Call(hwnd)
		if visible == 0 {
			return 1
		}
		if n, _, _ := procGetWindowTextLengthW.Call(hwnd); n > 0 {
			found = hwnd
			return 0
		}
		return 1
	})
	for i := 0; i < 600 && found == 0; i++ {
		procEnumWindows.Call(cb, 0)
		if found == 0 {
			time.Sleep(50 * time.Millisecond)
		}
	}
	return found
}

func dropMessageProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	if msg == wmDropFiles {
		count, _, _ := procDragQueryFileW.Call(wparam, 0xFFFFFFFF, 0, 0)
		for i := uintptr(0); i < count; i++ {
			var buf [syscall.MAX_PATH]uint16
			n, _, _ := procDragQueryFileW.Call(wparam, i, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
			if n > 0 && dropApp != nil {
				dropApp.HandleDroppedPath(syscall.UTF16ToString(buf[:n]))
			}
		}
		procDragFinish.Call(wparam)
		return 0
	}
	ret, _, _ := procCallWindowProcW.Call(oldWindowProc, hwnd, msg, wparam, lparam)
	return ret
}
