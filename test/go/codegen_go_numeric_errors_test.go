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

// A generated program must not silently turn numeric errors into successful
// results. Test actual executable exit status and side-effect ordering as well
// as the nonzero float-remainder path in both native engines and generated Go.
func TestGoCodegenNumericErrors(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a CLI and generated Go executable")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go toolchain unavailable")
	}
	dir := t.TempDir()
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	cli, program := filepath.Join(dir, "magnolia"+ext), filepath.Join(dir, "program"+ext)
	entry, bundle := filepath.Join(dir, "numeric.oak"), filepath.Join(dir, "numeric.go")
	const source = `
fn left() { print('L'), 7 }
fn leftFloat() { print('L'), 7.5 }
fn zero() { print('R'), 0 }
fn zeroFloat() { print('R'), -0.0 }
fn div(a, b) a / b
fn rem(a, b) a % b
fn literalRem(a) a % 0
fn literalDiv(a) a / 0
which := args().(len(args()) - 1)
if which {
 'div-int' -> div(left(), zero())
 'div-float-int' -> div(leftFloat(), zero())
 'div-int-float' -> div(left(), zeroFloat())
 'div-float' -> div(leftFloat(), zeroFloat())
 'rem-int' -> rem(left(), zero())
 'rem-float-int' -> rem(leftFloat(), zero())
 'rem-int-float' -> rem(left(), zeroFloat())
 'rem-float' -> rem(leftFloat(), zeroFloat())
 'rem-literal' -> literalRem(left())
 'div-literal' -> literalDiv(left())
 'valid' -> print(string([rem(7.5, 2), rem(-7.5, 2), rem(1e20, 3.0), div(7, 2), div(8, 2)]))
}
print('AFTER')
`
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(name string, args ...string) (string, string, error) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, name, args...)
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		if ctx.Err() != nil {
			t.Fatalf("%s timed out: %v", name, ctx.Err())
		}
		return stdout.String(), stderr.String(), err
	}
	build := func(name string, args ...string) {
		t.Helper()
		out, stderr, err := run(name, args...)
		if err != nil {
			t.Fatalf("%s %v: %v\nstdout: %s\nstderr: %s", name, args, err, out, stderr)
		}
	}
	build(goTool, "build", "-o", cli, ".")
	build(cli, "--no-hints", "build", "--entry", entry, "--output", bundle, "--go")
	build(goTool, "build", "-o", program, bundle)
	for _, tc := range []struct {
		name, stdout string
	}{
		{"div-int", "LR"}, {"div-float-int", "LR"}, {"div-int-float", "LR"}, {"div-float", "LR"},
		{"rem-int", "LR"}, {"rem-float-int", "LR"}, {"rem-int-float", "LR"}, {"rem-float", "LR"},
		{"rem-literal", "L"}, {"div-literal", "L"},
	} {
		for _, engine := range []string{"-n", "-b", "go"} {
			t.Run(tc.name+"/"+engine, func(t *testing.T) {
				var out, stderr string
				var err error
				if engine == "go" {
					out, stderr, err = run(program, tc.name)
				} else {
					out, stderr, err = run(cli, "--no-hints", engine, entry, tc.name)
				}
				if err == nil || out != tc.stdout || !strings.Contains(strings.ToLower(stderr), "division by zero") {
					t.Fatalf("stdout=%q stderr=%q err=%v", out, stderr, err)
				}
			})
		}
	}
	for _, engine := range []string{"-n", "-b", "go"} {
		var out, stderr string
		var err error
		if engine == "go" {
			out, stderr, err = run(program, "valid")
		} else {
			out, stderr, err = run(cli, "--no-hints", engine, entry, "valid")
		}
		if err != nil || out != "[1.5, -1.5, 1, 3.5, 4]AFTER" {
			t.Errorf("%s valid stdout=%q stderr=%q err=%v", engine, out, stderr, err)
		}
	}
}
