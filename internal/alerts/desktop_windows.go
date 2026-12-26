package alerts

import (
	"context"
	"golang.org/x/sys/windows"
	"runtime"
	"time"
	"unsafe"
)

const supported = true

// Layout of NOTIFYICONDATAW from shellapi.h. Windows controls actual display,
// sound and quiet hours. No executable, command interpreter or network involved.
type trayIcon struct {
	Size                uint32
	Window              uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, Mask         uint32
	Info                [256]uint16
	Version             uint32
	Title               [64]uint16
	InfoFlags           uint32
	GUID                windows.GUID
	Balloon             uintptr
}

var (
	user32        = windows.NewLazySystemDLL("user32.dll")
	createWindow  = user32.NewProc("CreateWindowExW")
	destroyWindow = user32.NewProc("DestroyWindow")
	loadIcon      = user32.NewProc("LoadIconW")
	peek          = user32.NewProc("PeekMessageW")
	dispatch      = user32.NewProc("DispatchMessageW")
	tray          = windows.NewLazySystemDLL("shell32.dll").NewProc("Shell_NotifyIconW")
)

// Notify owns a short-lived hidden window on one thread. The icon is removed
// after the notification or on shutdown. Never block the SSH sampler.
func Notify(ctx context.Context, text string) bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class, _ := windows.UTF16PtrFromString("STATIC")
	h, _, _ := createWindow.Call(0, uintptr(unsafe.Pointer(class)), 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if h == 0 {
		return false
	}
	defer destroyWindow.Call(h)
	icon, _, _ := loadIcon.Call(0, 32512)
	if icon == 0 {
		return false
	}
	data := trayIcon{Window: h, ID: 1, Flags: 2 | 4, Icon: icon, InfoFlags: 1 | 0x80}
	data.Size = uint32(unsafe.Sizeof(data))
	title, _ := windows.UTF16FromString("ComputeHub")
	info, err := windows.UTF16FromString(text)
	if err != nil {
		return false
	}
	copy(data.Tip[:], title)
	copy(data.Title[:], title)
	copy(data.Info[:255], info)
	call := func(op uintptr) bool {
		ok, _, _ := tray.Call(op, uintptr(unsafe.Pointer(&data)))
		return ok != 0
	}
	if !call(0) {
		return false
	} // NIM_ADD
	defer call(2) // NIM_DELETE
	data.Version = 4
	call(4)           // NIM_SETVERSION
	data.Flags = 0x10 // NIF_INFO
	if !call(1) {
		return false
	}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	timeout := time.NewTimer(14 * time.Second)
	defer timeout.Stop()
	for {
		select {
		case <-ctx.Done():
			return true
		case <-timeout.C:
			return true
		case <-ticker.C:
			var msg [8]uintptr
			for {
				ok, _, _ := peek.Call(uintptr(unsafe.Pointer(&msg)), h, 0, 0, 1)
				if ok == 0 {
					break
				}
				dispatch.Call(uintptr(unsafe.Pointer(&msg)))
			}
		}
	}
}
