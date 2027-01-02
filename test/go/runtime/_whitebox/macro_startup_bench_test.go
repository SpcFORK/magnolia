package runtime

import (
	"strings"
	"testing"
)

// BenchmarkMacroFirstEvaluation measures a fresh context and its first source
// evaluation. It intentionally includes macro-runtime initialization; the
// plain case provides a non-macro control. It is not a whole-process benchmark.
func BenchmarkMacroFirstEvaluation(b *testing.B) {
	cases := []struct {
		name, source string
		want         string
	}{
		{"plain", "[1 + 1, 2 + 1]", "[2, 3]"},
		{"builtin", "comprehend(:array, x, [1, 2], true, x + 1)", "[2, 3]"},
		{"user", "mc addOne(n) string(n + 1)\n[addOne(1), addOne(2)]", "[2, 3]"},
	}
	for _, bytecode := range []bool{false, true} {
		mode := "interpreter"
		if bytecode {
			mode = "bytecode"
		}
		for _, tc := range cases {
			b.Run(mode+"/"+tc.name, func(b *testing.B) {
				dir := b.TempDir()
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					ctx := NewContext(dir)
					ctx.LoadBuiltins()
					eval := ctx.Eval
					if bytecode {
						eval = ctx.EvalBytecode
					}
					got, err := eval(strings.NewReader(tc.source))
					if err != nil || got.String() != tc.want {
						b.Fatalf("unexpected result: %v %v", got, err)
					}
				}
			})
		}
	}
}
