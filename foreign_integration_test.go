package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Tests the actual preprocessing, bundling and generated runtime boundaries.
func TestForeignImportIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("builds several foreign-import targets")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go toolchain unavailable")
	}
	dir := t.TempDir()
	run := func(name string, args ...string) (string, error) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
		if ctx.Err() != nil {
			return string(out), ctx.Err()
		}
		return string(out), err
	}
	cli := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		cli += ".exe"
	}
	if out, err := run(goTool, "build", "-o", cli, "."); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	want := "[120, 30720, 'ab', 'ab', 255, 17, 17, 17, 'app', 9, 7, 'y', [0, 255], :error]"
	check := func(label, out string, err error, expected string) {
		t.Helper()
		if err != nil || out != expected {
			t.Fatalf("%s: %v\n%s", label, err, out)
		}
	}
	for _, flags := range [][]string{{"--no-hints"}, {"--no-hints", "--bytecode"}} {
		args := append(append([]string{}, flags...), "test/foreign-formats.integration.oak")
		out, err := run(cli, args...)
		check(fmt.Sprint(flags), out, err, want)
	}
	build := func(entry, output string, flags ...string) {
		t.Helper()
		args := []string{"--no-hints", "build", "--entry", entry, "--output", output}
		args = append(args, flags...)
		if out, err := run(cli, args...); err != nil {
			t.Fatalf("build %s %v: %v\n%s", entry, flags, err, out)
		}
	}
	bundle := filepath.Join(dir, "bundle.oak")
	build("samples/foreign-imports.oak", bundle)
	out, err := run(cli, "--no-hints", bundle)
	const sample = "[:ok, 'Magnolia', 7, 'alpha', :error]"
	check("Oak bundle", out, err, sample)
	binary := filepath.Join(dir, "bundle.mgb")
	build("samples/foreign-imports.oak", binary, "--bin")
	out, err = run(cli, "--no-hints", binary)
	check("bytecode bundle", out, err, sample)
	if node, err := exec.LookPath("node"); err == nil {
		js := filepath.Join(dir, "formats.js")
		build("test/foreign-formats.integration.oak", js, "--web")
		out, err := run(node, js)
		check("Node formats", out, err, want)
	}
	// Generated Go checks both binary byte preservation and format parser
	// parity. Its FFI remains intentionally stubbed.
	goFile := filepath.Join(dir, "formats.go")
	build("test/foreign-formats.integration.oak", goFile, "--go")
	out, err = run(goTool, "run", goFile)
	check("generated Go formats", out, err, want)
	if cc, err := exec.LookPath("cc"); err == nil && runtime.GOOS == "linux" {
		cFile, exe := filepath.Join(dir, "foreign.c"), filepath.Join(dir, "foreign-c")
		build("samples/foreign-imports.oak", cFile, "--c")
		if out, err := run(cc, cFile, "-lm", "-ldl", "-o", exe); err != nil {
			t.Fatalf("C compilation: %v\n%s", err, out)
		}
		out, err := run(exe)
		check("generated C", out, err, sample)
		// Cover integer shift non-mutation alongside string/list push writeback.
		build("test/c-push.integration.oak", cFile, "--c")
		if out, err := run(cc, cFile, "-lm", "-ldl", "-o", exe); err != nil {
			t.Fatalf("C push compilation: %v\n%s", err, out)
		}
		out, err = run(exe)
		check("generated C push and shift", out, err, "[3, 24, 'abc', 'abc', [1, 2, 3], [1, 2, 3], [5, 20]]")
	}
	// Boundary is based on the bytes actually read, not just the initial stat.
	exact, over := filepath.Join(dir, "exact.bin"), filepath.Join(dir, "over.bin")
	if err := os.WriteFile(exact, make([]byte, 1048576), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(over, make([]byte, 1048577), 0600); err != nil {
		t.Fatal(err)
	}
	quote := func(s string) string { return "'" + strings.ReplaceAll(filepath.ToSlash(s), "'", "\\'") + "'" }
	boundary := filepath.Join(dir, "boundary.oak")
	src := "a := foreign(:bytes, " + quote(exact) + ")\nb := foreign(:bytes, " + quote(over) + ")\nprint(string([a.type, len(a.value), b.type]))\n"
	if err := os.WriteFile(boundary, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	out, err = run(cli, "--no-hints", boundary)
	check("size boundary", out, err, "[:ok, 1048576, :error]")
}
