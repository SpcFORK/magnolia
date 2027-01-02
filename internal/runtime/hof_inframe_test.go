package runtime

import (
	"fmt"
	"strings"
	"testing"
)

// Collection calls preserve the std.oak interpreter semantics.
func TestHOFProbeDifferential(t *testing.T) {
	cases := []struct {
		name string
		prog string
	}{
		{"heap_callee_preserves_recursive_slab", `std := import('std')
fn filtered(xs) std.filter(xs, fn(s) s != '')
xs := ['', 'some text', 'some text']
result := []
fn loop(i) if i < 3 { true -> { a := filtered(xs), result << [i, a], loop(i + 1) } }
loop(0)
result`},
		{"map_pipe", "std := import('std')\nxs := [3, 1, 2]\nxs |> std.map(fn(x) x * 2)"},
		{"map_1arg", "std := import('std')\nxs := [3, 1, 2]\nstd.map(xs, fn(x) x - 1)"},
		{"map_3arg", "std := import('std')\nxs := [10, 20]\nstd.map(xs, fn(a, b, c) a + b)"},
		{"map_2arg_index", "std := import('std')\nxs := [10, 20]\nstd.map(xs, fn(x, i) x + i)"},
		{"filter_true", "std := import('std')\nxs := [1, 2, 3, 4]\nstd.filter(xs, fn(x) x % 2 == 0)"},
		{"filter_nonbool", "std := import('std')\nxs := [1, 2, 3]\nstd.filter(xs, fn(x) 1)"},
		{"filter_index", "std := import('std')\nxs := [9, 8, 7, 6]\nstd.filter(xs, fn(x, i) i > 1)"},
		{"reduce_sum", "std := import('std')\nxs := [1, 2, 3, 4]\nstd.reduce(xs, 0, fn(a, x, i) a + x)"},
		{"reduce_pipe_with", "std := import('std')\nxs := [1, 2, 3]\nxs |> with std.reduce(0) fn(acc, x) acc + x * 10"},
		{"each_null", "std := import('std')\nxs := [1, 2, 3]\nstd.each(xs, fn(x) x)"},
		{"map_string", "std := import('std')\ns := 'abc'\nstd.map(s, fn(c) c)"},
		{"map_string_int", "std := import('std')\ns := 'abc'\nstd.map(s, fn(c) 65)"},
		{"map_string_bad", "std := import('std')\ns := 'abc'\nstd.map(s, fn(c) true)"},
		{"filter_string", "std := import('std')\ns := 'axbx'\nstd.filter(s, fn(c) c == 'a')"},
		{"nested_hof", "std := import('std')\nxs := [[1, 2], [3, 4]]\nstd.map(xs, fn(inner) std.reduce(inner, 0, fn(a, b) a + b))"},
		{"closure_capture", "std := import('std')\noff := 10\nxs := [1, 2, 3]\nstd.map(xs, fn(x) x + off)"},
		{"callback_tailrec", "std := import('std')\nxs := [3, 5]\nfn depth(n) if n { 0 -> 0, _ -> depth(n - 1) }\nstd.map(xs, fn(x) depth(x))"},
		{"hof_in_hof_args", "std := import('std')\nxs := [1, 2, 3]\nstd.map(std.map(xs, fn(x) x + 1), fn(y) y * 2)"},
		{"each_accumulate", "std := import('std')\nacc := []\nstd.each([1, 2, 3], fn(x, i) acc << x + i)\nacc"},
		{"empty_map", "std := import('std')\nstd.map([], fn(x) x)"},
		{"empty_reduce", "std := import('std')\nstd.reduce([], 42, fn(a, x) a + x)"},
		{"empty_each", "std := import('std')\nstd.each([], fn(x) x)"},
		{"map_named_cb", "std := import('std')\nxs := [1, 2]\nfn double(x) x * 2\nstd.map(xs, double)"},
		{"reduce_2arg_cb", "std := import('std')\nxs := [1, 2, 3]\nstd.reduce(xs, 0, fn(a, x) a + x)"},
		{"map_shadowed", "std := import('std')\nxs := [1, 2]\nmap := fn(l, f) 999\nmap(xs, fn(x) x)"},
	}
	// Incompatible string appends error in the interpreter; the old HOF
	// shortcut incorrectly returned a string or null instead.
	for _, name := range []string{"map_string_int", "map_string_bad"} {
		for _, tc := range cases {
			if tc.name == name {
				t.Run(name, func(t *testing.T) {
					expectProgramToError(t, tc.prog)
					expectProgramToErrorBytecode(t, tc.prog)
				})
			}
		}
	}

	// both engines error: object subjects fall back to the generic std path
	// and hit the same `<<` incompatibility (parity preserved)
	t.Run("map_object_fallback", func(t *testing.T) {
		prog := "std := import('std')\no := {a: 1, b: 2}\nstd.map(o, fn(x) x)"
		expectProgramToError(t, prog)
		expectProgramToErrorBytecode(t, prog)
	})
	for _, tc := range cases {
		if tc.name == "map_string_int" || tc.name == "map_string_bad" {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			expectProgramToReturnBytecode(t, tc.prog, func() Value {
				ctx := NewContext("/tmp")
				ctx.LoadBuiltins()
				v, err := ctx.Eval(strings.NewReader(tc.prog))
				if err != nil {
					t.Fatalf("tree-walker error: %s", err.Error())
				}
				return v
			}())
		})
	}
}

