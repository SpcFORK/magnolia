package main

import (
	"os"
	"testing"
	"time"
)

// The CLI fixture imports the embedded compute library from outside the repo.
func TestComputeReductionOrder(t *testing.T) {
	source, err := os.ReadFile("test/compute-reduction.integration.oak")
	if err != nil {
		t.Fatal(err)
	}
	cli := buildFixtureCLI(t)
	const row = "[true, true, true, true, true, true, true, true, true]"
	want := "[" + row + ", " + row + ", " + row + ", " + row + ", [:error, :error, :error, :error, :error, :string, :string, :string, :string]]\n"
	for _, bytecode := range []bool{false, true} {
		if got := runFixtureCLI(t, cli, string(source), bytecode, 90*time.Second); got != want {
			t.Fatalf("bytecode=%v: got %q, want %q", bytecode, got, want)
		}
	}
}
