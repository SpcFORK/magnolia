package main

import (
	"bytes"
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Each fixture has an explicit oracle: agreement alone can hide shared bugs.
func TestGoCodegenConformance(t *testing.T) {
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go compiler not on PATH")
	}
	dir := t.TempDir()
	run := func(t *testing.T, cmd string, args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
		defer cancel()
		c := exec.CommandContext(ctx, cmd, args...)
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
	run(t, goCmd, "build", "-o", bin, ".")
	tests := []struct{ name, source, want string }{
		{"local-shadow", `x := 1; fn f() { x := 8; x }; print(string(f()) + ':' + string(x))`, "8:1"},
		{"captured-shadow", `x := 1; fn f() { x := 8; fn g() x; g() }; print(string(f()) + ':' + string(x))`, "8:1"},
		{"builtin-function", `fn len(xs) 10; print(string(len([])))`, "10"},
		{"builtin-param", `fn f(len) len([]); print(string(f(fn(xs) 7)))`, "7"},
		{"builtin-captured", `fn outer() { len := fn(xs) 9; fn f() len([]); f() }; print(string(outer()))`, "9"},
		{"builtin-forward", `fn f() len([]); fn len(xs) 11; print(string(f()))`, "11"},
		{"builtin-spread", `print(string(len([ [1, 2, 3] ]...)))`, "3"},
		{"predeclared-types", `int8 := 1; int16 := 2; int32 := 3; int64 := 4; uint := 5; uint8 := 6; uint16 := 7; uint32 := 8; uint64 := 9; uintptr := 10; float32 := 11; complex64 := 12; complex128 := 13; fn f(int64) int64 + 1; print(string([int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, uintptr, float32, complex64, complex128, f(4)]))`, "[1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 5]"},
		{"rhs-before-target", `xs := [{a: 1}]; fn rhs() { xs <- [{a: 8}]; 10 }; xs.(0).a <- rhs(); print(string(xs.(0).a))`, "10"},
		{"pure-rhs-before-key", `o := {a: 1}; x := 7; fn key() { x <- 9; 'a' }; o.(key()) <- x; print(string(o.a))`, "7"},
		{"write-base-before-key", `o := {a: 1}; old := o; fn key() { o <- {a: 9}; 'a' }; o.(key()) <- 7; print(string(old.a) + ':' + string(o.a))`, "7:9"},
		{"placeholder-param", `fn f(_, x) x; print(string(f(1, 7)))`, "7"},
		{"computed-destructure", `key := 'a'; { (key): x } := { a: 7 }; print(string(x))`, "7"},
		{"rhs-before-key", `o := {a: 1}; n := 0; fn rhs() { n <- 1; 7 }; fn key() { n <- n * 10 + 2; 'a' }; o.(key()) <- rhs(); print(string(n) + ':' + string(o.a))`, "12:7"},
		{"read-before-key", `xs := [{a: 1}]; fn key() { xs <- [{a: 8}]; 0 }; print(string(xs.(key()).a) + ':' + string(xs.(0).a))`, "1:8"},
		{"local-before-call", `fn f() { x := 1; fn g() { x <- 8; 2 }; x + g() }; print(string(f()))`, "3"},
		{"duplicate-keys", `o := {a: 1, a: 2}; print(string(o.a))`, "2"},
		{"duplicate-effects", `n := 0; fn v() { n <- n + 1; n }; o := {a: v(), a: v()}; print(string(n) + ':' + string(o.a))`, "2:2"},
		{"duplicate-key-types", `o := {1: 2, '1': 3}; print(string(o.('1')))`, "3"},
		{"duplicate-inline-access", `print(string({a: 1, a: 2}.a))`, "2"},
		{"list-sibling-effects", `n := 0; x := [1, { n <- 8; 2 }].0; print(string(x) + ':' + string(n))`, "1:8"},
		{"object-sibling-effects", `n := 0; x := {a: 1, b: { n <- 8; 2 }}.a; print(string(x) + ':' + string(n))`, "1:8"},
		{"float-exponent", `x := 1e-9; print(string(x > 0.0))`, "true"},
		{"float-exponent-format", `print(string(1e-9) + ':' + string([1e-9, 1.0, 1e20]))`, "1e-09:[1e-09, 1, 1e+20]"},
		{"float-negative-zero-folds", `print(string([-0.0, -0e0, -1.0 * 0.0, 0.0 * -1.0, (-0.0) * 2.0, -0.0 + 0.0, -(-0.0)]))`, "[-0, -0, -0, -0, -0, 0, 0]"},
		{"float-negative-zero-dynamic", `fn neg(x) -x; print(string([neg(0.0), neg(-0.0), neg(1.5)]))`, "[-0, 0, -1.5]"},
		{"numeric-division", `fn half(x) x / 2; print(string([half(1), half(4), half(-1), type(half(1)), type(half(4)), 1.0 / 2]))`, "[0.5, 2, -0.5, :float, :int, 0.5]"},
		{"numeric-remainder-sign", `fn rem(x, y) x % y; print(string([rem(7, 3), rem(-7, 3), rem(7, -3), rem(-7, -3)]))`, "[1, -1, 1, -1]"},
		{"numeric-argument-effects", `n := 0; fn v(x) { n <- n * 10 + x; x }; fn rem(x, y) x % y; r := rem(v(7), v(3)); print(string(n) + ':' + string(r))`, "73:1"},
		{"bitwise-not", `fn f(x) ~x; print(string(f(5)))`, "-6"},
		{"deep-equality", `xs := [1, 2]; print(string(xs == [1, 2]))`, "true"},
		{"numeric-member-chain", `o := [{a: 7}]; print(string(o.0.a))`, "7"},
		// atoms, runtime builtins and libs, classes, expression-position
		// binding, and container-valued property assignment
		{"atom-repr", `print(string([1, 'a', {k: :v}, 2.5, ?, true]))`, "[1, 'a', {k: :v}, 2.5, ?, true]"},
		{"type-atoms", `print(string([type(:a), type(1), type(?)]))`, "[:atom, :int, :null]"},
		{"class-inherit", `cs P(x) { {x: x, get: fn() x} }; cs Q(x) { (P) -> {y: 2} }; q := Q(5); print(string(q.get() + q.y))`, "7"},
		{"class-static", `cs C(n) { zero := 10; fn make() C(zero); () -> {n: n} }; print(string(C.zero) + ':' + string(C.make().n))`, "10:10"},
		{"nested-assign", `fn f(x) if ? != y := x + 1 { true -> y }; a := b := 3; print(string(f(1)) + ':' + string(a + b))`, "2:6"},
		{"branch-local", `fn f() { if true { true -> z := 5 }; z }; print(string(f()))`, "5"},
		{"runtime-lib", `s := import('str'); print(s.upper('ab'))`, "AB"},
		{"prop-assign-value", `o := {}; print(string(o.a := 5))`, "{a: 5}"},
		{"list-grow", `l := [1]; l.(1) := 2; print(string(l))`, "[1, 2]"},
		{"reentrant-list-push-statement", `xs := [1]; alias := xs; fn value() { xs <- 8; 4 }; xs << value(); print(string(xs) + ':' + string(alias))`, "8:[1, 4]"},
		{"reentrant-list-push-tail", `xs := [1]; alias := xs; fn value() { xs <- [8]; 4 }; fn appendOld() xs << value(); result := appendOld(); print(string(xs) + ':' + string(alias) + ':' + string(result))`, "[8]:[1, 4]:[1, 4]"},
		{"list-push-alias", `xs := [1]; alias := xs; xs << 2; print(string(xs) + ':' + string(alias))`, "[1, 2]:[1, 2]"},
		{"reentrant-list-push-expression", `xs := [1]; alias := xs; fn value() { xs <- [8]; 4 }; result := xs << value(); print(string(xs) + ':' + string(alias) + ':' + string(result))`, "[8]:[1, 4]:[1, 4]"},
		{"reentrant-list-push-chain", `xs := [1]; alias := xs; fn value() { xs <- [9]; 2 }; xs << value() << 3; print(string(xs) + ':' + string(alias))`, "[9]:[1, 2, 3]"},
		{"reentrant-list-push-field", `o := {items: [1]}; alias := o.items; fn value() { o.items <- [9]; 2 }; o.items << value(); print(string(o.items) + ':' + string(alias))`, "[9]:[1, 2]"},
		{"push-internal-names", `__oak_old := 3; __oak_push_new := [1]; __oak_push_new << __oak_old; print(string(__oak_push_new))`, "[1, 3]"},
		{"push-string-internal-name", `__oak_push_new := 'a'; __oak_push_new << 'b'; print(__oak_push_new)`, "ab"},
		{"push-rhs-mutates-same-list", `xs := []; fn value() { xs << 1; 2 }; xs << value(); print(string(xs))`, "[1, 2]"},
		{"push-shift-order", `x := 2; fn value() { x <- 9; 1 }; result := x << value(); print(string(x) + ':' + string(result))`, "9:4"},
		{"push-string-normal", `x := 'a'; x << 'b'; print(x)`, "ab"},
		{"int-floor", `print(string([int(-0.5), int('7'), int('x')]))`, "[-1, 7, ?]"},
	}
	// One generated bundle exercises 32 reproducible reentrant-write cases,
	// with explicit expected results rather than engine agreement alone.
	rng := rand.New(rand.NewSource(20))
	var program, expected, observations []string
	for i := 0; i < 32; i++ {
		initial, replacement, result := rng.Intn(1000), rng.Intn(1000), rng.Intn(1000)
		name := fmt.Sprintf("sample%d", i)
		program = append(program, fmt.Sprintf("fn %s() { xs := [{a: %d}]; fn rhs() { xs <- [{a: %d}]; %d }; xs.(0).a <- rhs(); xs.(0).a }", name, initial, replacement, result))
		observations = append(observations, "string("+name+"())")
		expected = append(expected, fmt.Sprint(result))
	}
	program = append(program, "print("+strings.Join(observations, " + ':' + ")+")")
	tests = append(tests, struct{ name, source, want string }{"seeded-reentrant-writes", strings.Join(program, ";"), strings.Join(expected, ":")})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry := filepath.Join(dir, tt.name+".oak")
			bundle := filepath.Join(dir, tt.name+".go")
			if err := os.WriteFile(entry, []byte(strings.ReplaceAll(tt.source, ";", "\n")), 0600); err != nil {
				t.Fatal(err)
			}
			for _, engine := range []string{"-n", "-b"} {
				if got := run(t, bin, engine, entry); got != tt.want {
					t.Fatalf("%s got %q, want %q", engine, got, tt.want)
				}
			}
			modes := [][]string{nil}
			if strings.HasPrefix(tt.name, "float-negative-zero") || tt.name == "float-exponent-format" {
				modes = append(modes, []string{"--no-optimize"})
			}
			for _, mode := range modes {
				args := append([]string{"build", "--entry", entry, "--output", bundle, "--go"}, mode...)
				run(t, bin, args...)
				if got := run(t, goCmd, "run", bundle); got != tt.want {
					t.Fatalf("Go mode %v got %q, want %q", mode, got, tt.want)
				}
			}
		})
	}
}
