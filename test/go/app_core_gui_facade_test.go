package main

import (
	"os"
	"testing"
	"time"
)

// This validates registry interoperability through the public GUI facade with
// a headless test window, not native window creation or OS-thread behavior.
func TestAppCoreGUIFacadeHeadless(t *testing.T) {
	source, err := os.ReadFile("test/app-core-gui-facade.integration.oak")
	if err != nil {
		t.Fatal(err)
	}
	cli := buildFixtureCLI(t)
	const want = "[:ok, 2, :ok, 1, [11, 1, 12], 1, 0]\n"
	for _, bytecode := range []bool{false, true} {
		if got := runFixtureCLI(t, cli, string(source), bytecode, 45*time.Second); got != want {
			t.Fatalf("bytecode=%v: got %q, want %q", bytecode, got, want)
		}
	}
}
