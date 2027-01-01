package main

import (
	"os"
	"testing"
	"time"
)

// Compares the optimized compositor against the original pixel formula.
func TestCompositeDifferential(t *testing.T) {
	source, err := os.ReadFile("test/composite-differential.integration.oak")
	if err != nil {
		t.Fatal(err)
	}
	cli := buildFixtureCLI(t)
	const want = "[336, 0, 4278190080, -1, :error]\n"
	for _, bytecode := range []bool{false, true} {
		if got := runFixtureCLI(t, cli, string(source), bytecode, 90*time.Second); got != want {
			t.Fatalf("bytecode=%v: got %q, want %q", bytecode, got, want)
		}
	}
}
