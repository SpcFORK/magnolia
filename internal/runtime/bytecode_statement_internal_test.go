package runtime

import (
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

func TestBytecodeShakesOnlyDiscardedLiterals(t *testing.T) {
	source := `'unused-top'
x := 0
fn f() { 'unused-inner', x <- x + 1, 'result' }
r := f()
[x, r]`
	ctx := NewContext(t.TempDir())
	ctx.LoadBuiltins()
	tok := newTokenizer(source, "test")
	p := newParser(tok.tokenize())
	nodes, err := p.parse()
	if err != nil {
		t.Fatal(err)
	}
	chunk := compileToByteCode(nodes)
	for _, c := range chunk.constants {
		if c.kind == constString && (c.str == "unused-top" || c.str == "unused-inner") {
			t.Fatalf("discarded literal still in constant pool: %q", c.str)
		}
	}
	vm := newVM(chunk, &ctx)
	v, runErr := vm.run()
	if runErr != nil || v.String() != "[1, 'result']" {
		t.Fatalf("bytecode side effects and final result: %v, %v", v, runErr)
	}
	if vm.sp != 0 {
		t.Fatalf("unbalanced stack: %d", vm.sp)
	}
	expectProgramToReturnBytecode(t, "'discarded'\n42", IntValue(42))
}
