package runtime

import (
	"io"
	"strings"
	"testing"
)

func TestPersistedMacroPreflight(t *testing.T) {
	tokensOf := func(src string) []token {
		tokenizer := newTokenizer(src, "test")
		return tokenizer.tokenize()
	}
	for _, bytecode := range []bool{false, true} {
		ctx := NewContext(t.TempDir())
		ctx.LoadBuiltins()
		eval := ctx.Eval
		if bytecode {
			eval = ctx.EvalBytecode
		}
		if _, err := eval(strings.NewReader("mc twice(n) string(n * 2)")); err != nil {
			t.Fatal(err)
		}
		if ctx.macroDeclarations == nil {
			t.Fatal("macro declaration was not retained")
		}
		for _, src := range []string{"1 + 2", "'twice(9)'", "o := { x: 2 }\no.x + 1"} {
			tokens := tokensOf(src)
			if persistedMacroMayBeUsed(ctx.macroDeclarations, tokens) {
				t.Fatalf("bytecode=%v: unnecessary macro pass for %q", bytecode, src)
			}
			expanded, declarations, err := ctx.preprocessMacros(src, tokens, "test")
			if err != nil || expanded != src || declarations != nil {
				t.Fatalf("bytecode=%v: preflight changed %q: %q %v %v", bytecode, src, expanded, declarations, err)
			}
		}
		for _, src := range []string{"twice(6)", "6 |> twice()", "obj.twice(6)", "x := twice"} {
			if !persistedMacroMayBeUsed(ctx.macroDeclarations, tokensOf(src)) {
				t.Fatalf("bytecode=%v: missed possible macro reference %q", bytecode, src)
			}
		}
		if got, err := eval(strings.NewReader("1 + 2")); err != nil || !got.Eq(IntValue(3)) {
			t.Fatalf("bytecode=%v: ordinary expression: %v %v", bytecode, got, err)
		}
		for _, src := range []string{"twice(6)", "6 |> twice()"} {
			if got, err := eval(strings.NewReader(src)); err != nil || !got.Eq(IntValue(12)) {
				t.Fatalf("bytecode=%v: persisted call %q: %v %v", bytecode, src, got, err)
			}
		}
	}
	if !persistedMacroMayBeUsed(MakeString("bad metadata"), nil) {
		t.Fatal("invalid declaration metadata must use the full expansion path")
	}
	bad := ListValue{ObjectValue{"type": AtomValue("macroDef")}}
	if !persistedMacroMayBeUsed(&bad, nil) {
		t.Fatal("missing macro name must use the full expansion path")
	}
	var nilList *ListValue
	var nilName *StringValue
	if !persistedMacroMayBeUsed(nilList, nil) || !persistedMacroMayBeUsed(&ListValue{ObjectValue{"type": AtomValue("macroDef"), "name": nilName}}, nil) {
		t.Fatal("nil declaration metadata must use the full expansion path")
	}
}

func TestPersistedMacroPreflightMatchesFullExpansion(t *testing.T) {
	programs := []string{
		"1 + 2 * 3",
		"v := [1, 2, 3]\n[v.0, v.2, len(v)]",
		"o := { a: 4, b: 7 }\no.a + o.b",
		"fn add(a, b) a + b\n3 |> add(4)",
		"x := 2\nf := fn(y) x + y\nf(5)",
		"if true { true -> 'yes', _ -> 'no' }",
		"1 / 0",
		"fn (",
	}
	for _, bytecode := range []bool{false, true} {
		fast := NewContext(t.TempDir())
		slow := NewContext(t.TempDir())
		fast.LoadBuiltins()
		slow.LoadBuiltins()
		fastEval, slowEval := fast.Eval, slow.Eval
		if bytecode {
			fastEval, slowEval = fast.EvalBytecode, slow.EvalBytecode
		}
		for _, eval := range []func(io.Reader) (Value, error){fastEval, slowEval} {
			if _, err := eval(strings.NewReader("mc twice(n) string(n * 2)")); err != nil {
				t.Fatal(err)
			}
		}
		for _, src := range programs {
			tokenizer := newTokenizer(src, "test")
			tokens := tokenizer.tokenize()
			if persistedMacroMayBeUsed(fast.macroDeclarations, tokens) {
				t.Fatalf("not a macro-free test case: %q", src)
			}
			// Force the previous full path without changing the source parsed by it.
			forced := append(append([]token(nil), tokens...), token{kind: identifier, payload: "twice"})
			expanded, _, expandErr := slow.preprocessMacros(src, forced, "test")
			got, gotErr := fastEval(strings.NewReader(src))
			var want Value
			wantErr := expandErr
			if wantErr == nil {
				want, wantErr = slowEval(strings.NewReader(expanded))
			}
			if (gotErr != nil) != (wantErr != nil) || (gotErr == nil && got.String() != want.String()) {
				t.Fatalf("bytecode=%v source=%q: fast=%v %v full=%v %v", bytecode, src, got, gotErr, want, wantErr)
			}
		}
	}
}

func BenchmarkPersistedMacroUnrelatedEvaluation(b *testing.B) {
	for _, bytecode := range []bool{false, true} {
		name := "interpreter"
		if bytecode {
			name = "bytecode"
		}
		b.Run(name, func(b *testing.B) {
			ctx := NewContext(b.TempDir())
			ctx.LoadBuiltins()
			eval := ctx.Eval
			if bytecode {
				eval = ctx.EvalBytecode
			}
			if _, err := eval(strings.NewReader("mc twice(n) string(n * 2)")); err != nil {
				b.Fatal(err)
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				v, err := eval(strings.NewReader("1 + 2"))
				if err != nil || !v.Eq(IntValue(3)) {
					b.Fatalf("unexpected result: %v %v", v, err)
				}
			}
		})
	}
}
