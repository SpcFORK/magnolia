package main

import (
	"os"
	"testing"
	"time"
)

// Exercises mesh transformation, projection, culling and emitted scanlines
// using the real embedded raster modules, without a native window or GPU.
func TestGUIMesh3DHeadless(t *testing.T) {
	source, err := os.ReadFile("test/conformance/gui_mesh_3d.oak")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("test/conformance/gui_mesh_3d.expected")
	if err != nil {
		t.Fatal(err)
	}
	cli := buildFixtureCLI(t)
	for _, bytecode := range []bool{false, true} {
		if got := runFixtureCLI(t, cli, string(source), bytecode, 90*time.Second); got != string(want) {
			t.Fatalf("bytecode=%v: got %q, want %q", bytecode, got, want)
		}
	}
}
