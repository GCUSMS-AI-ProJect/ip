//go:build windows

package hotkey

import (
	"runtime"
	"syscall"
	"unsafe"
)

const (
	modAlt       = 0x0001
	modNoRepeat  = 0x4000
	vkL          = 0x4C
	wmHotkey     = 0x0312
	wmQuit       = 0x0012
	hotkeyID     = 1
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	pRegisterHotKey  = user32.NewProc("RegisterHotKey")
	pUnregisterKey   = user32.NewProc("UnregisterHotKey")
	pGetMessageW     = user32.NewProc("GetMessageW")
	pPostThreadMsgW  = user32.NewProc("PostThreadMessageW")
	pGetCurThreadID  = kernel32.NewProc("GetCurrentThreadId")
)

type msg struct {
	HWND    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

type Listener struct {
	threadID uint32
}

// Start registers Alt+L globally on Windows to invoke onTrigger.
func Start(onTrigger func()) *Listener {
	l := &Listener{}
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		tid, _, _ := pGetCurThreadID.Call()
		l.threadID = uint32(tid)

		r, _, _ := pRegisterHotKey.Call(0, hotkeyID, modAlt|modNoRepeat, vkL)
		if r == 0 {
			return
		}
		defer pUnregisterKey.Call(0, hotkeyID)

		var m msg
		for {
			ret, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(ret) <= 0 {
				break
			}
			if m.Message == wmHotkey && m.WParam == hotkeyID && onTrigger != nil {
				go onTrigger()
			}
		}
	}()
	return l
}

func (l *Listener) Stop() {
	if l != nil && l.threadID != 0 {
		_, _, _ = pPostThreadMsgW.Call(uintptr(l.threadID), wmQuit, 0, 0)
	}
}
