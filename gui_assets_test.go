package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGUIAssetsPNGComposition(t *testing.T) {
	png, err := os.ReadFile("test/fixtures/foreign-indexed.png")
	if err != nil {
		t.Fatal(err)
	}
	var bytes strings.Builder
	for i, b := range png {
		if i > 0 {
			bytes.WriteByte(',')
		}
		fmt.Fprint(&bytes, b)
	}
	src := `
a := import('gui-assets')
reads := { count: 0 }
files := { red: bits([` + bytes.String() + `]), bad: 'bad' }
vfs := { readFile: fn(path) { reads.count <- reads.count + 1, files.(path) } }
image := a.loadIndexedPNG('red', vfs)
missing := a.loadIndexedPNG('missing', vfs)
bad := a.loadIndexedPNG('bad', vfs)
invalidVFS := a.loadIndexedPNG('red', {})
call := { count: 0 }
presenter := { drawPackedImageData: fn(w, x, y, width, height, pixels) {
 call.count <- call.count + 1
 { type: :ok, window: w, x: x, y: y, width: width, height: height, pixels: pixels }
} }
drawn := a.drawIndexedPNG(presenter, 'window', 2, 3, image)
notDrawn := a.drawIndexedPNG(presenter, 'window', 0, 0, missing)
invalid := a.drawIndexedPNG(presenter, 'window', 0, 0, {})
[image.type = :ok, image.value.width = 1, image.value.height = 1,
 drawn.type = :ok, drawn.window = 'window', drawn.x = 2, drawn.y = 3,
 drawn.width = 1, drawn.height = 1, drawn.pixels.0 = 4294901760,
 missing.type = :error, notDrawn = missing, bad.type = :error,
 invalidVFS.type = :error, invalid.type = :error, invalid.kind = :validation,
 call.count = 1, reads.count = 3]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}
