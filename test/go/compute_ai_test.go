package main

import (
	"os"
	"testing"
	"time"
)

// Exercise the embedded libraries and worker configurations outside the repo.
func TestComputeAISoftmaxAndTopP(t *testing.T) {
	source, err := os.ReadFile("test/conformance/compute_ai_workers.oak")
	if err != nil {
		t.Fatal(err)
	}
	cli := buildFixtureCLI(t)
	for _, bytecode := range []bool{false, true} {
		if got := runFixtureCLI(t, cli, string(source), bytecode, 90*time.Second); got != "[524, 0]\n" {
			t.Fatalf("bytecode=%v: got %q, want [524, 0]", bytecode, got)
		}
	}
}
