package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

func reportError(message string) {
	text, err := syscall.UTF16PtrFromString(message)
	if err != nil {
		return
	}
	title, _ := syscall.UTF16PtrFromString("Magnolia Setup")
	proc := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	proc.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x10)
}

// Keep a responsive native status window visible while the download runs. No
// downloaded code is executed until the worker has verified its digest.
func withProgress(fn func() error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	user32 := syscall.NewLazyDLL("user32.dll")
	create := user32.NewProc("CreateWindowExW")
	getMessage := user32.NewProc("GetMessageW")
	translate := user32.NewProc("TranslateMessage")
	dispatch := user32.NewProc("DispatchMessageW")
	post := user32.NewProc("PostMessageW")
	destroy := user32.NewProc("DestroyWindow")
	class, _ := syscall.UTF16PtrFromString("STATIC")
	text, _ := syscall.UTF16PtrFromString("Downloading Magnolia Setup. This may take a few minutes...\r\n\r\nAn internet connection is required.")
	hwnd, _, _ := create.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(text)),
		0x10c00000, 0x80000000, 0x80000000, 460, 125, 0, 0, 0, 0)
	if hwnd == 0 {
		return fn()
	}
	done := make(chan error, 1)
	go func() { done <- fn(); post.Call(hwnd, 0x8001, 0, 0) }()
	// MSG fits in 64 bytes on both supported pointer sizes.
	var msg [64]byte
	for {
		result, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0)
		if int32(result) <= 0 {
			break
		}
		// message is immediately after hwnd (4 bytes on x86, 8 on x64).
		offset := unsafe.Sizeof(uintptr(0))
		if *(*uint32)(unsafe.Pointer(&msg[offset])) == 0x8001 {
			break
		}
		translate.Call(uintptr(unsafe.Pointer(&msg[0])))
		dispatch.Call(uintptr(unsafe.Pointer(&msg[0])))
	}
	destroy.Call(hwnd)
	return <-done
}
