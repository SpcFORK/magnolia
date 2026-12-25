package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestLibraryOptimizationsBackends(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs generated backends")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go unavailable")
	}
	dir := t.TempDir()
	run := func(name string, args ...string) []byte {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
		return out
	}
	cli := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		cli += ".exe"
	}
	run(goTool, "build", "-o", cli, ".")
	const expected = "[[[0, 0, 0], [1, 0, 0], [255, 0, 0], [0, 1, 0], [255, 255, 0], [86, 52, 18], [255, 255, 255], [255, 255, 255]], [2, 3], 4, ?, ?]"
	check := func(out []byte) {
		t.Helper()
		if string(out) != expected {
			t.Fatalf("unexpected output: %s", out)
		}
	}
	entry := "test/library-optimizations.integration.oak"
	check(run(cli, "--no-hints", entry))
	check(run(cli, "--no-hints", "-b", entry))
	goFile := filepath.Join(dir, "generated.go")
	run(cli, "--no-hints", "build", "--go", "--entry", entry, "--output", goFile)
	check(run(goTool, "run", goFile))
	if cc, err := exec.LookPath("gcc"); err == nil && runtime.GOOS != "windows" {
		cFile, exe := filepath.Join(dir, "generated.c"), filepath.Join(dir, "generated")
		run(cli, "--no-hints", "build", "--c", "--entry", entry, "--output", cFile)
		run(cc, "-O0", cFile, "-o", exe, "-lm", "-pthread")
		check(run(exe))
	} else {
		t.Log("C compiler unavailable; skipping C")
	}
	if node, err := exec.LookPath("node"); err == nil {
		js := filepath.Join(dir, "generated.js")
		run(cli, "--no-hints", "build", "--web", "--entry", entry, "--output", js)
		check(run(node, js))
	} else {
		t.Log("node unavailable; skipping JavaScript")
	}
}
