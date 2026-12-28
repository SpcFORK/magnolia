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

// Run the same pixel, shader and web GUI assertions through both Oak engines.
func TestProjectedImageIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the Magnolia CLI")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go toolchain unavailable")
	}
	cli := filepath.Join(t.TempDir(), "magnolia")
	if runtime.GOOS == "windows" {
		cli += ".exe"
	}
	run := func(name string, args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
		return string(out)
	}
	run(goTool, "build", "-o", cli, ".")
	for _, mode := range []struct {
		name string
		args []string
	}{
		{"interpreter", []string{"--no-hints", "test/projected-image.integration.oak"}},
		{"bytecode", []string{"--no-hints", "--bytecode", "test/projected-image.integration.oak"}},
	} {
		t.Run(mode.name, func(t *testing.T) {
			out := run(cli, mode.args...)
			const n = 49 // 31 main checks, plus 18 validation checks.
			if strings.Count(out, "true") != n || strings.Contains(out, "false") || strings.Contains(out, "?") {
				t.Fatalf("unexpected assertion output: %s", out)
			}
		})
	}
}
