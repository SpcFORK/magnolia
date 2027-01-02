package main

import (
	"errors"
	"runtime"
	"syscall"
	"time"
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
	layout, err := bootstrapUILayout()
	if err != nil {
		return 0, 0, err
	}
	progress := layout.Nodes[2].Draw
	init := syscall.NewLazyDLL("comctl32.dll").NewProc("InitCommonControlsEx")
	controls := struct{ size, classes uint32 }{8, 0x20} // ICC_PROGRESS_CLASS
	ok, _, _ := init.Call(uintptr(unsafe.Pointer(&controls)))
	if ok == 0 {
		return 0, 0, errors.New("unable to initialize the download progress control")
	}
	// Opt in before the first HWND; otherwise Windows bitmap-scales the UI.
	if proc := progressUser32.NewProc("SetProcessDpiAwarenessContext"); proc.Find() == nil {
		proc.Call(^uintptr(3)) // PER_MONITOR_AWARE_V2 (-4)
	}
	dpi := uintptr(96)
	if proc := progressUser32.NewProc("GetDpiForSystem"); proc.Find() == nil {
		if value, _, _ := proc.Call(); value > 0 {
			dpi = value
		}
	}
	rc := progressRect{right: int32(720 * dpi / 96), bottom: int32(400 * dpi / 96)}
	if proc := progressUser32.NewProc("AdjustWindowRectExForDpi"); proc.Find() == nil {
		proc.Call(uintptr(unsafe.Pointer(&rc)), 0x12c00000, 0, 0, dpi)
	} else {
		progressUser32.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&rc)), 0x12c00000, 0, 0)
	}
	class, _ := syscall.UTF16PtrFromString("STATIC")
	text, _ := syscall.UTF16PtrFromString("Magnolia Setup")
	hwnd, _, _ := progressCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(text)),
		0x12c00000, 0x80000000, 0x80000000, uintptr(rc.right-rc.left), uintptr(rc.bottom-rc.top), 0, 0, 0, 0)
	if hwnd == 0 {
		return 0, 0, errors.New("unable to open download progress window")
	}
	barClass, _ := syscall.UTF16PtrFromString("msctls_progress32")
	bar, _, _ := progressCreate.Call(0, uintptr(unsafe.Pointer(barClass)), 0,
		0x50000000, uintptr(progress.X), uintptr(progress.Y), uintptr(progress.W), uintptr(progress.H), hwnd, 0, 0, 0)
	if bar == 0 {
		progressDestroy.Call(hwnd)
		return 0, 0, errors.New("unable to create download progress bar")
	}
	progressSend.Call(bar, 0x0406, 0, 100)                               // PBM_SETRANGE32
	progressSend.Call(bar, 0x2001, 0, uintptr(progress.Color&0xffffff))  // PBM_SETBKCOLOR
	progressSend.Call(bar, 0x0409, 0, uintptr(layout.BarColor&0xffffff)) // PBM_SETBARCOLOR
	r := progressClientRect(hwnd)
	progressUser32.NewProc("MoveWindow").Call(bar, uintptr(progressScale(progress.X, r.right, layout.Width)), uintptr(progressScale(progress.Y, r.bottom, layout.Height)), uintptr(progressScale(progress.W, r.right, layout.Width)), uintptr(progressScale(progress.H, r.bottom, layout.Height)), 1)
	return hwnd, bar, nil
}

// Keep a responsive native status window visible while the download runs. No
// downloaded code is executed until the worker has verified its digest.
func withProgress(fn func(func(int64, int64)) error) error {
	return withProgressAnimation(fn, progressAnimationsEnabled())
}

func withProgressAnimation(fn func(func(int64, int64)) error, animate bool) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hwnd, bar, err := createProgressWindow()
	if err != nil {
		return err
	}
	view, err := installProgressView(hwnd, bar)
	if err != nil {
		progressDestroy.Call(hwnd)
		return err
	}
	getMessage := progressUser32.NewProc("GetMessageW")
	translate := progressUser32.NewProc("TranslateMessage")
	dispatch := progressUser32.NewProc("DispatchMessageW")
	post := progressUser32.NewProc("PostMessageW")
	progressUser32.NewProc("InvalidateRect").Call(hwnd, 0, 0)

	// A coalesced posted frame cannot be starved behind the low-priority
	// WM_TIMER queue. Simulation and painting remain on the window thread.
	stop := make(chan struct{})
	tickerDone := make(chan struct{})
	if animate {
		go func() {
			defer close(tickerDone)
			ticker := time.NewTicker(50 * time.Millisecond)
			defer ticker.Stop()
			for {
				select {
				case <-stop:
					return
				case <-ticker.C:
					if view.pending.CompareAndSwap(false, true) {
						if ok, _, _ := post.Call(hwnd, progressFrameMessage, 0, 0); ok == 0 {
							view.pending.Store(false)
						}
					}
				}
			}
		}()
	} else {
		close(tickerDone)
	}
	done := make(chan error, 1)
	go func() {
		last := -1
		err := fn(func(done, total int64) {
			percent, ok := progressPercent(done, total)
			if ok && percent != last {
				post.Call(hwnd, progressValueMessage, uintptr(percent), 0)
				last = percent
			}
		})
		done <- err
		post.Call(hwnd, progressDoneMessage, 0, 0)
	}()
	var msg progressMessage
	for {
		result, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(result) <= 0 {
			break
		}
		if msg.hwnd == hwnd && msg.message == progressDoneMessage {
			break
		}
		translate.Call(uintptr(unsafe.Pointer(&msg)))
		dispatch.Call(uintptr(unsafe.Pointer(&msg)))
	}
	close(stop)
	<-tickerDone
	removeProgressView(view)
	progressDestroy.Call(hwnd)
	return <-done
}