// A call's spelling never establishes its callee's identity. These cases
// also cover live input mutation and evaluation of the callee before args.
func TestHOFDispatchAndLiveMutation(t *testing.T) {
	cases := []string{
		`c := { map: fn(xs, f) 999, filter: fn(xs, f) 123, each: fn(xs, f) 456, reduce: fn(xs, seed, f) 789 }
[c.map([1,2], fn(x) x), c.filter([], fn(x) true), c.each('ab', fn(x) x), c.reduce([1], 0, fn(a,x) a + x)]`,
		`std := import('std')
xs := [1, 2]
result := std.map(xs, fn(x, i) { if i = 0 { true -> xs << 3 }, x })
[result, xs]`,
		`std := import('std')
xs := [1, 2]
result := std.filter(xs, fn(x, i) { if i = 0 { true -> xs.0 <- 9 }, true })
[result, xs]`,
		`c := { map: fn(xs, f) 111 }
fn arg() { c.map <- fn(xs, f) 222, [1] }
[c.map(arg(), fn(x) x), c.map([1], fn(x) x)]`,
		`std := import('std')
xs := [1, 2]
result := std.reduce(xs, 0, fn(a, x, i) { if i = 0 { true -> xs << 3 }, a + x })
[result, xs]`,
		`std := import('std')
std.map <- fn(xs, f) 333
std.map([1, 2], fn(x) x + 1)`,
		`std := import('std')
std._asPredicate <- fn(f) fn(x, i) 77
std.map([1, 2], fn(x) x + 1)`,
		`std := import('std')
xs := [1, 2]
seen := []
std.each(xs, fn(x, i) { seen << x, if i = 0 { true -> xs << 3 } })
[seen, xs]`,
	}
	for i, src := range cases {
		t.Run(fmt.Sprintf("case_%d", i), func(t *testing.T) {
			oracle := NewContext(t.TempDir())
			oracle.LoadBuiltins()
			want, err := oracle.Eval(strings.NewReader(src))
			if err != nil {
				t.Fatal(err)
			}
			ctx := NewContext(t.TempDir())
			ctx.LoadBuiltins()
			got, err := ctx.EvalBytecode(strings.NewReader(src))
			if err != nil {
				t.Fatal(err)
			}
			if got.String() != want.String() {
				t.Fatalf("bytecode %s != interpreter %s", got, want)
			}
		})
	}
}

