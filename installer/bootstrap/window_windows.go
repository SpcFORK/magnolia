package main

import (
	"errors"
	"sync"
	"sync/atomic"
	"syscall"
)

const (
	progressDoneMessage  = 0x8001
	progressValueMessage = 0x8002
	progressFrameMessage = 0x8003
)

// All rendering state is owned by the window thread. The atomics allow tests
// to observe whether dispatched ticks are actually followed by WM_PAINT.
type progressView struct {
	hwnd, bar, originalProc uintptr
	field                   *bootstrapAmbient
	percent                 int
	pending                 atomic.Bool
	ticks                   atomic.Uint64
	paintedTick             atomic.Uint64
	paints                  atomic.Uint64
}

var progressViews sync.Map
var progressProc = syscall.NewCallback(progressWindowProc)

func windowLongProc() *syscall.LazyProc {
	if ^uintptr(0) == uintptr(0xffffffff) {
		return progressUser32.NewProc("SetWindowLongW")
	}
	return progressUser32.NewProc("SetWindowLongPtrW")
}
func getWindowLongProc() *syscall.LazyProc {
	if ^uintptr(0) == uintptr(0xffffffff) {
		return progressUser32.NewProc("GetWindowLongW")
	}
	return progressUser32.NewProc("GetWindowLongPtrW")
}
func installProgressView(hwnd, bar uintptr) (*progressView, error) {
	const wndProcIndex = ^uintptr(3) // GWLP_WNDPROC, -4
	original, _, _ := getWindowLongProc().Call(hwnd, wndProcIndex)
	if original == 0 {
		return nil, errors.New("unable to read progress window procedure")
	}
	view := &progressView{hwnd: hwnd, bar: bar, originalProc: original, field: newBootstrapAmbient()}
	progressViews.Store(hwnd, view)
	previous, _, _ := windowLongProc().Call(hwnd, wndProcIndex, progressProc)
	if previous == 0 {
		progressViews.Delete(hwnd)
		return nil, errors.New("unable to configure progress window rendering")
	}
	view.originalProc = previous
	return view, nil
}

func removeProgressView(view *progressView) {
	const wndProcIndex = ^uintptr(3)
	// Revert before freeing the state, so future synchronous messages never
	// reach the callback after the window or its state has been destroyed.
	windowLongProc().Call(view.hwnd, wndProcIndex, view.originalProc)
	progressViews.Delete(view.hwnd)
}

func progressWindowProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	value, ok := progressViews.Load(hwnd)
	if !ok {
		result, _, _ := progressUser32.NewProc("DefWindowProcW").Call(hwnd, uintptr(message), wParam, lParam)
		return result
	}
	view := value.(*progressView)
	switch message {
	case 0x0014: // WM_ERASEBKGND: WM_PAINT covers the client area.
		return 1
	case 0x000f: // WM_PAINT, including synchronous repaint requests.
		paintProgressWindow(hwnd, view.field, view.percent)
		view.paintedTick.Store(view.ticks.Load())
		view.paints.Add(1)
		view.pending.Store(false)
		return 0
	case progressValueMessage:
		view.percent = int(wParam)
		progressSend.Call(view.bar, 0x0402, wParam, 0) // PBM_SETPOS
		progressUser32.NewProc("InvalidateRect").Call(hwnd, 0, 0)
		return 0
	case progressFrameMessage:
		if minimized, _, _ := progressUser32.NewProc("IsIconic").Call(hwnd); minimized == 0 {
			view.field.step()
			view.ticks.Add(1)
			if ok, _, _ := progressUser32.NewProc("InvalidateRect").Call(hwnd, 0, 0); ok == 0 {
				view.pending.Store(false)
			}
		} else {
			view.pending.Store(false)
		}
		return 0
	}
	result, _, _ := progressUser32.NewProc("CallWindowProcW").Call(view.originalProc, hwnd, uintptr(message), wParam, lParam)
	return result
}
