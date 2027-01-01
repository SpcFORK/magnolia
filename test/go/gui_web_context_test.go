package main

import (
	"os"
	"testing"
	"time"
)

func TestGUIWebGLContextInvalidation(t *testing.T) {
	source, err := os.ReadFile("test/conformance/webgl_context_invalidation.oak")
	if err != nil {
		t.Fatal(err)
	}
	cli := buildFixtureCLI(t)
	const want = "[:ok, true, true, true, true, true, true, :error, :error, :error]\n"
	for _, bytecode := range []bool{false, true} {
		if got := runFixtureCLI(t, cli, string(source), bytecode, 90*time.Second); got != want {
			t.Fatalf("bytecode=%v: got %q, want %q", bytecode, got, want)
		}
	}
}