// Construct legacy HOF opcodes as older Go-generated chunks did, including
// deserialized function tables whose original AST definitions are absent.
func TestLegacyHOFCallsActualCallee(t *testing.T) {
	for _, tc := range []struct {
		name, setup, call, want string
		op                      opcode
	}{
		{"custom", `c := { map: fn(xs, f) [911, f(xs.0)] }`, `c.map([10], fn(x) x + 1)`, `[911, 11]`, opHOFMap},
		{"filter", `c := { filter: fn(xs, f) [f(xs.0), 31] }`, `c.filter([10], fn(x) x + 1)`, `[11, 31]`, opHOFFilter},
		{"each", `c := { each: fn(xs, f) [f(xs.0), 32] }`, `c.each([10], fn(x) x + 1)`, `[11, 32]`, opHOFEach},
		{"reduce", `c := { reduce: fn(xs, n, f) [n, f(n, xs.0)] }`, `c.reduce([10], 5, fn(a, x) a + x)`, `[5, 15]`, opHOFReduce},
		{"std", `std := import('std')`, `std.map([1, 2], fn(x) x + 10)`, `[11, 12]`, opHOFMap},
		{"callee-before-arg", `c := { map: fn(xs, f) 111 }
fn arg() { c.map <- fn(xs, f) 222, [1] }`, `c.map(arg(), fn(x) x)`, `111`, opHOFMap},
		{"capture", `offset := 12
c := { map: fn(xs, f) f(xs.0) }`, `c.map([10], fn(x) x + offset)`, `22`, opHOFMap},
	} {
		for _, serialized := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/serialized=%v", tc.name, serialized), func(t *testing.T) {
				tokenizer := newTokenizer(tc.setup+"\n"+tc.call, "legacy-hof.oak")
				parser := newParser(tokenizer.tokenize())
				nodes, err := parser.parse()
				if err != nil {
					t.Fatal(err)
				}
				call, ok := nodes[len(nodes)-1].(fnCallNode)
				if !ok {
					t.Fatalf("expected call, got %T", nodes[len(nodes)-1])
				}
				co := newCompiler()
				for _, node := range nodes[:len(nodes)-1] {
					if !co.compileStmtExpr(node) {
						co.emitOp(opPop)
					}
				}
				idx, ok := legacyHOFCallbackFnIdx(co, call.args[len(call.args)-1])
				if !ok {
					t.Fatal("expected literal callback")
				}
				co.compileNode(call.fn)
				co.compileNode(call.args[0])
				if tc.op == opHOFReduce {
					co.compileNode(call.args[1])
				}
				co.emitOp(tc.op)
				co.emitU16(idx)
				co.emitOp(opHalt)
				chunk := &bytecodeChunk{code: co.code, constants: co.constants, functions: co.functions, topLevelNames: append([]string(nil), co.locals...), sourceMap: co.sourceMap}
				if serialized {
					for i := range chunk.functions {
						chunk.functions[i].defn = nil
						chunk.functions[i].needsHeapScope = true
					}
				}
				ctx := NewContext(t.TempDir())
				ctx.LoadBuiltins()
				got, err := ctx.EvalBytecodeChunk(chunk)
				if err != nil {
					t.Fatal(err)
				}
				if got.String() != tc.want {
					t.Fatalf("got %s want %s", got, tc.want)
				}
			})
		}
	}
}

// Generate the callback table entry used by old compiler-emitted HOF ops.
func legacyHOFCallbackFnIdx(co *compiler, arg astNode) (int, bool) {
	switch cb := arg.(type) {
	case fnNode:
		if len(co.fnScopeFlags) > 0 {
			co.fnScopeFlags[len(co.fnScopeFlags)-1] = true
		}
		return co.emitFunctionBody(&cb), true
	case *fnNode:
		if len(co.fnScopeFlags) > 0 {
			co.fnScopeFlags[len(co.fnScopeFlags)-1] = true
		}
		return co.emitFunctionBody(cb), true
	}
	return 0, false
}

func TestHOFGlobalBindingAcrossEvaluations(t *testing.T) {
	ctx := NewContext(t.TempDir())
	ctx.LoadBuiltins()
	if _, err := ctx.Eval(strings.NewReader(`map := fn(xs, f) 812`)); err != nil {
		t.Fatal(err)
	}
	got, err := ctx.EvalBytecode(strings.NewReader(`map([1, 2], fn(x) x + 1)`))
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "812" {
		t.Fatalf("got %s", got)
	}
}
