//go:build windows

// Package winfx strips the OS window chrome so the page can draw its own see-through panel:
// no DWM rounded corners, border, shadow or backdrop blur. Everything outside the panel is
// then truly transparent and the score glow can feather out onto the desktop.
package winfx

import (
	"os"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32                       = syscall.NewLazyDLL("user32.dll")
	dwmapi                       = syscall.NewLazyDLL("dwmapi.dll")
	procEnumWindows              = user32.NewProc("EnumWindows")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procGetClassNameW            = user32.NewProc("GetClassNameW")
	procSetWindowCompositionAttr = user32.NewProc("SetWindowCompositionAttribute")
	procDwmSetWindowAttribute    = dwmapi.NewProc("DwmSetWindowAttribute")
)

const (
	dwmaWindowCornerPreference = 33
	dwmaBorderColor            = 34
	dwmaSystemBackdropType     = 38
	dwmcpDoNotRound            = 1
	dwmColorNone               = 0xFFFFFFFE
	dwmsbtNone                 = 1
	wcaAccentPolicy            = 19
)

type accentPolicy struct {
	AccentState   uint32
	AccentFlags   uint32
	GradientColor uint32
	AnimationID   uint32
}

type compositionData struct {
	Attrib uint32
	PvData unsafe.Pointer
	CbData uintptr
}

// findWindow returns the Wails main window of this process (class "wailsWindow"), or 0.
func findWindow() uintptr {
	pid := uint32(os.Getpid())
	var found uintptr
	cb := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		var wpid uint32
		procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&wpid)))
		if wpid != pid {
			return 1
		}
		buf := make([]uint16, 64)
		procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if syscall.UTF16ToString(buf) == "wailsWindow" {
			found = hwnd
			return 0
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)
	return found
}

func dwmSet(hwnd uintptr, attr uint32, val uint32) {
	if procDwmSetWindowAttribute.Find() != nil {
		return
	}
	procDwmSetWindowAttribute.Call(hwnd, uintptr(attr), uintptr(unsafe.Pointer(&val)), unsafe.Sizeof(val))
}

// ClearChrome waits (up to ~5s) for the main window, then removes the OS chrome. Unsupported
// attributes are ignored by DWM, so this is safe on Windows 10 and 11 alike.
func ClearChrome() {
	var hwnd uintptr
	for i := 0; i < 50 && hwnd == 0; i++ {
		if hwnd = findWindow(); hwnd == 0 {
			time.Sleep(100 * time.Millisecond)
		}
	}
	if hwnd == 0 {
		return
	}
	dwmSet(hwnd, dwmaWindowCornerPreference, dwmcpDoNotRound) // Win11: no OS-rounded corners
	dwmSet(hwnd, dwmaBorderColor, dwmColorNone)               // Win11: no 1px accent border
	dwmSet(hwnd, dwmaSystemBackdropType, dwmsbtNone)          // Win11 22H2+: no Mica/Acrylic
	// Windows 10 path: Wails turns on DWM blur-behind for translucent windows; switch it off so
	// transparent pixels show the desktop as-is.
	if procSetWindowCompositionAttr.Find() == nil {
		ap := accentPolicy{AccentState: 0}
		data := compositionData{Attrib: wcaAccentPolicy, PvData: unsafe.Pointer(&ap), CbData: unsafe.Sizeof(ap)}
		procSetWindowCompositionAttr.Call(hwnd, uintptr(unsafe.Pointer(&data)))
	}
}
