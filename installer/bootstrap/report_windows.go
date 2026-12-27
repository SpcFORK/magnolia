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
		0x10c00000, 0x80000000, 0x80000000, 460, 140, 0, 0, 0, 0)
	if hwnd == 0 {
		return 0, 0, errors.New("unable to open download progress window")
	}
	barClass, _ := syscall.UTF16PtrFromString("msctls_progress32")
	bar, _, _ := progressCreate.Call(0, uintptr(unsafe.Pointer(barClass)), 0,
		0x50000000, 15, 45, 415, 24, hwnd, 0, 0, 0)
	if bar == 0 {
		progressDestroy.Call(hwnd)
		return 0, 0, errors.New("unable to create download progress bar")
	}
	progressSend.Call(bar, 0x0406, 0, 100) // PBM_SETRANGE32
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
	done := make(chan error, 1)
	go func() {
		last := -1
		err := fn(func(done, total int64) {
			percent, ok := progressPercent(done, total)
			if !ok {
				return
			}
			if percent != last {
				post.Call(bar, 0x0402, uintptr(percent), 0)
				last = percent
			} // PBM_SETPOS
		})
		done <- err
		post.Call(hwnd, 0x8001, 0, 0)
	}()
	// MSG fits in 64 bytes on both supported pointer sizes.
	var msg [64]byte
	for {
		result, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0)
		if int32(result) <= 0 {
			break
		}
		offset := unsafe.Sizeof(uintptr(0))
		if *(*uint32)(unsafe.Pointer(&msg[offset])) == 0x8001 {
			break
		}
		translate.Call(uintptr(unsafe.Pointer(&msg[0])))
		dispatch.Call(uintptr(unsafe.Pointer(&msg[0])))
	}
	progressDestroy.Call(hwnd)
	return <-done
}
