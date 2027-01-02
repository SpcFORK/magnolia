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

// This exercises the generated Go backend, not just the proof walker. The C
// backend currently has independent, build-varying global-proof divergences.
func TestGoCodegenGlobalWriteScan(t *testing.T) {
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go compiler not on PATH")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	run := func(cmd string, args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		c := exec.CommandContext(ctx, cmd, args...)
		var out, stderr bytes.Buffer
		c.Stdout, c.Stderr = &out, &stderr
		if err := c.Run(); err != nil {
			t.Fatalf("%s %v: %v\nstdout:\n%s\nstderr:\n%s", cmd, args, err, out.String(), stderr.String())
		}
		return out.String()
	}
	run(goCmd, "build", "-o", bin, ".")
	entry, err := filepath.Abs("test/go-global-write-scan.integration.oak")
	if err != nil {
		t.Fatal(err)
	}
	const want = "[:string, true, :string, true, :string, true, :string, true, :string, true, :string, true, 19]\n"
	for _, mode := range []string{"-n", "-b"} {
		if got := run(bin, "--no-hints", mode, entry); got != want {
			t.Fatalf("%s: got %q, want %q", mode, got, want)
		}
	}
	generated := filepath.Join(dir, "generated.go")
	run(bin, "--no-hints", "build", "--entry", entry, "--output", generated, "--go")
	src, err := os.ReadFile(generated)
	if err != nil {
		t.Fatal(err)
	}
	// Unmodified integer globals still retain their specialized fast path.
	if !strings.Contains(string(src), "func __mg_fast_readStable()") {
		t.Fatal("unmodified global lost its typed fast path")
	}
	if got := run(goCmd, "run", generated); got != want {
		t.Fatalf("generated Go: got %q, want %q", got, want)
	}
}
