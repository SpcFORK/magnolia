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
	layout, err := bootstrapUILayout()
	if err != nil {
		return
	}
	x := func(n int32) int32 { return progressScale(n, width, layout.Width) }
	y := func(n int32) int32 { return progressScale(n, height, layout.Height) }
	fontSize := func(n int32) int32 {
		size := y(n)
		if size < 8 {
			return 8
		}
		return size
	}
	// Only two pen colors are used. Reuse them for all strokes in this paint,
	// restoring the previous object after each stroke before deleting either.
	lightPen, _, _ := progressGDI.NewProc("CreatePen").Call(0, 1, progressColor(157, 180, 208))
	darkPen, _, _ := progressGDI.NewProc("CreatePen").Call(0, 1, progressColor(134, 157, 194))
	for row := 0; row < 11; row++ {
		pen := lightPen
		if row%3 == 0 {
			pen = darkPen
		}
		if pen == 0 {
			continue
		}
		old, _, _ := progressGDI.NewProc("SelectObject").Call(hdc, pen)
		if old == 0 || old == ^uintptr(0) {
			continue
		}
		points := [24]struct{ x, y int32 }{}
		for i := range points {
			px := 490 + i*10
			points[i].x, points[i].y = x(int32(px)), y(int32(contourY(row, px, field.t)))
		}
		progressGDI.NewProc("Polyline").Call(hdc, uintptr(unsafe.Pointer(&points[0])), uintptr(len(points)))
		progressGDI.NewProc("SelectObject").Call(hdc, old)
	}
	if lightPen != 0 {
		progressGDI.NewProc("DeleteObject").Call(lightPen)
	}
	if darkPen != 0 {
		progressGDI.NewProc("DeleteObject").Call(darkPen)
	}
	// Render the retained UI's text operations; the progress node is hosted
	// by a native progress control for its accessibility semantics.
	for _, node := range layout.Nodes {
		op := node.Draw
		var text string
		switch node.Role {
		case "title":
			text = op.Text
			if percent >= 100 {
				text = layout.VerifyingText
			}
		case "percentage":
			text = fmt.Sprintf("%d%%", percent)
		default:
			continue
		}
		progressText(hdc, x(op.X), y(op.Y), text, fontSize(op.FontSize), op.FontWeight, uintptr(op.Color&0xffffff))
	}
}

// Respect Windows' client-area animation preference when available.
func progressAnimationsEnabled() bool {
	enabled := int32(1)
	ok, _, _ := progressUser32.NewProc("SystemParametersInfoW").Call(0x1042, 0, uintptr(unsafe.Pointer(&enabled)), 0)
	return ok == 0 || enabled != 0
}
