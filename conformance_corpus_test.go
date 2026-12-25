package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestConformanceCorpus runs every test/conformance/*.oak program on the
// tree-walking interpreter and the bytecode VM and requires byte-identical
// output to the recorded .expected file. tools/conformance.sh runs the same
// corpus through the JS, Go and C backends.
func TestConformanceCorpus(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("test", "conformance", "*.oak"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no conformance programs found: %v", err)
	}
	for _, file := range files {
		want, err := os.ReadFile(strings.TrimSuffix(file, ".oak") + ".expected")
		if err != nil {
			t.Fatalf("%s: missing expectation: %v", file, err)
		}
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, vm := range []bool{false, true} {
			name := filepath.Base(file)
			if vm {
				name += "/bytecode"
			}
			t.Run(name, func(t *testing.T) {
				ctx := NewContext(filepath.Dir(file))
				ctx.LoadBuiltins()
				var out strings.Builder
				ctx.eng.printHook = func(s []byte) int {
					out.Write(s)
					return len(s)
				}
				eval := ctx.Eval
				if vm {
					eval = ctx.EvalBytecode
				}
				if _, err := eval(strings.NewReader(string(src))); err != nil {
					t.Fatalf("eval: %v", err)
				}
				if got := out.String(); got != string(want) {
					t.Fatalf("output mismatch\n--- want\n%s--- got\n%s", want, got)
				}
			})
		}
	}
}
