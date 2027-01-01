package main

import (
	"os"
	"strings"
	"testing"
)

func TestBytecodeAmbientReproducer(t *testing.T) {
	source, err := os.ReadFile("tools/installer/bytecode-regression.oak")
	if err != nil {
		t.Fatal(err)
	}
	// Use the same program but compare the actual value instead of printing it.
	program := strings.Replace(string(source), "print(string([ok, a.pixels.0.r = 0.0]))", "[ok, a.pixels.0.r = 0.0]", 1)
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, program, bc).String(); got != "[true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}
