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

func TestGoCodegenListMirrorSafety(t *testing.T) {
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go compiler not on PATH")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	run := func(t *testing.T, cmd string, args ...string) string {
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
	run(t, goCmd, "build", "-o", bin, ".")
	cases := []struct {
		name, want, positive string
		unmirrored           []string
	}{
		{"escape", "[9, 7, 8, :string, true, 6, :string, true, 5, 4]\n", "stable", []string{"a", "b", "c", "d", "e", "f", "h"}},
		{"builder", "[9, 9, 8, 8, 7, 7]\n", "", []string{"boxed", "captured", "spreadList"}},
		{"fake-std", "[:string, true, :string, true]\n", "", []string{"xs", "ys"}},
		{"rebound-builder", "[:string, true]\n", "", []string{"xs"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := filepath.Abs("test/go-list-mirror-" + tc.name + ".integration.oak")
			if err != nil {
				t.Fatal(err)
			}
			for _, mode := range []string{"-n", "-b"} {
				if got := run(t, bin, "--no-hints", mode, entry); got != tc.want {
					t.Fatalf("%s: got %q, want %q", mode, got, tc.want)
				}
			}
			generated := filepath.Join(dir, tc.name+".go")
			run(t, bin, "--no-hints", "build", "--entry", entry, "--output", generated, "--go")
			src, err := os.ReadFile(generated)
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range tc.unmirrored {
				if strings.Contains(string(src), "var __mg_gm_"+name+" []") {
					t.Errorf("unsafe list %q retained its integer mirror", name)
				}
			}
			if tc.positive != "" && !strings.Contains(string(src), "var __mg_gm_"+tc.positive+" []int64") {
				t.Error("safe list lost its integer mirror")
			}
			if got := run(t, goCmd, "run", generated); got != tc.want {
				t.Fatalf("generated Go: got %q, want %q", got, tc.want)
			}
		})
	}
}
