package main

import (
	"bytes"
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
		command := exec.CommandContext(ctx, cmd, args...)
		var stdout, stderr bytes.Buffer
		command.Stdout, command.Stderr = &stdout, &stderr
		if err := command.Run(); err != nil {
			t.Fatalf("%s %v: %v\nstdout:\n%s\nstderr:\n%s", cmd, args, err, stdout.String(), stderr.String())
		}
		return stdout.String()
	}
	run(goTool, "build", "-o", cli, ".")
	entry := "test/animation.integration.oak"
	for _, mode := range []string{"-n", "-b"} {
		if got := strings.TrimSpace(run(cli, mode, entry)); got != "animation-ok" {
			t.Fatalf("%s: %s", mode, got)
		}
	}
	goBundle := filepath.Join(dir, "animation.go")
	run(cli, "build", "--entry", entry, "--output", goBundle, "--go")
	if got := strings.TrimSpace(run(goTool, "run", goBundle)); got != "animation-ok" {
		t.Fatalf("generated Go: %s", got)
	}
	if node, err := exec.LookPath("node"); err == nil {
		bundle := filepath.Join(dir, "animation.js")
		run(cli, "build", "--entry", entry, "--output", bundle, "--web")
		if got := strings.TrimSpace(run(node, bundle)); got != "animation-ok" {
			t.Fatalf("JavaScript: %s", got)
		}
	} else {
		t.Log("Node unavailable; skipped JavaScript execution")
	}
}
