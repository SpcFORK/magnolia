package main

import (
	"os"
	"testing"
	"time"
)

// Exercises the documented upper pixel bound and output ownership without a
// native window or GPU. Both engines use the real embedded Magnolia modules.
func TestShaderCompositePixelBound(t *testing.T) {
	source, err := os.ReadFile("test/shader-composite-bounds.integration.oak")
	if err != nil {
		t.Fatal(err)
	}
	cli := buildFixtureCLI(t)
	const want = "[:ok, 81920, 4278190080, 4278190080, :error]\n"
	for _, bytecode := range []bool{false, true} {
		if got := runFixtureCLI(t, cli, string(source), bytecode, 90*time.Second); got != want {
			t.Fatalf("bytecode=%v: got %q, want %q", bytecode, got, want)
		}
	}
}
