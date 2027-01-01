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

// The normal conformance runner covers optimized output. These fixtures also
// exercise the unfused builder path with explicit byte-exact expectations.
func TestAppCoreUnoptimizedBackends(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs multiple generated backends")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go compiler unavailable")
	}
	run := func(t *testing.T, command string, args ...string) []byte {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, command, args...)
		var out, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("%s %v: %v\nstdout:\n%s\nstderr:\n%s", command, args, err, out.String(), stderr.String())
		}
		return out.Bytes()
	}
	dir := t.TempDir()
	cli := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		cli += ".exe"
	}
	run(t, goTool, "build", "-o", cli, ".")
	for _, backend := range []string{"js", "go", "c"} {
		t.Run(backend, func(t *testing.T) {
			tool := goTool
			var err error
			switch backend {
			case "js":
				tool, err = exec.LookPath("node")
			case "c":
				if runtime.GOOS == "windows" {
					t.Skip("generated C execution is not qualified on Windows")
				}
				tool, err = exec.LookPath("gcc")
			}
			if err != nil {
				t.Skipf("%s toolchain unavailable: %v", backend, err)
			}
			for _, fixture := range []string{"app_core", "app_core_events", "static_property_global", "class_value_semantics"} {
				t.Run(fixture, func(t *testing.T) {
					entry := filepath.Join("test", "conformance", fixture+".oak")
					want, err := os.ReadFile(filepath.Join("test", "conformance", fixture+".expected"))
					if err != nil {
						t.Fatal(err)
					}
					bundle := filepath.Join(dir, fixture+"."+backend)
					flag := map[string]string{"js": "--web", "go": "--go", "c": "--c"}[backend]
					run(t, cli, "--no-hints", "build", "--entry", entry, "--output", bundle, flag, "--no-optimize")
					var got []byte
					switch backend {
					case "js":
						got = run(t, tool, bundle)
					case "go":
						got = run(t, tool, "run", bundle)
					case "c":
						executable := filepath.Join(dir, fixture+"-c")
						run(t, tool, "-w", "-O1", bundle, "-lm", "-o", executable)
						got = run(t, executable)
					}
					if !bytes.Equal(got, want) {
						t.Fatalf("output mismatch\ngot %q\nwant %q", got, want)
					}
				})
			}
		})
	}
}
