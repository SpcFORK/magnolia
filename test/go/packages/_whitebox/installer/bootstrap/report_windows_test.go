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
	// The native, accessible progress control uses the compiled UI node's
	// position and size, scaled to the real client area.
	layout, err := bootstrapUILayout()
	if err != nil {
		t.Fatal(err)
	}
	client := progressClientRect(hwnd)
	var rect progressRect
	if ok, _, _ := progressUser32.NewProc("GetWindowRect").Call(bar, uintptr(unsafe.Pointer(&rect))); ok == 0 {
		t.Fatal("cannot measure progress control")
	}
	if ok, _, _ := progressUser32.NewProc("ScreenToClient").Call(hwnd, uintptr(unsafe.Pointer(&rect.left))); ok == 0 {
		t.Fatal("cannot map progress origin")
	}
	if ok, _, _ := progressUser32.NewProc("ScreenToClient").Call(hwnd, uintptr(unsafe.Pointer(&rect.right))); ok == 0 {
		t.Fatal("cannot map progress extent")
	}
	op := layout.Nodes[2].Draw
	if rect.left != progressScale(op.X, client.right, layout.Width) || rect.top != progressScale(op.Y, client.bottom, layout.Height) || rect.right-rect.left != progressScale(op.W, client.right, layout.Width) || rect.bottom-rect.top != progressScale(op.H, client.bottom, layout.Height) {
		t.Fatalf("native control bounds do not match retained UI: %+v", rect)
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
	// An early window-creation failure is received by the readiness select.
	// The deferred cleanup must not wait for the same result a second time.
	finishedConsumed := false
	go func() {
		finished <- withProgress(func(update func(int64, int64)) error {
			update(37, 100)
			close(ready)
			<-release
			return nil
		})
	}()
	defer func() {
		close(release)
		if finishedConsumed {
			return
		}
		select {
		case err := <-finished:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			t.Error("progress window did not stop")
		}
	}()
	select {
	case <-ready:
	case err := <-finished:
		finishedConsumed = true
		t.Fatalf("progress window failed: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("progress window did not start")
	}
	class, _ := syscall.UTF16PtrFromString("STATIC")
	title, _ := syscall.UTF16PtrFromString("Magnolia Setup")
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
	// The 0,0 cell is the light base, with top-down BGRX byte order.
	if pixels[0] != 253 || pixels[1] != 250 || pixels[2] != 248 {
		t.Fatalf("background pixel = %v", pixels[:4])
	}
	// Real GDI output must change with the shader clock, not just its model.
	frame := append([]byte(nil), pixels...)
	for i := 0; i < 12; i++ {
		field.step()
	}
	renderProgress(hdc, 720, 400, field, 37)
	progressGDI.NewProc("GdiFlush").Call()
	if string(frame) == string(pixels) {
		t.Fatal("shader did not change the rendered window")
	}
	// Percent text changes while the background remains fixed.
	before := append([]byte(nil), pixels...)
	renderProgress(hdc, 720, 400, field, 88)
	progressGDI.NewProc("GdiFlush").Call()
	if string(before) == string(pixels) {
		t.Fatal("progress update did not change rendered text")
	}
}

// Exercise the real window procedure, not just the off-screen renderer. The
// ticker must lead to dispatched paints even while the worker is blocked.
func TestNativeProgressAnimationAndRepaint(t *testing.T) {
	for _, animate := range []bool{true, false} {
		t.Run(map[bool]string{true: "animated", false: "reduced-motion"}[animate], func(t *testing.T) {
			ready, release, finished := make(chan struct{}), make(chan struct{}), make(chan error, 1)
			finishedConsumed := false
			go func() {
				finished <- withProgressAnimation(func(update func(int64, int64)) error {
					update(37, 100)
					close(ready)
					<-release
					return nil
				}, animate)
			}()
			defer func() {
				close(release)
				if finishedConsumed {
					return
				}
				select {
				case err := <-finished:
					if err != nil {
						t.Error(err)
					}
				case <-time.After(5 * time.Second):
					t.Error("window did not stop")
				}
			}()
			select {
			case <-ready:
			case err := <-finished:
				finishedConsumed = true
				t.Fatalf("window failed: %v", err)
			case <-time.After(5 * time.Second):
				t.Fatal("window did not start")
			}
			class, _ := syscall.UTF16PtrFromString("STATIC")
			title, _ := syscall.UTF16PtrFromString("Magnolia Setup")
			hwnd, _, _ := progressUser32.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)))
			value, ok := progressViews.Load(hwnd)
			if !ok {
				t.Fatal("window procedure not installed")
			}
			view := value.(*progressView)
			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) && view.paints.Load() == 0 {
				time.Sleep(10 * time.Millisecond)
			}
			if view.paints.Load() == 0 {
				t.Fatal("initial paint missing")
			}
			before := view.paints.Load()
			// WM_PAINT sent synchronously is not removed by the GetMessage loop.
			// It must still be handled by the window procedure.
			progressUser32.NewProc("InvalidateRect").Call(hwnd, 0, 0)
			progressSend.Call(hwnd, 0x000f, 0, 0)
			if view.paints.Load() <= before {
				t.Fatal("synchronous repaint was not handled")
			}
			if animate {
				deadline = time.Now().Add(5 * time.Second)
				for time.Now().Before(deadline) && view.paintedTick.Load() < 2 {
					time.Sleep(10 * time.Millisecond)
				}
				if view.paintedTick.Load() < 2 {
					t.Fatalf("animation paints missing, ticks=%d painted=%d", view.ticks.Load(), view.paintedTick.Load())
				}
			} else {
				time.Sleep(300 * time.Millisecond)
				if view.ticks.Load() != 0 {
					t.Fatal("reduced-motion window animated")
				}
			}
		})
	}
}

