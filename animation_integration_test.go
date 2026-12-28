package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestAnimationIntegration(t *testing.T) {
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go unavailable")
	}
	dir := t.TempDir()
	cli := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		cli += ".exe"
	}
	run := func(cmd string, args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		out, err := exec.CommandContext(ctx, cmd, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", cmd, args, err, out)
		}
		return string(out)
	}
	run(goTool, "build", "-o", cli, ".")
	entry := "test/animation.integration.oak"
	for _, mode := range []string{"-n", "-b"} {
		if got := strings.TrimSpace(run(cli, "--no-hints", mode, entry)); got != "animation-ok" {
			t.Fatalf("%s: %s", mode, got)
		}
	}
	goBundle := filepath.Join(dir, "animation.go")
	run(cli, "--no-hints", "build", "--entry", entry, "--output", goBundle, "--go")
	if got := strings.TrimSpace(run(goTool, "run", goBundle)); got != "animation-ok" {
		t.Fatalf("generated Go: %s", got)
	}
	if node, err := exec.LookPath("node"); err == nil {
		bundle := filepath.Join(dir, "animation.js")
		run(cli, "--no-hints", "build", "--entry", entry, "--output", bundle, "--web")
		if got := strings.TrimSpace(run(node, bundle)); got != "animation-ok" {
			t.Fatalf("JavaScript: %s", got)
		}
	} else {
		t.Log("Node unavailable; skipped JavaScript execution")
	}
}
