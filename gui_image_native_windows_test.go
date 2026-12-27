//go:build windows

package main

import (
	"fmt"
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

// Exercise the actual GDI memory-DC path, not a mocked Windows backend.
func TestGUIWindowsDIBMatchesRunFallback(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	gdi := syscall.NewLazyDLL("gdi32.dll")
	createDC := gdi.NewProc("CreateCompatibleDC")
	createDIB := gdi.NewProc("CreateDIBSection")
	selectObject := gdi.NewProc("SelectObject")
	deleteObject := gdi.NewProc("DeleteObject")
	deleteDC := gdi.NewProc("DeleteDC")
	getPixel := gdi.NewProc("GetPixel")
	patBlt := gdi.NewProc("PatBlt")

	for _, bc := range []bool{false, true} {
		var dcs [2]uintptr
		for i := range dcs {
			dc, _, _ := createDC.Call(0)
			if dc == 0 {
				t.Fatal("CreateCompatibleDC failed")
			}
			info := struct {
				size                        uint32
				width, height               int32
				planes, bitCount            uint16
				compression, sizeImage      uint32
				xPels, yPels                int32
				colorsUsed, colorsImportant uint32
			}{size: 40, width: 8, height: -8, planes: 1, bitCount: 32}
			var bits uintptr
			bitmap, _, _ := createDIB.Call(dc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
			if bitmap == 0 || bits == 0 {
				deleteDC.Call(dc)
				t.Fatal("CreateDIBSection failed")
			}
			old, _, _ := selectObject.Call(dc, bitmap)
			if old == 0 || old == ^uintptr(0) {
				deleteObject.Call(bitmap)
				deleteDC.Call(dc)
				t.Fatal("SelectObject failed")
			}
			defer func() { selectObject.Call(dc, old); deleteObject.Call(bitmap); deleteDC.Call(dc) }()
			dcs[i] = dc
			if ok, _, _ := patBlt.Call(dc, 0, 0, 8, 8, 0x00ff0062); ok == 0 {
				t.Fatal("PatBlt failed")
			}
		}
		src := fmt.Sprintf(`
image := import('gui-image')
gui := import('GUI')
p := import('gui-pixels')
colors := [4294901760, 4294901760, 4278255360, 4278190335, 4278190080, 4278190080, 4294967295, 4278255360, 4294901760]
a := { type: :ok, backend: :windows, frameHdc: %d, hwnd: 0, width: 8, height: 8 }
b := { type: :ok, backend: :windows, frameHdc: %d, hwnd: 0, width: 8, height: 8 }
dib := image._windowsDib(a, 2, 3, 3, 3, colors)
fallback := image._windows(b, 2, 3, p.runs(3, 3, colors).value)
result := gui.drawPackedImageData(a, 2, 3, 3, 3, colors)
import('gui-draw').releaseResources(b)
[dib.type, dib.runs, fallback.type, fallback.runs, result.type, result.runs]`, dcs[0], dcs[1])
		if got := evalInstaller(t, src, bc).String(); got != "[:ok, 7, :ok, 7, :ok, 7]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
		colors := [3][3]uintptr{{0x0000ff, 0x0000ff, 0x00ff00}, {0xff0000, 0, 0}, {0xffffff, 0x00ff00, 0x0000ff}}
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				expected := uintptr(0xffffff)
				if x >= 2 && x < 5 && y >= 3 && y < 6 {
					expected = colors[y-3][x-2]
				}
				for i, dc := range dcs {
					got, _, _ := getPixel.Call(dc, uintptr(x), uintptr(y))
					if got != expected {
						t.Fatalf("bytecode=%v path=%d pixel %d,%d = %#x, want %#x", bc, i, x, y, got, expected)
					}
				}
			}
		}
	}
}
