package main

import (
	"errors"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestNativeProgressControl(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hwnd, bar, err := createProgressWindow()
	if err != nil {
		t.Fatal(err)
	}
	defer progressDestroy.Call(hwnd)
	if visible, _, _ := progressUser32.NewProc("IsWindowVisible").Call(bar); visible == 0 {
		t.Fatal("progress bar is not visible")
	}
	progressSend.Call(bar, 0x0402, 42, 0)
	if pos, _, _ := progressSend.Call(bar, 0x0408, 0, 0); pos != 42 {
		t.Fatalf("progress control position = %d", pos)
	}
	progressSend.Call(bar, 0x0402, 100, 0)
	if pos, _, _ := progressSend.Call(bar, 0x0408, 0, 0); pos != 100 {
		t.Fatalf("progress control position = %d", pos)
	}
}

func TestNativeProgressPropagatesError(t *testing.T) {
	sentinel := errors.New("download failed")
	err := withProgress(func(update func(int64, int64)) error { update(0, 100); update(42, 100); return sentinel })
	if !errors.Is(err, sentinel) {
		t.Fatalf("got %v", err)
	}
}

func TestNativeProgressCallbackMovesBar(t *testing.T) {
	ready := make(chan struct{})
	release := make(chan struct{})
	finished := make(chan error, 1)
	go func() {
		finished <- withProgress(func(update func(int64, int64)) error {
			update(37, 100)
			close(ready)
			<-release
			return nil
		})
	}()
	defer close(release)
	select {
	case <-ready:
	case err := <-finished:
		t.Fatalf("progress window failed: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("progress window did not start")
	}
	class, _ := syscall.UTF16PtrFromString("STATIC")
	title, _ := syscall.UTF16PtrFromString("Downloading Magnolia Setup. An internet connection is required.")
	barClass, _ := syscall.UTF16PtrFromString("msctls_progress32")
	find := progressUser32.NewProc("FindWindowW")
	child := progressUser32.NewProc("FindWindowExW")
	hwnd, _, _ := find.Call(uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)))
	if hwnd == 0 {
		t.Fatal("progress window not found")
	}
	bar, _, _ := child.Call(hwnd, 0, uintptr(unsafe.Pointer(barClass)), 0)
	if bar == 0 {
		t.Fatal("progress bar not found")
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		pos, _, _ := progressSend.Call(bar, 0x0408, 0, 0)
		if pos == 37 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("download callback did not update the progress control")
}

func TestNativeProgressPaintToMemory(t *testing.T) {
	hdc, _, _ := progressGDI.NewProc("CreateCompatibleDC").Call(0)
	if hdc == 0 {
		t.Fatal("cannot create memory DC")
	}
	defer progressGDI.NewProc("DeleteDC").Call(hdc)
	info := progressBitmapInfo{size: 40, width: 720, height: -400, planes: 1, bitCount: 32}
	var data uintptr
	bitmap, _, _ := progressGDI.NewProc("CreateDIBSection").Call(hdc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&data)), 0, 0)
	if bitmap == 0 || data == 0 {
		t.Fatal("cannot create DIB section")
	}
	defer progressGDI.NewProc("DeleteObject").Call(bitmap)
	old, _, _ := progressGDI.NewProc("SelectObject").Call(hdc, bitmap)
	defer progressGDI.NewProc("SelectObject").Call(hdc, old)
	field := newBootstrapAmbient()
	renderProgress(hdc, 720, 400, field, 37)
	progressGDI.NewProc("GdiFlush").Call()
	pixels := unsafe.Slice((*byte)(unsafe.Pointer(data)), 720*400*4)
	// The 0,0 cell is the dark base, with top-down BGRX byte order.
	if pixels[0] != 22 || pixels[1] != 19 || pixels[2] != 18 {
		t.Fatalf("background pixel = %v", pixels[:4])
	}
	// Percent text changes while the background remains fixed.
	before := append([]byte(nil), pixels...)
	renderProgress(hdc, 720, 400, field, 88)
	progressGDI.NewProc("GdiFlush").Call()
	if string(before) == string(pixels) {
		t.Fatal("progress update did not change rendered text")
	}
}
