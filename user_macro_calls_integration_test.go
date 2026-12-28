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

func TestUserMacroCallsIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the CLI and generated targets")
	}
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
		return strings.TrimSpace(string(out))
	}
	check := func(label, got string) {
		t.Helper()
		if got != "user-macro-calls-ok" {
			t.Fatalf("%s: %s", label, got)
		}
	}
	run(goTool, "build", "-o", cli, ".")
	entry := "test/user-macro-calls.integration.oak"
	for _, mode := range []string{"-n", "-b"} {
		check(mode, run(cli, "--no-hints", mode, entry))
	}
	bundle := filepath.Join(dir, "user-macro.go")
	run(cli, "--no-hints", "build", "--go", "--entry", entry, "--output", bundle)
	check("generated Go", run(goTool, "run", bundle))
	if node, err := exec.LookPath("node"); err == nil {
		bundle = filepath.Join(dir, "user-macro.js")
		run(cli, "--no-hints", "build", "--web", "--entry", entry, "--output", bundle)
		check("generated JavaScript", run(node, bundle))
	} else {
		t.Log("Node unavailable; skipped JavaScript execution")
	}
}
