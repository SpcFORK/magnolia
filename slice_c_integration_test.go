package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestGeneratedCSlice(t *testing.T) {
	if testing.Short() {
		t.Skip("builds generated C")
	}
	if runtime.GOOS == "windows" {
		t.Skip("C integration flags require Unix")
	}
	cc, err := exec.LookPath("gcc")
	if err != nil {
		t.Skip("gcc unavailable")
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
	cli, cFile, exe := filepath.Join(dir, "magnolia"), filepath.Join(dir, "slice.c"), filepath.Join(dir, "slice")
	run(goTool, "build", "-o", cli, ".")
	entry := "test/slice-c.integration.oak"
	want := run(cli, "--no-hints", entry)
	if got := run(cli, "--no-hints", "-b", entry); string(got) != string(want) {
		t.Fatalf("bytecode: %s; want %s", got, want)
	}
	run(cli, "--no-hints", "build", "--c", "--entry", entry, "--output", cFile)
	run(cc, "-O0", cFile, "-o", exe, "-lm", "-pthread")
	if got := run(exe); string(got) != string(want) {
		t.Fatalf("generated C: %s; want %s", got, want)
	}
}
