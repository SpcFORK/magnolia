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

// Explicit output oracles catch defects that agreement between backends could hide.
func TestCodegenModuleSemantics(t *testing.T) {
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go compiler not available")
	}
	dir := t.TempDir()
	run := func(t *testing.T, cmd string, args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		c := exec.CommandContext(ctx, cmd, args...)
		var stdout, stderr bytes.Buffer
		c.Stdout, c.Stderr = &stdout, &stderr
		if err := c.Run(); err != nil {
			t.Fatalf("%s %v: %v\nstdout: %s\nstderr: %s", cmd, args, err, &stdout, &stderr)
		}
		return stdout.String()
	}
	bin := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	run(t, goCmd, "build", "-o", bin, ".")
	cc, ccErr := exec.LookPath("gcc")
	tests := []struct {
		name, entry, want string
		files             map[string]string
	}{
		{"entry-after-dependency", "z/main.oak", "7", map[string]string{
			"z/main.oak":  "other := import('../a/other.oak')\nprint(string(other.value))\n",
			"a/other.oak": "value := 7\n",
		}},
		{"unused-import-effects", "a/main.oak", "SM", map[string]string{
			"a/main.oak":  "other := import('../z/other.oak')\nprint('M')\n",
			"z/other.oak": "print('S')\nvalue := 7\n",
		}},
		{"transitive-import-effects", "a/main.oak", "SM", map[string]string{
			"a/main.oak":  "other := import('../z/other.oak')\nprint('M')\n",
			"z/other.oak": "child := import('./leaf.oak')\n",
			"z/leaf.oak":  "print('S')\n",
		}},
		{"same-function-name", "a/main.oak", "2:101", map[string]string{
			"a/main.oak":  "other := import('../z/other.oak')\nfn f(x) x + 1\nprint(string(f(1)) + ':' + string(other.f(1)))\n",
			"z/other.oak": "fn f(x) x + 100\n",
		}},
		{"unrelated-specialize", "main.oak", "correct", map[string]string{
			"main.oak": "fake := {specialize: fn(a, b) 'correct'}\nresult := fake.specialize('fn kernel(x) x + 1', {})\nprint(string(result))\n",
		}},
		{"specialize-receiver-and-arguments", "main.oak", "A:B:12", map[string]string{
			"main.oak": "fake := {specialize: fn(a, b) a + ':' + b}\nn := 0\nfn make() { n <- n + 1\n fake }\nfn arg() { n <- n * 10 + 2\n 'A' }\nprint(make().specialize(arg(), 'B') + ':' + string(n))\n",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := filepath.Join(dir, tt.name)
			for name, source := range tt.files {
				path := filepath.Join(root, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
			}
			entry := filepath.Join(root, filepath.FromSlash(tt.entry))
			for _, engine := range []string{"-n", "-b"} {
				if got := run(t, bin, "--no-hints", engine, entry); got != tt.want {
					t.Fatalf("%s got %q, want %q", engine, got, tt.want)
				}
			}
			bundle := filepath.Join(root, "bundle.go")
			run(t, bin, "--no-hints", "build", "--entry", entry, "--output", bundle, "--go")
			if got := run(t, goCmd, "run", bundle); got != tt.want {
				t.Fatalf("Go got %q, want %q", got, tt.want)
			}
			if ccErr == nil && runtime.GOOS != "windows" {
				cfile := filepath.Join(root, "bundle.c")
				executable := filepath.Join(root, "bundle-c")
				run(t, bin, "--no-hints", "build", "--entry", entry, "--output", cfile, "--c")
				run(t, cc, "-O0", cfile, "-o", executable, "-lm", "-pthread")
				if got := run(t, executable); got != tt.want {
					t.Fatalf("C got %q, want %q", got, tt.want)
				}
			} else {
				t.Log("C compiler unavailable or unsupported platform; skipped C")
			}
		})
	}
}
