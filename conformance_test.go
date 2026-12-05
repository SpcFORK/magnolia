package main

import (
	"strings"
	"testing"
)

func TestBuiltinShadowAcrossEvaluations(t *testing.T) {
	for _, vm := range []bool{false, true} {
		ctx := NewContext(t.TempDir())
		ctx.LoadBuiltins()
		eval := ctx.Eval
		if vm {
			eval = ctx.EvalBytecode
		}
		if _, err := ctx.Eval(strings.NewReader("len := fn(xs) 19")); err != nil {
			t.Fatal(err)
		}
		got, err := eval(strings.NewReader("len([1, 2])"))
		if err != nil {
			t.Fatal(err)
		}
		if !got.Eq(IntValue(19)) {
			t.Fatalf("bytecode=%v: got %v, want 19", vm, got)
		}
	}
}

func TestContainerFoldPreservesEffects(t *testing.T) {
	cases := []struct {
		src  string
		want Value
	}{
		{"n := 0\nx := [1, { n <- 8; 2 }].0\nn", IntValue(8)},
		{"n := 0\nx := {a: 1, b: { n <- 8; 2 }}.a\nn", IntValue(8)},
		{"{a: 1, a: 2}.a", IntValue(2)},
	}
	for _, tc := range cases {
		source := strings.ReplaceAll(tc.src, ";", "\n")
		expectProgramToReturn(t, source, tc.want)
		expectProgramToReturnBytecode(t, source, tc.want)
	}
}

func TestVMInteropCycles(t *testing.T) {
	expectProgramToReturnBytecode(t, `o := {}
 o.self <- o
 len(o)`, IntValue(1))
	expectProgramToReturnBytecode(t, `xs := []
 xs << xs
 len(xs)`, IntValue(1))
	expectProgramToReturnBytecode(t, `o := {}
 xs := [o]
 o.xs <- xs
 len(xs)`, IntValue(1))
}

func TestVMInteropCyclicCallback(t *testing.T) {
	ctx := NewContext(t.TempDir())
	ctx.LoadBuiltins()
	ctx.LoadFunc("inspect", func(args []Value) (Value, *runtimeError) {
		o := args[0].(ObjectValue)
		cb := o["callback"].(*closureVal)
		if cb.call == nil {
			t.Error("nested cyclic-container callback was not prepared")
		}
		return IntValue(7), nil
	})
	got, err := ctx.EvalBytecode(strings.NewReader(`o := {}
 o.self <- o
 o.callback <- fn() 7
 inspect(o)`))
	if err != nil {
		t.Fatal(err)
	}
	if !got.Eq(IntValue(7)) {
		t.Fatalf("got %v", got)
	}
}
