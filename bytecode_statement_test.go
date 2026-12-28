package main

import (
	"os"
	"strings"
	"testing"
)

func TestBytecodeNestedStatementStackParity(t *testing.T) {
	cases := []struct {
		name, source string
		want         Value
	}{
		{"closure-rhs", `f := fn() { 1, 2 }
f()`, IntValue(2)},
		{"call-closure-rhs", `fn invoke(f) f()
x := invoke(fn() { 5, 7 })
x + 1`, IntValue(8)},
		{"property-rhs", `o := {x: 0}
o.x <- (fn() { 1, 4 })()
o.x`, IntValue(4)},
		{"nested-block-rhs", `x := { a := 2, a + 3 }
x * 2`, IntValue(10)},
		{"assignment-expression", `x := 0
v := [x <- (fn() { 1, 6 })()]
x + v.0`, IntValue(12)},
		{"list-destructuring", `[a, b] := [3, 4]
a + b`, IntValue(7)},
		{"object-destructuring", `{a: a, b: b} := {a: 3, b: 4}
a + b`, IntValue(7)},
		{"standalone-index-read", `o := [7, 8]
o.(0)
o.(1)`, IntValue(8)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expectProgramToReturn(t, tc.source, tc.want)
			expectProgramToReturnBytecode(t, tc.source, tc.want)
		})
	}
}

func TestBytecodeStatementStackBalance(t *testing.T) {
	for _, source := range []string{
		`[a, b] := [3, 4]
a + b`,
		`{a: a} := {a: 3}
a`,
		`x := [1, 2]
x.(0)
x.(1)`,
		`fn() { a := 1, a }
42`,
	} {
		ctx := NewContext(t.TempDir())
		ctx.LoadBuiltins()
		tokenizer := newTokenizer(source, "test")
		parser := newParser(tokenizer.tokenize())
		nodes, err := parser.parse()
		if err != nil {
			t.Fatal(err)
		}
		vm := newVM(compileToByteCode(optimizeAST(nodes)), &ctx)
		if _, err := vm.run(); err != nil {
			t.Fatalf("%s: %v", source, err)
		}
		if vm.sp != 0 {
			t.Errorf("%s: %d values left on stack", source, vm.sp)
		}
	}
}

func TestBytecodeAmbientReproducer(t *testing.T) {
	source, err := os.ReadFile("tools/installer/bytecode-regression.oak")
	if err != nil {
		t.Fatal(err)
	}
	// Use the same program but compare the actual value instead of printing it.
	program := strings.Replace(string(source), "print(string([ok, a.pixels.0.r = 0.0]))", "[ok, a.pixels.0.r = 0.0]", 1)
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, program, bc).String(); got != "[true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}
