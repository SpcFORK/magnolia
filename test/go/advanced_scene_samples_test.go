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

// These samples exercise deterministic simulation, a mock web bridge, and
// macro composition; they do not create a real window, browser or GPU context.
func TestAdvancedSceneSamples(t *testing.T) {
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go compiler not on PATH")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	run := func(t *testing.T, command string, args ...string) []byte {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, command, args...)
		var out, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("%s %v: %v\nstdout:\n%s\nstderr:\n%s", command, args, err, out.String(), stderr.String())
		}
		return out.Bytes()
	}
	run(t, goCmd, "build", "-o", bin, ".")
	for _, name := range []string{"advanced-scene-headless", "advanced-scene-web-bridge", "advanced-macro-timeline", "macro-bindings"} {
		t.Run(name, func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join("test", "fixtures", name+".expected"))
			if err != nil {
				t.Fatal(err)
			}
			for _, mode := range []string{"-n", "-b"} {
				got := run(t, bin, "--no-hints", mode, filepath.Join("samples", name+".oak"))
				if !bytes.Equal(got, want) {
					t.Errorf("%s output mismatch\ngot: %s\nwant: %s", mode, got, want)
				}
			}
		})
	}
}
