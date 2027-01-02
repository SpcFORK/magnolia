package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestConformanceCorpus checks the recorded output on the tree and bytecode
// engines through the built CLI. TestEmbeddingPrintHook separately covers the
// in-process print hook used by embedders. The wider backend runner is
// test/conformance/run.sh.
func TestConformanceCorpus(t *testing.T) {
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("Go toolchain is required to build the test CLI: %v", err)
	}
	cli := filepath.Join(t.TempDir(), "magnolia")
	if runtime.GOOS == "windows" {
		cli += ".exe"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	build := exec.CommandContext(ctx, goTool, "build", "-o", cli, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build test CLI: %v\n%s", err, out)
	}
	files, err := filepath.Glob(filepath.Join("test", "conformance", "*.oak"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no conformance programs found: %v", err)
	}
	for _, file := range files {
		want, err := os.ReadFile(strings.TrimSuffix(file, ".oak") + ".expected")
		if err != nil {
			t.Fatalf("%s: missing expectation: %v", file, err)
		}
		for _, vm := range []bool{false, true} {
			name := filepath.Base(file)
			if vm {
				name += "/bytecode"
			}
			t.Run(name, func(t *testing.T) {
				args := []string{"--no-hints"}
				if vm {
					args = append(args, "-b")
				}
				args = append(args, file)
				ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
				defer cancel()
				cmd := exec.CommandContext(ctx, cli, args...)
				var out, stderr bytes.Buffer
				cmd.Stdout, cmd.Stderr = &out, &stderr
				if err := cmd.Run(); err != nil {
					t.Fatalf("CLI: %v\nstderr:\n%s", err, stderr.String())
				}
				if got := out.Bytes(); !bytes.Equal(got, want) {
					t.Fatalf("output mismatch\n--- want\n%s--- got\n%s", want, got)
				}
			})
		}
	}
}
