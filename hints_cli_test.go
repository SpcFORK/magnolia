package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestHintsLedgerInBuildDirectory(t *testing.T) {
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go compiler not on PATH")
	}
	bin := filepath.Join(t.TempDir(), "magnolia")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.Command(goTool, "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	run := func(t *testing.T, dir string) string {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "sample.oak"), []byte("x := 1\n"), 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(bin, "--no-hints", "hints", "sample.oak")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("hints: %v\n%s", err, out)
		}
		return string(out)
	}
	t.Run("normal", func(t *testing.T) {
		dir := t.TempDir()
		out := run(t, dir)
		data, err := os.ReadFile(filepath.Join(dir, "build", "subropt-edits.md"))
		if err != nil || !strings.Contains(string(data), "SubrtOpt edit ledger") {
			t.Fatalf("missing ledger: %q %v; output %s", data, err, out)
		}
		if _, err := os.Stat(filepath.Join(dir, "subropt-edits.md")); !os.IsNotExist(err) {
			t.Fatalf("unexpected root ledger: %v", err)
		}
	})
	t.Run("symlinked-directory", func(t *testing.T) {
		dir, outside := t.TempDir(), t.TempDir()
		if err := os.Symlink(outside, filepath.Join(dir, "build")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		out := run(t, dir)
		if _, err := os.Stat(filepath.Join(outside, "subropt-edits.md")); !os.IsNotExist(err) {
			t.Fatalf("wrote outside working directory: %v", err)
		}
		if !strings.Contains(out, "could not create a safe build directory") {
			t.Fatalf("missing diagnostic: %s", out)
		}
	})
	t.Run("symlinked-file", func(t *testing.T) {
		dir, outside := t.TempDir(), t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "build"), 0700); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(outside, "ledger")
		if err := os.WriteFile(target, []byte("unchanged"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, filepath.Join(dir, "build", "subropt-edits.md")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		run(t, dir)
		data, err := os.ReadFile(target)
		if err != nil || string(data) != "unchanged" {
			t.Fatalf("modified external ledger: %q %v", data, err)
		}
	})
}
