package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Check actual compiled binaries, not merely the planner's parse gate.
func TestBuildSubroutineOptimizationMGB(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and executes binary bundles")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go compiler unavailable")
	}
	dir := t.TempDir()
	run := func(name string, args ...string) []byte {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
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
	entry := "test/conformance/subrt_build.oak"
	expected, err := os.ReadFile("test/conformance/subrt_build.expected")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, flag, mode string
		optimized        bool
	}{
		{"oak", "", "", true}, {"mgb", "--bin", "", true},
		{"oak-unoptimized", "", "--no-transpile", false},
		{"mgb-unoptimized", "--bin", "--no-transpile", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ext := ".oak"
			if tc.flag == "--bin" {
				ext = ".mgb"
			}
			dest := filepath.Join(dir, tc.name+ext)
			args := []string{"--no-hints", "build", "--entry", entry, "--output", dest}
			if tc.flag != "" {
				args = append(args, tc.flag)
			}
			if tc.mode != "" {
				args = append(args, tc.mode)
			}
			run(cli, args...)
			output, err := os.ReadFile(dest)
			if err != nil {
				t.Fatal(err)
			}
			if got := bytes.Contains(output, []byte("reportPiece1")); got != tc.optimized {
				t.Fatalf("generated subroutine present=%v, want %v", got, tc.optimized)
			}
			actual := run(cli, "--no-hints", dest)
			if !bytes.Equal(actual, expected) {
				t.Fatalf("unexpected output:\n%s\nwant:\n%s", actual, expected)
			}
		})
	}
}
