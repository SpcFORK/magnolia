package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestHintsReportsSharedFindingOnce(t *testing.T) {
	cli := buildFixtureCLI(t)
	dir := t.TempDir()
	entry := filepath.Join(dir, "sample.oak")
	if err := os.WriteFile(entry, []byte("fn add(x) { x + 1 }\nfn mult(x) { x * 2 }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(cli, "hints", entry)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("hints: %v\n%s", err, out)
	}
	if count := strings.Count(string(out), "[fn-brace]"); count != 2 {
		t.Fatalf("expected one finding for each function, got %d:\n%s", count, out)
	}
	filtered := exec.Command(cli, "hints", entry, "--only", "fn-brace")
	filtered.Dir = dir
	out, err = filtered.CombinedOutput()
	if err != nil || strings.Count(string(out), "[fn-brace]") != 2 {
		t.Fatalf("filtered hints: %v\n%s", err, out)
	}
}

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
	t.Run("symlinked-working-directory-parent", func(t *testing.T) {
		parent := t.TempDir()
		real := filepath.Join(parent, "real")
		if err := os.Mkdir(real, 0700); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(parent, "link")
		if err := os.Symlink(real, link); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		cmd := exec.Command(bin, "--no-hints", "hints", "sample.oak")
		if err := os.WriteFile(filepath.Join(real, "sample.oak"), []byte("x := 1\n"), 0600); err != nil {
			t.Fatal(err)
		}
		cmd.Dir = link
		cmd.Env = append(os.Environ(), "PWD="+link)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("hints: %v\n%s", err, out)
		}
		if data, err := os.ReadFile(filepath.Join(real, "build", "subropt-edits.md")); err != nil || !strings.Contains(string(data), "SubrtOpt edit ledger") {
			t.Fatalf("missing ledger: %q %v; output %s", data, err, out)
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
	t.Run("unix-backslash-is-not-a-separator", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("backslash is a Windows separator")
		}
		parent := t.TempDir()
		dir := filepath.Join(parent, "project")
		outside := filepath.Join(parent, `project\outside`)
		for _, p := range []string{dir, outside} {
			if err := os.Mkdir(p, 0700); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Symlink(outside, filepath.Join(dir, "build")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		out := run(t, dir)
		if _, err := os.Lstat(filepath.Join(outside, "subropt-edits.md")); !os.IsNotExist(err) {
			t.Fatalf("created external file: %v", err)
		}
		if !strings.Contains(out, "could not create a safe build directory") {
			t.Fatalf("missing diagnostic: %s", out)
		}
	})
	t.Run("dangling-symlinked-file", func(t *testing.T) {
		dir, outside := t.TempDir(), t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "build"), 0700); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(outside, "not-yet-created")
		if err := os.Symlink(target, filepath.Join(dir, "build", "subropt-edits.md")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		out := run(t, dir)
		if _, err := os.Lstat(target); !os.IsNotExist(err) {
			t.Fatalf("created external file: %v", err)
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
