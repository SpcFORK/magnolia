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

// A failed dependency read must not quietly create a successful empty bundle.
func TestBuildMissingImportFails(t *testing.T) {
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go compiler unavailable")
	}
	dir := t.TempDir()
	cli := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		cli += ".exe"
	}
	run := func(args ...string) ([]byte, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		return exec.CommandContext(ctx, args[0], args[1:]...).CombinedOutput()
	}
	if out, err := run(goTool, "build", "-o", cli, "."); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	entry := filepath.Join(dir, "entry.oak")
	if err := os.WriteFile(entry, []byte("missing := import('./no-such-module')\nprint('entry ran')\n"), 0600); err != nil {
		t.Fatal(err)
	}
	bundle := filepath.Join(dir, "bundle.go")
	out, err := run(cli, "--no-hints", "build", "--entry", entry, "--output", bundle, "--go")
	if err == nil {
		t.Fatalf("missing import unexpectedly succeeded: %s", out)
	}
	if !bytes.Contains(out, []byte("no-such-module")) || !strings.Contains(string(out), "does not exist") {
		t.Fatalf("missing useful diagnostic: %s", out)
	}
	if _, err := os.Stat(bundle); !os.IsNotExist(err) {
		t.Fatalf("failed build created bundle or stat failed: %v", err)
	}

	// Library callers may supply an abort callback that returns. The builder
	// must still report an error and avoid emitting a partial bundle.
	script := filepath.Join(dir, "callback.oak")
	source := `build := import('build')
std := import('std')
state := { called: false }
r := build.run({ entry: 'virtual.oak', source: 'missing := import(\'./no-such-module\')', output: 'unused.go', inMemory?: true, go?: true, log: fn(_) ?, abort: fn(_) state.called <- true })
std.println(string([r.type, state.called]))
`
	if err := os.WriteFile(script, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	for _, engine := range []string{"-n", "-b"} {
		out, err := run(cli, "--no-hints", engine, script)
		if err != nil || strings.TrimSpace(string(out)) != "[:error, true]" {
			t.Fatalf("returning abort callback (%s): %v: %s", engine, err, out)
		}
	}
}
