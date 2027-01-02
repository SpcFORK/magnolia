package runtime

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

// Version 2 function tables have no needsHeapScope bit. Simulate the loading
// boundary using real compiler-generated functions; escaped closures must keep
// their ancestor slots after a frame returns and must not share other calls.
func TestMGBV2FunctionScopes(t *testing.T) {
	const source = `
fn make(n) {
 value := n
 { inc: fn() { value <- value + 1, value }, get: fn() value }
}
a := make(1)
b := make(10)
[a.inc(), a.inc(), b.inc(), a.get(), b.get()]`
	tokenizer := newTokenizer(source, "mgb-scope.oak")
	tokens := tokenizer.tokenize()
	parser := newParser(tokens)
	nodes, err := parser.parse()
	if err != nil {
		t.Fatal(err)
	}
	chunk := compileToByteCode(nodes)
	var table bytes.Buffer
	write := func(v any) {
		if err := binary.Write(&table, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	write(uint32(len(chunk.functions)))
	for _, f := range chunk.functions {
		write(uint32(f.offset))
		write(uint16(f.arity))
		write(uint16(f.localCount))
		if f.hasRestArg {
			write(uint8(1))
		} else {
			write(uint8(0))
		}
		write(uint16(len(f.localNames)))
		for _, name := range f.localNames {
			write(uint16(len(name)))
			table.WriteString(name)
		}
	}
	functions, err := deserializeFunctionTable(table.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	for i, f := range functions {
		if !f.needsHeapScope {
			t.Fatalf("deserialized function %d lacks conservative scope", i)
		}
	}
	chunk.functions = functions
	ctx := NewContext(t.TempDir())
	ctx.LoadBuiltins()
	got, err := ctx.EvalBytecodeChunk(chunk)
	ctx.Wait()
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "[2, 3, 11, 3, 11]" {
		t.Fatalf("got %s", got.String())
	}
}

// Isolate the frame-allocation tradeoff. Both cases run the same bytecode and
// produce the same value; unlike the regression fixture there are no captures.
func BenchmarkMGBV2ScopeFrameCost(b *testing.B) {
	source := "fn id(x) x + 1\n" + strings.Repeat("id(1)\n", 2000) + "7"
	tokenizer := newTokenizer(source, "scope-bench.oak")
	parser := newParser(tokenizer.tokenize())
	nodes, err := parser.parse()
	if err != nil {
		b.Fatal(err)
	}
	chunk := compileToByteCode(nodes)
	ctx := NewContext(b.TempDir())
	ctx.LoadBuiltins()
	defer ctx.Wait()
	for _, mode := range []struct {
		name string
		heap bool
	}{{"slab", false}, {"heap", true}} {
		b.Run(mode.name, func(b *testing.B) {
			for i := range chunk.functions {
				chunk.functions[i].needsHeapScope = mode.heap
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				v, err := ctx.EvalBytecodeChunk(chunk)
				if err != nil || v.String() != "7" {
					b.Fatalf("got %v, %v", v, err)
				}
			}
		})
	}
}
