package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var progressGDI = syscall.NewLazyDLL("gdi32.dll")

type progressRect struct{ left, top, right, bottom int32 }
type progressBitmapInfo struct {
	size                        uint32
	width, height               int32
	planes, bitCount            uint16
	compression, sizeImage      uint32
	xPels, yPels                int32
	colorsUsed, colorsImportant uint32
}

func progressClientRect(hwnd uintptr) progressRect {
	var r progressRect
	progressUser32.NewProc("GetClientRect").Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r
}
func progressScale(v int32, size int32, design int32) int32 {
	return int32(int64(v) * int64(size) / int64(design))
}
func progressColor(r, g, b byte) uintptr { return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16 }

func progressText(hdc uintptr, x, y int32, text string, size, weight int32, color uintptr) {
	wide, err := syscall.UTF16FromString(text)
	if err != nil {
		return
	}
	face, _ := syscall.UTF16PtrFromString("Segoe UI")
	font, _, _ := progressGDI.NewProc("CreateFontW").Call(uintptr(-size), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(face)))
	if font == 0 {
		return
	}
	old, _, _ := progressGDI.NewProc("SelectObject").Call(hdc, font)
	progressGDI.NewProc("SetTextColor").Call(hdc, color)
	progressGDI.NewProc("SetBkMode").Call(hdc, 1) // TRANSPARENT
	progressGDI.NewProc("TextOutW").Call(hdc, uintptr(x), uintptr(y), uintptr(unsafe.Pointer(&wide[0])), uintptr(len(wide)-1))
	progressGDI.NewProc("SelectObject").Call(hdc, old)
	progressGDI.NewProc("DeleteObject").Call(font)
}

func paintProgressWindow(hwnd uintptr, field *bootstrapAmbient, percent int) {
	// This aligned buffer holds PAINTSTRUCT on both 32- and 64-bit Windows.
	var paint [16]uintptr
	hdc, _, _ := progressUser32.NewProc("BeginPaint").Call(hwnd, uintptr(unsafe.Pointer(&paint[0])))
	if hdc == 0 {
		return
	}
	defer progressUser32.NewProc("EndPaint").Call(hwnd, uintptr(unsafe.Pointer(&paint[0])))
	r := progressClientRect(hwnd)
	width, height := r.right-r.left, r.bottom-r.top
	if width <= 0 || height <= 0 {
		return
	}
	renderProgress(hdc, width, height, field, percent)
}

// renderProgress also accepts an off-screen HDC for native regression tests.
func renderProgress(hdc uintptr, width, height int32, field *bootstrapAmbient, percent int) {
	pixels := field.background()
	info := progressBitmapInfo{size: 40, width: ambientWidth, height: -ambientHeight, planes: 1, bitCount: 32}
	progressGDI.NewProc("SetStretchBltMode").Call(hdc, 4) // HALFTONE
	progressGDI.NewProc("SetBrushOrgEx").Call(hdc, 0, 0, 0)
	progressGDI.NewProc("StretchDIBits").Call(hdc, 0, 0, uintptr(width), uintptr(height), 0, 0, ambientWidth, ambientHeight, uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&info)), 0, 0x00cc0020)
	x := func(n int32) int32 { return progressScale(n, width, 720) }
	y := func(n int32) int32 { return progressScale(n, height, 400) }
	fontSize := func(n int32) int32 {
		size := y(n)
		if size < 8 {
			return 8
		}
		return size
	}
	white, muted, accent := progressColor(244, 243, 248), progressColor(167, 168, 169), progressColor(207, 195, 247)
	progressText(hdc, x(48), y(25), "MAGNOLIA  /  SETUP", fontSize(11), 700, accent)
	progressText(hdc, x(48), y(60), "Preparing Magnolia", fontSize(25), 700, white)
	progressText(hdc, x(48), y(100), "A little more room to create.", fontSize(12), 400, muted)
	progressText(hdc, x(48), y(159), "GETTING THINGS READY", fontSize(11), 700, muted)
	progressText(hdc, x(48), y(184), "Downloading the installer", fontSize(17), 600, white)
	detail := "An internet connection is required."
	if percent >= 100 {
		detail = "Download complete. Checking files..."
	}
	progressText(hdc, x(48), y(214), detail, fontSize(12), 400, muted)
	progressText(hdc, x(48), y(258), fmt.Sprintf("%d%%", percent), fontSize(13), 700, white)
	progressText(hdc, x(48), y(336), "Setup will open automatically when ready.", fontSize(11), 400, muted)
}

// Respect Windows' client-area animation preference when available.
func progressAnimationsEnabled() bool {
	enabled := int32(1)
	ok, _, _ := progressUser32.NewProc("SystemParametersInfoW").Call(0x1042, 0, uintptr(unsafe.Pointer(&enabled)), 0)
	return ok == 0 || enabled != 0
}
