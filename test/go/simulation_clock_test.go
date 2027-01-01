package main

import (
	"os"
	"testing"
	"time"
)

func TestSimulationClockInvariants(t *testing.T) {
	source, err := os.ReadFile("test/simulation-clock.integration.oak")
	if err != nil {
		t.Fatal(err)
	}
	cli := buildFixtureCLI(t)
	const want = "[5580, 0, 0, [:error, :error, :error, :error, :error, :error]]\n"
	for _, bytecode := range []bool{false, true} {
		if got := runFixtureCLI(t, cli, string(source), bytecode, 90*time.Second); got != want {
			t.Fatalf("bytecode=%v: got %q, want %q", bytecode, got, want)
		}
	}
}
