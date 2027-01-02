package runtime

import "testing"

// Benchmark only the interpreter-to-VM closure bridge: compilation and child
// VM setup are outside the loop. The escaping case must retain heap scopes.
func BenchmarkBytecodeBridgedCallback(b *testing.B) {
	for _, tc := range []struct{ name, source string }{
		{"simple", `fn(x) x + 1`},
		{"escaping", `fn(x) { fn inner() x, inner }`},
		{"rest", `fn(x, rest...) x`},
	} {
		b.Run(tc.name, func(b *testing.B) {
			tokenizer := newTokenizer(tc.source, "callback-bench.oak")
			parser := newParser(tokenizer.tokenize())
			nodes, err := parser.parse()
			if err != nil {
				b.Fatal(err)
			}
			chunk := compileToByteCode(nodes)
			ctx := NewContext(b.TempDir())
			ctx.LoadBuiltins()
			v, err := ctx.EvalBytecodeChunk(chunk)
			if err != nil {
				b.Fatal(err)
			}
			cv, ok := v.(*closureVal)
			if !ok {
				b.Fatalf("expected closure, got %T", v)
			}
			vm := newVM(chunk, &ctx)
			args := []Value{IntValue(4), IntValue(5)}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				vm.sp = 0
				vm.frames = vm.frames[:0]
				vm.localSP = 0
				result, err := vm.callClosure(cv, args)
				if err != nil || result == nil {
					b.Fatalf("call returned %v, %v", result, err)
				}
			}
		})
	}
}
