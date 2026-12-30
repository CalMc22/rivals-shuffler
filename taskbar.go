//go:build windows

package main

import (
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

type guid struct {
	a    uint32
	b, c uint16
	d    [8]byte
}

type propKey struct {
	fmtid guid
	pid   uint32
}

// PROPVARIANT holding a string (VT_LPWSTR).
type propVariant struct {
	vt      uint16
	_       [3]uint16
	str     *uint16
	padding uintptr
}

var (
	user32        = syscall.NewLazyDLL("user32.dll")
	enumWindows   = user32.NewProc("EnumWindows")
	getWindowText = user32.NewProc("GetWindowTextW")
	getClassName  = user32.NewProc("GetClassNameW")
	getStore      = syscall.NewLazyDLL("shell32.dll").NewProc("SHGetPropertyStoreForWindow")
	coInit        = syscall.NewLazyDLL("ole32.dll").NewProc("CoInitializeEx")

	found []uintptr
	visit = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		var title, class [256]uint16
		getWindowText.Call(hwnd, uintptr(unsafe.Pointer(&title[0])), 256)
		getClassName.Call(hwnd, uintptr(unsafe.Pointer(&class[0])), 256)
		if syscall.UTF16ToString(title[:]) == "Rivals 2 Ironman Shuffler" && syscall.UTF16ToString(class[:]) == "Chrome_WidgetWin_1" {
			found = append(found, hwnd)
		}
		return 1
	})
)

// brand gives the window its own taskbar identity, so that pinning it keeps
// this program's icon and reopens this program instead of Edge.
func brand(hwnd uintptr, exe string) {
	iid := guid{0x886D8EEB, 0x8CF2, 0x4446, [8]byte{0x8D, 0x02, 0xCD, 0xBA, 0x1D, 0xBD, 0xCF, 0x99}}
	var store *struct{ vtbl *[8]uintptr }
	if hr, _, _ := getStore.Call(hwnd, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&store))); hr != 0 || store == nil {
		return
	}
	self := uintptr(unsafe.Pointer(store))
	fmtid := guid{0x9F4C2855, 0x9F79, 0x4B39, [8]byte{0xA8, 0xD0, 0xE1, 0xD4, 0x2D, 0xE1, 0xD5, 0xF3}}
	// Relaunch command, icon and name first; the app ID (5) goes last.
	for _, p := range []struct {
		pid   uint32
		value string
	}{{2, `"` + exe + `"`}, {4, "Rivals 2 Ironman Shuffler"}, {3, exe + ",0"}, {5, "CalMc22.RivalsShuffler"}} {
		key := propKey{fmtid, p.pid}
		s, err := syscall.UTF16PtrFromString(p.value)
		if err != nil {
			continue
		}
		v := propVariant{vt: 31, str: s}
		syscall.SyscallN(store.vtbl[6], self, uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&v)))
		runtime.KeepAlive(s)
	}
	syscall.SyscallN(store.vtbl[7], self) // Commit
	syscall.SyscallN(store.vtbl[2], self) // Release
}

// brandWindow waits for the Edge window to appear, then labels it.
func brandWindow() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	runtime.LockOSThread()
	coInit.Call(0, 2)
	for i := 0; i < 100; i++ {
		time.Sleep(200 * time.Millisecond)
		found = found[:0]
		enumWindows.Call(visit, 0)
		if len(found) > 0 {
			for _, h := range found {
				brand(h, exe)
			}
			return
		}
	}
}
