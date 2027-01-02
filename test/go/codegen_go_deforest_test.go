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

func TestGoCodegenDeforestation(t *testing.T) {
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go compiler not on PATH")
	}
	dir := t.TempDir()
	// per-invocation deadline, not one shared context: the suite spawns ~45
	// build subprocesses serially; a shared 5-minute budget makes one slow
	// build burn the budget for every later subtest (all "deadline exceeded").
	run := func(t *testing.T, env []string, cmd string, args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		c := exec.CommandContext(ctx, cmd, args...)
		c.Env = append(os.Environ(), env...)
		var stdout, stderr bytes.Buffer
		c.Stdout = &stdout
		c.Stderr = &stderr
		err := c.Run()
		if err != nil {
			t.Fatalf("%s %v: %v\nstdout:\n%s\nstderr:\n%s", cmd, args, err, stdout.String(), stderr.String())
		}
		// Diagnostics (the pre-run hints pass) go to stderr; assertions
		// compare program stdout only.
		return stdout.String()
	}
	bin := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	run(t, nil, goCmd, "build", "-o", bin, ".")
	const pair = `
fn grow(depth) if depth = 0 {
  true -> ?
  _ -> { a: grow(depth - 1), b: grow(depth - 1) }
}
fn sumTree(tree) if tree {
  ? -> 2
  _ -> 3 + sumTree(tree.a) + sumTree(tree.b)
}
`
	tests := []struct {
		name, source string
		fuses        bool
	}{
		{"renamed-pair", pair + `print(string(sumTree(grow(5))))`, true},
		{"parentheses", pair + `d := 4; print(string(sumTree((grow((d + 1))))))`, true},
		{"boxed-escape", pair + `saved := grow(3); saved.a <- ?; print(string(sumTree(saved)) + ':' + string(sumTree(grow(3))))`, true},
		{"weighted-fold", strings.Replace(pair, "3 + sumTree(tree.a) + sumTree(tree.b)", "(7 * sumTree(tree.b)) - sumTree(tree.a)", 1) + `print(string(sumTree(grow(3))))`, true},
		{"three-fields", strings.Replace(strings.Replace(pair, "b: grow(depth - 1)", "b: grow(depth - 1), c: grow(depth - 1)", 1), "sumTree(tree.b)", "sumTree(tree.b) + sumTree(tree.c)", 1) + `print(string(sumTree(grow(3))))`, true},
		{"guard-fallback", `
fn chain(d) if d = 0 { true -> ?, _ -> { child: chain(d - 1) } }
fn count(t) if t { ? -> 2, _ -> 1 + count(t.child) }
print(string(count(chain(21))))
`, true},
		{"generated-name-collision", strings.ReplaceAll(strings.ReplaceAll(pair, "sumTree", "g18v"), "grow", "g18f") + `print(string(g18v(g18f(3))))`, true},
		{"zero-depth", pair + `print(string(sumTree(grow(0))))`, true},
		{"zero-base", strings.Replace(pair, "? -> 2", "? -> 0", 1) + `print(string(sumTree(grow(4))))`, true},
		{"duplicate-keys", strings.Replace(pair, "b: grow(depth - 1)", "a: grow(depth - 1)", 1) + `print(string(type(grow(3).a)))`, false},
		{"different-step", strings.Replace(pair, "b: grow(depth - 1)", "b: grow(0)", 1) + `print(string(sumTree(grow(3))))`, false},
		{"helper-shadow", pair + `__mg_deforest_0_1 := 100; print(string(sumTree(grow(3))))`, false},
		{"rebound-builder", pair + `grow <- fn(d) ?; print(string(sumTree(grow(3))))`, false},
		{"rebound-fold", pair + `sumTree <- fn(t) 99; print(string(sumTree(grow(3))))`, false},
		{"closure-rebind", pair + `fn change() grow <- fn(d) ?; change(); print(string(sumTree(grow(3))))`, false},
		{"computed-key-rebind", pair + `o := { ({ grow <- fn(d) ?, 'key' }): 1 }; print(string(sumTree(grow(3))))`, false},
		{"computed-key-fold", pair + `o := { (sumTree(grow(3))): 1 }; print(string(o.('37')))`, true},
		{"literal-key-not-binding", pair + `o := { grow: 1 }; print(string(sumTree(grow(3))))`, true},
		{"parameter-shadow", pair + `fn use(grow) sumTree(grow(3)); print(string(use(fn(d) ?)))`, false},
		{"destructure-shadow", pair + `fn use() { { x: grow } := { x: fn(d) ? }; sumTree(grow(3)) }; print(string(use()))`, false},
		{"nested-definition", pair + `fn use() { fn grow(d) ?; sumTree(grow(3)) }; print(string(use()))`, false},
		{"effectful-builder", strings.Replace(pair, "{ a: grow(depth - 1), b: grow(depth - 1) }", "{ print('built'); { a: grow(depth - 1), b: grow(depth - 1) } }", 1) + `print(string(sumTree(grow(2))))`, false},
		{"effectful-fold", strings.Replace(pair, "3 + sumTree(tree.a) + sumTree(tree.b)", "{ print('fold'); 3 + sumTree(tree.a) + sumTree(tree.b) }", 1) + `print(string(sumTree(grow(2))))`, false},
		{"different-child", strings.Replace(pair, "b: grow(depth - 1)", "b: ?", 1) + `print(string(sumTree(grow(3))))`, false},
		{"unknown-field", strings.Replace(pair, "sumTree(tree.b)", "sumTree(tree.missing)", 1) + `print(string(sumTree(grow(3))))`, false},
		{"captured-fold", "bias := 4\n" + strings.Replace(pair, "3 + sumTree", "bias + sumTree", 1) + `print(string(sumTree(grow(3))))`, false},
		{"extra-call-arg", pair + `print(string(sumTree(grow(3), 0)))`, false},
		{"effectful-argument", pair + `fn depth() { print('depth'); 3 }; print(string(sumTree(grow(depth()))))`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry := filepath.Join(dir, tt.name+".oak")
			bundle := filepath.Join(dir, tt.name+".go")
			// Semicolons keep multi-statement fixture definitions compact here;
			// the actual Oak input uses newline separators.
			if err := os.WriteFile(entry, []byte(strings.ReplaceAll(tt.source, ";", "\n")), 0600); err != nil {
				t.Fatal(err)
			}
			want := run(t, nil, bin, "-b", entry)
			if tree := run(t, nil, bin, "-n", entry); tree != want {
				t.Fatalf("tree-walker output %q, bytecode output %q", tree, want)
			}
			run(t, nil, bin, "build", "--entry", entry, "--output", bundle, "--go")
			src, err := os.ReadFile(bundle)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(string(src), "func __mg_deforest_"); got != tt.fuses {
				t.Fatalf("fusion = %v, want %v", got, tt.fuses)
			}
			if got := run(t, nil, goCmd, "run", bundle); got != want {
				t.Fatalf("fused output %q, bytecode output %q", got, want)
			}
			if tt.name == "renamed-pair" {
				allocTest := filepath.Join(dir, "deforest_alloc_test.go")
				const allocSource = `package main
import "testing"
func TestDeforestedFoldAllocations(t *testing.T) {
    var result int
    allocs := testing.AllocsPerRun(100, func() { result = __mg_deforest_0_1(8) })
    if result != 1277 { t.Fatalf("fold result %d, want 1277", result) }
    if allocs != 0 { t.Fatalf("deforested helper allocates: %v", allocs) }
}
`
				if err := os.WriteFile(allocTest, []byte(allocSource), 0600); err != nil {
					t.Fatal(err)
				}
				run(t, nil, goCmd, "test", bundle, allocTest)
			}
			if tt.fuses {
				run(t, []string{"MGO_NO_DEFOREST=1"}, bin, "build", "--entry", entry, "--output", bundle, "--go")
				fallback, err := os.ReadFile(bundle)
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(fallback), "func __mg_deforest_") {
					t.Fatal("MGO_NO_DEFOREST did not disable the pass")
				}
				if got := run(t, nil, goCmd, "run", bundle); got != want {
					t.Fatalf("fallback output %q, bytecode output %q", got, want)
				}
			}
		})
	}
}
