//go:build windows

package runtime

import (
	"fmt"
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

// This exercises the actual GDI readback needed by GPU presentation without
// requiring a GPU driver or asserting that GPU presentation succeeded.
func TestGUIWin32BackbufferReadback(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	gdi := syscall.NewLazyDLL("gdi32.dll")
	frame, _, _ := gdi.NewProc("CreateCompatibleDC").Call(0)
	target, _, _ := gdi.NewProc("CreateCompatibleDC").Call(0)
	if frame == 0 || target == 0 {
		t.Fatal("CreateCompatibleDC failed")
	}
	defer gdi.NewProc("DeleteDC").Call(frame)
	defer gdi.NewProc("DeleteDC").Call(target)
	info := struct {
		size                        uint32
		width, height               int32
		planes, bitCount            uint16
		compression, sizeImage      uint32
		xPels, yPels                int32
		colorsUsed, colorsImportant uint32
	}{size: 40, width: 3, height: -2, planes: 1, bitCount: 32}
	var pixels uintptr
	bitmap, _, _ := gdi.NewProc("CreateDIBSection").Call(target, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&pixels)), 0, 0)
	if bitmap == 0 || pixels == 0 {
		t.Fatal("CreateDIBSection failed")
	}
	defer gdi.NewProc("DeleteObject").Call(bitmap)
	old, _, _ := gdi.NewProc("SelectObject").Call(frame, bitmap)
	if old == 0 || old == ^uintptr(0) {
		t.Fatal("SelectObject failed")
	}
	defer gdi.NewProc("SelectObject").Call(frame, old)
	color := [2][3]uintptr{{0x0000ff, 0x00ff00, 0xff0000}, {0xffffff, 0, 0x332211}}
	for y := range color {
		for x, c := range color[y] {
			got, _, _ := gdi.NewProc("SetPixel").Call(frame, uintptr(x), uintptr(y), c)
			if got == 0xffffffff {
				t.Fatal("SetPixel failed")
			}
		}
	}
	for _, bc := range []bool{false, true} {
		source := fmt.Sprintf(`
f := import('gui-native-win-frame')
w := import('writes')
bmi := bits([0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0])
w.writeU32(addr(bmi), 40)
w.writeU32(addr(bmi) + 4, 3)
w.writeU32(addr(bmi) + 8, 4294967294)
w.writeU32(addr(bmi) + 12, 2097153)
out := bits([0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0])
window := { frameHdc: %d, frameTargetHdc: %d, frameBitmap: %d, framePrevBitmap: %d, frameWidth: 3, frameHeight: 2 }
result := f.readBackbuffer(window, 3, 2, addr(out), addr(bmi))
b := bits(out)
[result.type = :ok, b.0 = 0, b.1 = 0, b.2 = 255,
 b.4 = 0, b.5 = 255, b.6 = 0, b.8 = 255, b.9 = 0, b.10 = 0,
 b.12 = 255, b.13 = 255, b.14 = 255, b.16 = 0, b.17 = 0, b.18 = 0,
 b.20 = 51, b.21 = 34, b.22 = 17,
 f.readBackbuffer(window, 4, 2, addr(out), addr(bmi)).type = :error]`, frame, target, bitmap, old)
		want := "[true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true]"
		if got := evalInstaller(t, source, bc).String(); got != want {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
		current, _, _ := gdi.NewProc("GetCurrentObject").Call(frame, 7) // OBJ_BITMAP
		if current != bitmap {
			t.Fatalf("bytecode=%v: backbuffer was not restored", bc)
		}
	}
}

// Real calls can legitimately fall back on a CI machine without a usable GPU.
// This checks that two native frames report the actual selected presenter and
// that failed GPU attempts are not silently reported as successful.
func TestGUIWin32PresenterFrames(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	for _, backend := range []string{"gdi", "opengl", "d3d11", "ddraw", "vulkan"} {
		t.Run(backend, func(t *testing.T) {
			src := fmt.Sprintf(`
g := import('GUI')
w := g.createWindow('Renderer frame test', 100, 70, { layer2D: '%s', layer3D: 'none' })
if w.type != :ok { true -> [false, 'window', w], _ -> {
 g.show(w)
 f1 := g.beginFrame(w)
 if f1.type = :ok -> { g.fillRect(w, 0, 0, 100, 70, g.rgb(57, 96, 140), ?, true), g.endFrame(w) }
 first := g.rendererInfo(w)
 f2 := g.beginFrame(w)
 if f2.type = :ok -> { g.fillRect(w, 0, 0, 100, 70, g.rgb(140, 96, 57), ?, true), g.endFrame(w) }
 second := g.rendererInfo(w)
 valid := f1.type = :ok & f2.type = :ok & first.status = :presented & second.status = :presented & second.selected = second.lastPresented &
  (second.lastPresented = :%s | type(second.fallback) = :object)
 g.close(w)
 [valid, first, second]
} }
`, backend, backend)
			got := evalInstaller(t, src, false).String()
			t.Logf("%s", got)
			if len(got) < 5 || got[:5] != "[true" {
				t.Fatalf("renderer did not present or accurately report fallback: %s", got)
			}
		})
	}
}
