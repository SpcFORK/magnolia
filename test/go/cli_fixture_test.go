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

// buildFixtureCLI builds from the repository root set by TestMain. The
// executable and each program live outside the checkout to exercise embedded
// imports rather than accidentally resolving files from lib/ on disk.
func buildFixtureCLI(t *testing.T) string {
	t.Helper()
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("Go toolchain is required to build the fixture CLI: %v", err)
	}
	cli := filepath.Join(t.TempDir(), "magnolia")
	if runtime.GOOS == "windows" {
		cli += ".exe"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, goTool, "build", "-o", cli, ".").CombinedOutput()
	if err != nil {
		t.Fatalf("build fixture CLI: %v\n%s", err, out)
	}
	return cli
}

func runFixtureCLI(t *testing.T, cli, source string, bytecode bool, limit time.Duration) string {
	t.Helper()
	dir := t.TempDir()
	entry := filepath.Join(dir, "fixture.oak")
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{}
	if bytecode {
		args = append(args, "-b")
	}
	args = append(args, entry)
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, cli, args...)
	cmd.Dir = dir
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("CLI bytecode=%v: %v\nstderr:\n%s", bytecode, err, stderr.String())
	}
	return out.String()
}
