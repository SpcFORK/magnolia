package runtime

import (
	"strings"
	"testing"
)

func TestMacroEvaluationsPersistAndIsolate(t *testing.T) {
	for _, bytecode := range []bool{false, true} {
		ctx := NewContext(t.TempDir())
		ctx.LoadBuiltins()
		eval := ctx.Eval
		if bytecode {
			eval = ctx.EvalBytecode
		}
		if _, err := eval(strings.NewReader("mc twice(n) string(n * 2)")); err != nil {
			t.Fatalf("bytecode=%v declaration: %v", bytecode, err)
		}
		if got, err := eval(strings.NewReader("twice(6)")); err != nil || !got.Eq(IntValue(12)) {
			t.Fatalf("bytecode=%v later call: %v %v", bytecode, got, err)
		}
		if _, err := eval(strings.NewReader("mc twice(n) string(n * 3)")); err != nil {
			t.Fatalf("bytecode=%v redeclare: %v", bytecode, err)
		}
		if got, err := eval(strings.NewReader("twice(6)")); err != nil || !got.Eq(IntValue(18)) {
			t.Fatalf("bytecode=%v later redefined call: %v %v", bytecode, got, err)
		}
		if _, err := eval(strings.NewReader("mc twice(n) 'fn ('\ntwice(1)")); err == nil {
			t.Fatalf("bytecode=%v accepted invalid expansion", bytecode)
		}
		if got, err := eval(strings.NewReader("twice(6)")); err != nil || !got.Eq(IntValue(18)) {
			t.Fatalf("bytecode=%v failed declaration changed state: %v %v", bytecode, got, err)
		}
		child := ctx.ChildContext(t.TempDir())
		child.LoadBuiltins()
		if _, err := child.Eval(strings.NewReader("twice(6)")); err == nil {
			t.Fatalf("bytecode=%v declarations leaked into child", bytecode)
		}
	}
}

func TestBuiltinComprehensionContexts(t *testing.T) {
	for _, bytecode := range []bool{false, true} {
		ctx := NewContext(t.TempDir())
		ctx.LoadBuiltins()
		eval := ctx.Eval
		if bytecode {
			eval = ctx.EvalBytecode
		}
		if got, err := eval(strings.NewReader("xs := [1, 2, 3]\ncomprehend(:array, x, xs, x > 1, x * 2).(1)")); err != nil || !got.Eq(IntValue(6)) {
			t.Fatalf("bytecode=%v builtin: %v %v", bytecode, got, err)
		}
		if ctx.macroDeclarations != nil {
			t.Fatalf("bytecode=%v builtin polluted macro declarations", bytecode)
		}
		if got, err := eval(strings.NewReader("o := { comprehend: fn(x) x + 1 }\no.comprehend(5)")); err != nil || !got.Eq(IntValue(6)) {
			t.Fatalf("bytecode=%v property call: %v %v", bytecode, got, err)
		}
		if _, err := eval(strings.NewReader("comprehend(:array, x, [], true, x, 1, missing())")); err == nil || !strings.Contains(err.Error(), "expects binder") {
			t.Fatalf("bytecode=%v builtin arity: %v", bytecode, err)
		}
		if _, err := eval(strings.NewReader("mc comprehend(_) '42'")); err != nil {
			t.Fatalf("bytecode=%v override declaration: %v", bytecode, err)
		}
		if got, err := eval(strings.NewReader("comprehend(99)")); err != nil || !got.Eq(IntValue(42)) {
			t.Fatalf("bytecode=%v override call: %v %v", bytecode, got, err)
		}
	}
}

func TestBuiltinBindingContexts(t *testing.T) {
	programs := []string{
		"let_value(40, x, x + 2)",
		"if_present(40, x, x + 2, 0)",
		"tap_value(42, x, x + 1)",
		"recover_result({type: :error, code: 42}, e, e.code)",
	}
	for _, bytecode := range []bool{false, true} {
		ctx := NewContext(t.TempDir())
		ctx.LoadBuiltins()
		eval := ctx.Eval
		if bytecode {
			eval = ctx.EvalBytecode
		}
		for _, src := range programs {
			got, err := eval(strings.NewReader(src))
			if err != nil || !got.Eq(IntValue(42)) {
				t.Fatalf("bytecode=%v source=%q: %v %v", bytecode, src, got, err)
			}
		}
		if ctx.macroDeclarations != nil {
			t.Fatalf("bytecode=%v builtins polluted macro declarations", bytecode)
		}
		if got, err := eval(strings.NewReader("o := { if_present: fn(x) x + 1 }\no.if_present(41)")); err != nil || !got.Eq(IntValue(42)) {
			t.Fatalf("bytecode=%v property call: %v %v", bytecode, got, err)
		}
		if _, err := eval(strings.NewReader("let_value(missing(), 1, 2)")); err == nil || !strings.Contains(err.Error(), "let_value expects") {
			t.Fatalf("bytecode=%v invalid binder was not rejected: %v", bytecode, err)
		}
	}
}

func TestMacroInNativeWorker(t *testing.T) {
	out := runWorkerProgram(t, `
mc twice(n) string(n * 2)
worker := import('worker')
worker.task(:answer, fn(_) twice(21))
if worker.main?() -> {
    w := worker.spawn()
    w.run(:answer, ?, fn(result) { print(string(result)), w.terminate() })
}
`)
	if out != "42" {
		t.Fatalf("worker macro output = %q, want 42", out)
	}
}
