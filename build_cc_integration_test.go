package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestBuildCCReportsCompilerFailure(t *testing.T) {
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go unavailable")
	}
	dir := t.TempDir()
	cli := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		cli += ".exe"
	}
	build := exec.Command(goTool, "build", "-o", cli, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v: %s", err, out)
	}
	entry := filepath.Join(dir, "main.oak")
	if err := os.WriteFile(entry, []byte("print('hello')\n"), 0600); err != nil {
		t.Fatal(err)
	}
	compilerDir := filepath.Join(dir, "compiler")
	if err := os.Mkdir(compilerDir, 0700); err != nil {
		t.Fatal(err)
	}
	run := func(label string) {
		t.Helper()
		cfile := filepath.Join(dir, label+".c")
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, cli, "--no-hints", "build", "--entry", entry, "--output", cfile, "--cc")
		cmd.Env = append(os.Environ(), "PATH="+compilerDir)
		out, err := cmd.CombinedOutput()
		if ctx.Err() != nil {
			t.Fatalf("compiler test timed out: %s", out)
		}
		if err == nil || !strings.Contains(string(out), "gcc failed:") {
			t.Fatalf("%s: expected compiler error, got %v: %s", label, err, out)
		}
		if _, err := os.Stat(cfile); err != nil {
			t.Fatalf("emitted C unavailable for diagnostics: %v", err)
		}
	}
	run("missing")
	if runtime.GOOS != "windows" {
		fake := filepath.Join(compilerDir, "gcc")
		if err := os.WriteFile(fake, []byte("#!/bin/sh\necho intentional-compiler-error >&2\nexit 42\n"), 0700); err != nil {
			t.Fatal(err)
		}
		run("nonzero")
	}
}
