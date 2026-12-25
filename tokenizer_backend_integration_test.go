package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestTokenizerDelimiterBackends(t *testing.T) {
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
	check := func(out []byte) {
		t.Helper()
		if string(out) != "OK" {
			t.Fatalf("unexpected result: %s", out)
		}
	}
	cli := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		cli += ".exe"
	}
	run(goTool, "build", "-o", cli, ".")
	entry := "test/tokenizer-delimiters.integration.oak"
	check(run(cli, "--no-hints", entry))
	check(run(cli, "--no-hints", "-b", entry))
	goFile := filepath.Join(dir, "generated.go")
	run(cli, "--no-hints", "build", "--go", "--entry", entry, "--output", goFile)
	check(run(goTool, "run", goFile))
	if cc, err := exec.LookPath("gcc"); err == nil && runtime.GOOS != "windows" {
		cFile, exe := filepath.Join(dir, "generated.c"), filepath.Join(dir, "generated")
		// The broader tokenizer fixture crashes generated C on the baseline.
		// Exercise the optimized comma path in isolation on this backend.
		run(cli, "--no-hints", "build", "--c", "--entry", "test/tokenizer-delimiters-c.integration.oak", "--output", cFile)
		run(cc, "-O0", cFile, "-o", exe, "-lm", "-pthread")
		if out := run(exe); string(out) != "[5, :comma, [2, 1, 3]]" {
			t.Fatalf("unexpected generated C result: %s", out)
		}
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
