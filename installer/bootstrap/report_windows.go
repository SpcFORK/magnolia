package main

import (
	"errors"
	"runtime"
	"syscall"
	"unsafe"
)

var progressUser32 = syscall.NewLazyDLL("user32.dll")
var progressCreate = progressUser32.NewProc("CreateWindowExW")
var progressSend = progressUser32.NewProc("SendMessageW")
var progressDestroy = progressUser32.NewProc("DestroyWindow")

// MSG uses pointer-sized HWND/WPARAM/LPARAM with natural Windows alignment.
type progressMessage struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	x, y    int32
	private uint32
}

func reportError(message string) {
	text, err := syscall.UTF16PtrFromString(message)
	if err != nil {
		return
	}
	title, _ := syscall.UTF16PtrFromString("Magnolia Setup")
	progressUser32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x10)
}

// Create a native progress control on the same thread as its message loop.
func createProgressWindow() (uintptr, uintptr, error) {
	init := syscall.NewLazyDLL("comctl32.dll").NewProc("InitCommonControlsEx")
	controls := struct{ size, classes uint32 }{8, 0x20} // ICC_PROGRESS_CLASS
	ok, _, _ := init.Call(uintptr(unsafe.Pointer(&controls)))
	if ok == 0 {
		return 0, 0, errors.New("unable to initialize the download progress control")
	}
	class, _ := syscall.UTF16PtrFromString("STATIC")
	text, _ := syscall.UTF16PtrFromString("Downloading Magnolia Setup. An internet connection is required.")
	hwnd, _, _ := progressCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(text)),
		0x12c00000, 0x80000000, 0x80000000, 720, 440, 0, 0, 0, 0)
	if hwnd == 0 {
		return 0, 0, errors.New("unable to open download progress window")
	}
	barClass, _ := syscall.UTF16PtrFromString("msctls_progress32")
	bar, _, _ := progressCreate.Call(0, uintptr(unsafe.Pointer(barClass)), 0,
		0x50000000, 48, 290, 410, 14, hwnd, 0, 0, 0)
	if bar == 0 {
		progressDestroy.Call(hwnd)
		return 0, 0, errors.New("unable to create download progress bar")
	}
	progressSend.Call(bar, 0x0406, 0, 100)                          // PBM_SETRANGE32
	progressSend.Call(bar, 0x2001, 0, progressColor(46, 44, 54))    // PBM_SETBKCOLOR
	progressSend.Call(bar, 0x0409, 0, progressColor(207, 195, 247)) // PBM_SETBARCOLOR
	r := progressClientRect(hwnd)
	progressUser32.NewProc("MoveWindow").Call(bar, uintptr(progressScale(48, r.right, 720)), uintptr(progressScale(290, r.bottom, 400)), uintptr(progressScale(410, r.right, 720)), uintptr(progressScale(14, r.bottom, 400)), 1)
	return hwnd, bar, nil
}

// Keep a responsive native status window visible while the download runs. No
// downloaded code is executed until the worker has verified its digest.
func withProgress(fn func(func(int64, int64)) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hwnd, bar, err := createProgressWindow()
	if err != nil {
		return err
	}
	getMessage := progressUser32.NewProc("GetMessageW")
	translate := progressUser32.NewProc("TranslateMessage")
	dispatch := progressUser32.NewProc("DispatchMessageW")
	post := progressUser32.NewProc("PostMessageW")
	invalidate := progressUser32.NewProc("InvalidateRect")
	field := newBootstrapAmbient()
	percent := 0
	if progressAnimationsEnabled() {
		progressUser32.NewProc("SetTimer").Call(hwnd, 1, 100, 0)
	}
	defer progressUser32.NewProc("KillTimer").Call(hwnd, 1)
	invalidate.Call(hwnd, 0, 0)
	done := make(chan error, 1)
	go func() {
		last := -1
		err := fn(func(done, total int64) {
			percent, ok := progressPercent(done, total)
			if !ok {
				return
			}
			if percent != last {
				post.Call(hwnd, 0x8002, uintptr(percent), 0)
				last = percent
			}
		})
		done <- err
		post.Call(hwnd, 0x8001, 0, 0)
	}()
	var msg progressMessage
	for {
		result, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(result) <= 0 {
			break
		}
		if msg.hwnd == hwnd {
			switch msg.message {
			case 0x8001: // download finished
				progressDestroy.Call(hwnd)
				return <-done
			case 0x8002: // queued progress update; Win32 calls stay on this thread
				percent = int(msg.wParam)
				progressSend.Call(bar, 0x0402, uintptr(percent), 0) // PBM_SETPOS
				invalidate.Call(hwnd, 0, 0)
				continue
			case 0x0113: // WM_TIMER
				field.step()
				invalidate.Call(hwnd, 0, 0)
				continue
			case 0x000f: // WM_PAINT
				paintProgressWindow(hwnd, field, percent)
				continue
			}
		}
		translate.Call(uintptr(unsafe.Pointer(&msg)))
		dispatch.Call(uintptr(unsafe.Pointer(&msg)))
	}
	progressDestroy.Call(hwnd)
	return <-done
}