func TestNativeProgressAnimatedPixels(t *testing.T) {
	field := newBootstrapAmbient()
	before := field.background()
	field.step()
	after := field.background()
	if before == after {
		t.Fatal("animation did not change the displayed DIB pixels")
	}
}

func TestNativeProgressResizeKeepsBarAligned(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hwnd, bar, err := createProgressWindow()
	if err != nil {
		t.Fatal(err)
	}
	defer progressDestroy.Call(hwnd)
	view, err := installProgressView(hwnd, bar)
	if err != nil {
		t.Fatal(err)
	}
	defer removeProgressView(view)
	progressUser32.NewProc("SetWindowPos").Call(hwnd, 0, 0, 0, 1080, 680, 0x16)
	r := progressClientRect(hwnd)
	var rect progressRect
	progressUser32.NewProc("GetWindowRect").Call(bar, uintptr(unsafe.Pointer(&rect)))
	progressUser32.NewProc("ScreenToClient").Call(hwnd, uintptr(unsafe.Pointer(&rect.left)))
	progressUser32.NewProc("ScreenToClient").Call(hwnd, uintptr(unsafe.Pointer(&rect.right)))
	layout, _ := bootstrapUILayout()
	p := layout.Nodes[2].Draw
	if rect.left != progressScale(p.X, r.right, layout.Width) || rect.top != progressScale(p.Y, r.bottom, layout.Height) || rect.right-rect.left != progressScale(p.W, r.right, layout.Width) || rect.bottom-rect.top != progressScale(p.H, r.bottom, layout.Height) {
		t.Fatalf("progress bar out of alignment after resize: client=%+v bar=%+v", r, rect)
	}
}

func TestNativeProgressDPIChange(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hwnd, bar, err := createProgressWindow()
	if err != nil {
		t.Fatal(err)
	}
	defer progressDestroy.Call(hwnd)
	view, err := installProgressView(hwnd, bar)
	if err != nil {
		t.Fatal(err)
	}
	defer removeProgressView(view)
	suggested := progressRect{left: 20, top: 20, right: 920, bottom: 520}
	progressSend.Call(hwnd, 0x02e0, 144|144<<16, uintptr(unsafe.Pointer(&suggested)))
	var outer, child progressRect
	progressUser32.NewProc("GetWindowRect").Call(hwnd, uintptr(unsafe.Pointer(&outer)))
	if outer != suggested {
		t.Fatalf("DPI suggested rect not applied: got %+v want %+v", outer, suggested)
	}
	client := progressClientRect(hwnd)
	progressUser32.NewProc("GetWindowRect").Call(bar, uintptr(unsafe.Pointer(&child)))
	progressUser32.NewProc("ScreenToClient").Call(hwnd, uintptr(unsafe.Pointer(&child.left)))
	progressUser32.NewProc("ScreenToClient").Call(hwnd, uintptr(unsafe.Pointer(&child.right)))
	layout, _ := bootstrapUILayout()
	p := layout.Nodes[2].Draw
	if child.left != progressScale(p.X, client.right, layout.Width) || child.top != progressScale(p.Y, client.bottom, layout.Height) || child.right-child.left != progressScale(p.W, client.right, layout.Width) || child.bottom-child.top != progressScale(p.H, client.bottom, layout.Height) {
		t.Fatalf("progress bar out of alignment after DPI change: client=%+v bar=%+v", client, child)
	}
}
