package main

import (
	"os"
	"testing"
	"time"
)

// Exercise the embedded modules from an isolated CLI fixture in both modes.
func TestSimulationWorldFixtures(t *testing.T) {
	cli := buildFixtureCLI(t)
	for _, name := range []string{"simulation_world", "simulation_world_loop", "simulation_world_draw"} {
		source, err := os.ReadFile("test/conformance/" + name + ".oak")
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile("test/conformance/" + name + ".expected")
		if err != nil {
			t.Fatal(err)
		}
		for _, bytecode := range []bool{false, true} {
			got := runFixtureCLI(t, cli, string(source), bytecode, 90*time.Second)
			if got != string(want) {
				t.Fatalf("%s bytecode=%v: got %q, want %q", name, bytecode, got, string(want))
			}
		}
	}
}
