package runtime

import (
	"strings"
	"testing"
)

func TestBytecodeBridgedCallbackReentrantAndRetained(t *testing.T) {
	const src = `std := import('std')
fn nested(n) if n = 0 { true -> 10, _ -> std.map([n - 1], nested).0 + 1 }
fn makeCounter(start) {
 state := { n: start }
 fn cb(x) { state.n <- state.n + x, state.n }
 cb
}
cb := makeCounter(10)
[nested(4), std.map([1, 2], cb), std.map([3], cb), nested(2)]`
	for _, bytecode := range []bool{false, true} {
		ctx := NewContext(t.TempDir())
		ctx.LoadBuiltins()
		var result Value
		var err error
		if bytecode {
			result, err = ctx.EvalBytecode(strings.NewReader(src))
		} else {
			result, err = ctx.Eval(strings.NewReader(src))
		}
		if err != nil {
			t.Fatalf("bytecode=%v: %v", bytecode, err)
		}
		if got := result.String(); got != "[14, [11, 13], [16], 12]" {
			t.Fatalf("bytecode=%v: got %s", bytecode, got)
		}
	}
}

func TestBytecodeBridgedCallbackSmallSlabFallback(t *testing.T) {
	const src = `std := import('std')
fn deep(n) if n = 0 { true -> 0, _ -> 1 + deep(n - 1) }
std.map([1100, 1101], deep)`
	ctx := NewContext(t.TempDir())
	ctx.LoadBuiltins()
	got, err := ctx.EvalBytecode(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "[1100, 1101]" {
		t.Fatalf("unexpected result: %s", got)
	}
}

func TestBytecodeBridgedCallbackEscapingClosures(t *testing.T) {
	const src = `std := import('std')
fn maker(n) fn() n
fns := std.map([4, 8], maker)
[fns.0(), fns.1()]`
	ctx := NewContext(t.TempDir())
	ctx.LoadBuiltins()
	got, err := ctx.EvalBytecode(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "[4, 8]" {
		t.Fatalf("unexpected result: %s", got)
	}
}

func TestBytecodeBridgedCallbackReentrantWithDispatchTrace(t *testing.T) {
	previous := traceDispatchEnabled
	traceDispatchEnabled = true
	defer func() { traceDispatchEnabled = previous }()
	ctx := NewContext(t.TempDir())
	ctx.LoadBuiltins()
	result, err := ctx.EvalBytecode(strings.NewReader(`std := import('std')
fn nested(n) if n = 0 { true -> 10, _ -> std.map([n - 1], nested).0 + 1 }
nested(4)`))
	if err != nil {
		t.Fatal(err)
	}
	if result.String() != "14" {
		t.Fatalf("unexpected result: %s", result)
	}
}

func TestBytecodeBridgedCallbackFrameResetAndRest(t *testing.T) {
	const src = `std := import('std')
fn f(x, i) { if i = 0 { true -> local := x }, [x, i, local] }
fn rest(x, xs...) [x, xs]
[std.map([7, 8], f), std.map([3, 4], rest)]`
	for _, bytecode := range []bool{false, true} {
		ctx := NewContext(t.TempDir())
		ctx.LoadBuiltins()
		var got Value
		var err error
		if bytecode {
			got, err = ctx.EvalBytecode(strings.NewReader(src))
		} else {
			got, err = ctx.Eval(strings.NewReader(src))
		}
		if err != nil {
			t.Fatal(err)
		}
		if want := `[[[7, 0, 7], [8, 1, ?]], [[3, [0]], [4, [1]]]]`; got.String() != want {
			t.Fatalf("bytecode=%v: got %s, want %s", bytecode, got, want)
		}
	}
}

func TestBytecodeBridgedCallbackSlabCleanupAndErrorRecovery(t *testing.T) {
	tokenizer := newTokenizer(`fn(x) 12 / x`, "callback-reset.oak")
	parser := newParser(tokenizer.tokenize())
	nodes, err := parser.parse()
	if err != nil {
		t.Fatal(err)
	}
	chunk := compileToByteCode(nodes)
	ctx := NewContext(t.TempDir())
	ctx.LoadBuiltins()
	value, err := ctx.EvalBytecodeChunk(chunk)
	if err != nil {
		t.Fatal(err)
	}
	cv := value.(*closureVal)
	vm := newVM(chunk, &ctx)
	vm.ensureClosureCallable(cv)
	if _, runtimeErr := cv.call([]Value{IntValue(0)}); runtimeErr == nil {
		t.Fatal("expected division error")
	}
	got, runtimeErr := cv.call([]Value{IntValue(3)})
	if runtimeErr != nil || got.String() != "4" {
		t.Fatalf("after error got %v, %v", got, runtimeErr)
	}

	// The root callback frame does not escape. Its retained slab must not
	// hold onto the argument after an error or a successful invocation.
	tokenizer = newTokenizer(`fn(x) len(x)`, "callback-cleanup.oak")
	parser = newParser(tokenizer.tokenize())
	nodes, err = parser.parse()
	if err != nil {
		t.Fatal(err)
	}
	chunk = compileToByteCode(nodes)
	value, err = ctx.EvalBytecodeChunk(chunk)
	if err != nil {
		t.Fatal(err)
	}
	cv = value.(*closureVal)
	vm = newVM(chunk, &ctx)
	arg := MakeList(IntValue(1))
	got, runtimeErr = vm.callClosure(cv, []Value{arg})
	if runtimeErr != nil || got.String() != "1" {
		t.Fatalf("got %v, %v", got, runtimeErr)
	}
	for i, slot := range vm.localsSlab[:vmSlabHeadroom+chunk.functions[cv.fnIdx].localCount] {
		if slot == arg {
			t.Fatalf("callback argument retained in slab slot %d", i)
		}
	}
}

func TestBytecodeBridgedCallbackNamedUpvalue(t *testing.T) {
	// Use name-based opcodes explicitly: newer compiler output often uses the
	// indexed variants, but callbacks from older chunks may still use these.
	chunk := &bytecodeChunk{
		code:      []byte{byte(opLoadLocal), 0, 0, byte(opStoreUpval), 0, 0, byte(opLoadUpval), 0, 0, byte(opReturn)},
		constants: []constEntry{{kind: constString, str: "captured"}},
		functions: []funcTemplate{{arity: 1, localCount: 1, localNames: []string{"x"}}},
	}
	ctx := NewContext(t.TempDir())
	ctx.LoadBuiltins()
	parent := &vmScope{names: []string{"captured"}, values: []Value{IntValue(1)}}
	cv := &closureVal{fnIdx: 0, parentScope: parent}
	vm := newVM(chunk, &ctx)
	got, err := vm.callClosure(cv, []Value{IntValue(42)})
	if err != nil || got.String() != "42" || parent.values[0].String() != "42" {
		t.Fatalf("got %v, err %v, captured %v", got, err, parent.values[0])
	}
}

func TestBytecodeBridgedCallbackRootSlabFallback(t *testing.T) {
	chunk := &bytecodeChunk{
		code:      []byte{byte(opLoadLocal), 0, 0, byte(opReturn)},
		functions: []funcTemplate{{arity: 1, localCount: vmSlabHeadroom + 1}},
	}
	ctx := NewContext(t.TempDir())
	ctx.LoadBuiltins()
	vm := newVM(chunk, &ctx)
	// A slab that cannot fit the callback must use the original heap path.
	vm.localsSlab = make([]Value, vmSlabHeadroom)
	got, err := vm.callClosure(&closureVal{fnIdx: 0}, []Value{IntValue(31)})
	if err != nil || got.String() != "31" {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestBytecodeBridgedCallbackTailCallSameTemplateDifferentCapture(t *testing.T) {
	const src = `std := import('std')
box := {target: ?}
fn make(x) fn(n) if n = 0 { true -> x, _ -> box.target(0) }
a := make(1)
box.target <- make(2)
std.map([1], a)`
	for _, bytecode := range []bool{false, true} {
		ctx := NewContext(t.TempDir())
		ctx.LoadBuiltins()
		var got Value
		var err error
		if bytecode {
			got, err = ctx.EvalBytecode(strings.NewReader(src))
		} else {
			got, err = ctx.Eval(strings.NewReader(src))
		}
		if err != nil {
			t.Fatalf("bytecode=%v: %v", bytecode, err)
		}
		if got.String() != "[2]" {
			t.Fatalf("bytecode=%v: got %v", bytecode, got)
		}
	}
}
