package runtime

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

// Small interop graphs must not allocate just to box identity-set keys. Input
// construction and closure preparation are deliberately outside this budget.
func TestVMInteropIdentitySetAllocations(t *testing.T) {
	ctx := NewContext(t.TempDir())
	vm := newVM(&bytecodeChunk{}, &ctx)
	object := ObjectValue{"a": IntValue(7)}
	list := ListValue{object}
	object["list"] = &list
	for name, value := range map[string]Value{"object": object, "list": &list} {
		t.Run(name, func(t *testing.T) {
			allocs := testing.AllocsPerRun(100, func() { entityCostSink = vm.interopValue(value) })
			if allocs != 0 {
				t.Fatalf("identity traversal allocates %v times, want zero", allocs)
			}
		})
	}
}

func TestVMInteropLargeSharedGraph(t *testing.T) {
	ctx := NewContext(t.TempDir())
	ctx.LoadBuiltins()
	ctx.LoadFunc("inspectGraph", func(args []Value) (Value, *runtimeError) {
		o := args[0].(ObjectValue)
		return ctx.evalFnCall(o["callback"], false, nil)
	})
	got, err := ctx.EvalBytecode(strings.NewReader(`root := {}
 xs := []
 root.xs <- xs
 fn build(i) if i < 32 {
  true -> {
   xs << { parent: root, shared: xs }
   build(i + 1)
  }
  _ -> ?
 }
 build(0)
 root.callback <- fn() 19
 inspectGraph(root)`))
	if err != nil {
		t.Fatal(err)
	}
	if !got.Eq(IntValue(19)) {
		t.Fatalf("got %v, want 19", got)
	}
}

// Callee lookup must precede effectful arguments and recursive names must
// observe rebinding rather than assuming the current closure is immutable.
func TestBytecodeNamedCallsUseLiveBindings(t *testing.T) {
	cases := []struct {
		src  string
		want Value
	}{
		{`fn run() {
  fn f(n) if n < 1 {true -> 0, _ -> n + f(n-1)}
  old := f
  f <- fn(n) 100
  old(2)
}
run()`, IntValue(102)},
		{`fn run() {
  fn f(n) n
  fn change() { f <- fn(n) 99; 7 }
  f(change())
}
run()`, IntValue(7)},
		{`fn run() {
  fn f(n) if n < 1 {true -> 0, _ -> f(n-1)}
  old := f
  f <- fn(n) 81
  old(2)
}
run()`, IntValue(81)},
	}
	for _, tc := range cases {
		src := strings.ReplaceAll(tc.src, ";", "\n")
		expectProgramToReturn(t, src, tc.want)
		expectProgramToReturnBytecode(t, src, tc.want)
	}
}
