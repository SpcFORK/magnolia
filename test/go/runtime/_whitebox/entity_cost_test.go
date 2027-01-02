package runtime

// Entity-cost fixtures are semantic batches, not isolated instruction latency.
// All engines execute the SAME Oak body with a runtime n parameter. Native Go
// references describe a typed implementation of that body, not language parity.
import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"
)

const entityCostN = 128

type entityCostFixture struct {
	Name      string `json:"name"`
	Entity    string `json:"entity"`
	Count     int    `json:"entities_per_batch"`
	Want      int64  `json:"expected"`
	Body      string `json:"body"`
	reference func(int) int64
}

func entityCostFixtures() []entityCostFixture {
	loop := func(setup, step, result string) string {
		return setup + "\nfn loop(i, acc) if i < n { true -> {\n" + step + "\nloop(i + 1, acc + i) }, _ -> " + result + " }\nloop(0, 0)"
	}
	return []entityCostFixture{
		{"control", "loop_iteration", entityCostN, 8128, loop("", "", "acc"), func(n int) int64 {
			var v int64
			for i := 0; i < n; i++ {
				v += int64(i)
			}
			return v
		}},
		{"int_arithmetic", "multiply_mod_add", entityCostN, 1764, loop("x := 0", "x <- x + (i * 3) % 29", "x"), func(n int) int64 {
			var v int64
			for i := 0; i < n; i++ {
				v += int64(i * 3 % 29)
			}
			return v
		}},
		{"function_call", "function_call", entityCostN, 8128, loop("fn identity(x) x\nx := 0", "x <- x + identity(i)", "x"), func(n int) int64 {
			var v int64
			for i := 0; i < n; i++ {
				v += entityCostIdentity(int64(i))
			}
			return v
		}},
		{"closure_capture", "captured_update", entityCostN, 8128, loop("x := 0\nfn add(v) x <- x + v", "add(i)", "x"), func(n int) int64 {
			var v int64
			add := func(x int64) { v += x }
			for i := 0; i < n; i++ {
				add(int64(i))
			}
			return v
		}},
		{"record_create", "two_field_record", entityCostN, 16384, loop("x := 0", "row := { a: i, b: i + 1 }\nx <- x + row.a + row.b", "x"), func(n int) int64 {
			var v int64
			for i := 0; i < n; i++ {
				r := struct{ a, b int64 }{int64(i), int64(i + 1)}
				v += r.a + r.b
			}
			return v
		}},
		{"field_read", "field_read", entityCostN, 896, loop("row := { a: 7, b: 9 }\nx := 0", "x <- x + row.a", "x"), func(n int) int64 {
			r := struct{ a, b int64 }{7, 9}
			var v int64
			for i := 0; i < n; i++ {
				v += r.a
			}
			return v
		}},
		{"field_write", "field_write", entityCostN, 127, loop("row := { a: 0, b: 9 }", "row.a <- i", "row.a"), func(n int) int64 {
			r := struct{ a, b int64 }{0, 9}
			for i := 0; i < n; i++ {
				r.a = int64(i)
			}
			return r.a
		}},
		{"list_push", "list_append", entityCostN, 128, loop("xs := []", "xs << i", "len(xs)"), func(n int) int64 {
			xs := []int64{}
			for i := 0; i < n; i++ {
				xs = append(xs, int64(i))
			}
			return int64(len(xs))
		}},
		{"list_index", "list_index_read", entityCostN, 896, loop("xs := [7, 9, 11, 13]\nx := 0", "x <- x + xs.(0)", "x"), func(n int) int64 {
			xs := []int64{7, 9, 11, 13}
			var v int64
			for i := 0; i < n; i++ {
				v += xs[0]
			}
			return v
		}},
		{"integer_key", "integer_key_lookup", entityCostN, 896, loop("cache := {}\ncache.(42) <- 7\nx := 0", "x <- x + cache.(42)", "x"), func(n int) int64 {
			cache := map[int64]int64{42: 7}
			var v int64
			for i := 0; i < n; i++ {
				v += cache[42]
			}
			return v
		}},
		{"builtin_len", "builtin_call", entityCostN, 512, loop("xs := [7, 9, 11, 13]\nx := 0", "x <- x + len(xs)", "x"), func(n int) int64 {
			xs := []int64{7, 9, 11, 13}
			var v int64
			for i := 0; i < n; i++ {
				v += int64(len(xs))
			}
			return v
		}},
		{"string_build", "string_append", entityCostN, 128, loop("s := ''", "s << 'a'", "len(s)"), func(n int) int64 {
			var s strings.Builder
			for i := 0; i < n; i++ {
				s.WriteByte('a')
			}
			return int64(s.Len())
		}},
	}
}

//go:noinline
func entityCostIdentity(v int64) int64 { return v }

func (f entityCostFixture) source() string { return "fn entityCostRun(n) {\n" + f.Body + "\n}" }

func entityCostParse(tb testing.TB, source string) []astNode {
	tb.Helper()
	tk := newTokenizer(source, "entity-cost.oak")
	p := newParser(tk.tokenize())
	nodes, err := p.parse()
	if err != nil {
		tb.Fatal(err)
	}
	return optimizeAST(nodes)
}

// Entity metrics amortize the WHOLE timed batch including loop/call/control
// overhead. No baseline subtraction, allocation sampling or timing of parsing.
func entityCostMetrics(b *testing.B, entities int) {
	b.Helper()
	b.ReportMetric(float64(entities), "entities/op")
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(entities), "ns/entity")
}

var entityCostSink Value
var entityCostNativeSink int64

func BenchmarkEntityCost(b *testing.B) {
	for _, f := range entityCostFixtures() {
		b.Run(f.Name, func(b *testing.B) {
			nodes := entityCostParse(b, f.source()+fmt.Sprintf("\nentityCostRun(%d)", entityCostN))
			chunk := compileToByteCode(nodes)
			b.Run("tree", func(b *testing.B) {
				ctx := NewContext(".")
				ctx.LoadBuiltins()
				v, e := ctx.evalNodes(nodes)
				if e != nil || v == nil || !v.Eq(IntValue(f.Want)) {
					b.Fatalf("oracle: %v %v", v, e)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					v, e = ctx.evalNodes(nodes)
					if e != nil {
						b.Fatal(e)
					}
				}
				b.StopTimer()
				entityCostSink = v
				if !v.Eq(IntValue(f.Want)) {
					b.Fatal("oracle after timing")
				}
				entityCostMetrics(b, f.Count)
			})
			b.Run("vm", func(b *testing.B) {
				ctx := NewContext(".")
				ctx.LoadBuiltins()
				run := func() (Value, *runtimeError) {
					vm := acquireVM(chunk, &ctx)
					v, e := vm.run()
					releaseVM(vm)
					return v, e
				}
				v, e := run()
				if e != nil || v == nil || !v.Eq(IntValue(f.Want)) {
					b.Fatalf("oracle: %v %v", v, e)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					v, e = run()
					if e != nil {
						b.Fatal(e)
					}
				}
				b.StopTimer()
				entityCostSink = v
				if !v.Eq(IntValue(f.Want)) {
					b.Fatal("oracle after timing")
				}
				entityCostMetrics(b, f.Count)
			})
			b.Run("native_reference", func(b *testing.B) {
				if v := f.reference(entityCostN); v != f.Want {
					b.Fatalf("reference oracle %d want %d", v, f.Want)
				}
				var v int64
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					v = f.reference(entityCostN)
				}
				b.StopTimer()
				entityCostNativeSink = v
				if v != f.Want {
					b.Fatal("reference oracle after timing")
				}
				entityCostMetrics(b, f.Count)
			})
		})
	}
}

func TestEntityCostOracles(t *testing.T) {
	for _, f := range entityCostFixtures() {
		t.Run(f.Name, func(t *testing.T) {
			source := f.source() + fmt.Sprintf("\nentityCostRun(%d)", entityCostN)
			expectProgramToReturn(t, source, IntValue(f.Want))
			expectProgramToReturnBytecode(t, source, IntValue(f.Want))
			if v := f.reference(entityCostN); v != f.Want {
				t.Fatalf("reference %d want %d", v, f.Want)
			}
		})
	}
}

// Inventory/export runs once outside measurement. Dynamic dispatch accounting
// is separate, so instrumentation cannot contaminate the timing samples.
func TestEntityCostExport(t *testing.T) {
	dir := os.Getenv("MAGNOLIA_ENTITY_EXPORT")
	if dir == "" {
		t.Skip("set MAGNOLIA_ENTITY_EXPORT to export AOT fixtures/inventory")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	type inventory struct {
		entityCostFixture
		Source     string            `json:"source"`
		CodeBytes  int               `json:"bytecode_bytes"`
		Dispatches map[string]uint64 `json:"dynamic_dispatches"`
	}
	rows := []inventory{}
	for _, f := range entityCostFixtures() {
		source := filepath.Join(dir, f.Name+".oak")
		if err := os.WriteFile(source, []byte(f.source()), 0600); err != nil {
			t.Fatal(err)
		}
		nodes := entityCostParse(t, f.source()+fmt.Sprintf("\nentityCostRun(%d)", entityCostN))
		chunk := compileToByteCode(nodes)
		ctx := NewContext(".")
		ctx.LoadBuiltins()
		vm := newVM(chunk, &ctx)
		vm.dispatch = make([]uint64, len(opcodeNames))
		vm.dispatched = true
		v, e := vm.run()
		if e != nil || !v.Eq(IntValue(f.Want)) {
			t.Fatalf("inventory oracle: %v %v", v, e)
		}
		counts := map[string]uint64{}
		for i, count := range vm.dispatch {
			if count > 0 {
				counts[opcodeNames[i]] = count
			}
		}
		rows = append(rows, inventory{f, source, len(chunk.code), counts})
	}
	manifest := struct {
		Schema   int                `json:"schema"`
		N        int                `json:"n"`
		Layout   map[string]uintptr `json:"shallow_layout_bytes"`
		Fixtures []inventory        `json:"fixtures"`
	}{
		1, entityCostN, map[string]uintptr{"Value_interface": unsafe.Sizeof(entityCostSink), "ListValue_header": unsafe.Sizeof(ListValue{}), "ObjectValue_handle": unsafe.Sizeof(ObjectValue{}), "FnValue": unsafe.Sizeof(FnValue{}), "VM_struct": unsafe.Sizeof(VM{}), "callFrame": unsafe.Sizeof(callFrame{})}, rows,
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "inventory.json"), append(data, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}

// Host primitives isolate runtime helper costs from language-loop overhead.
func BenchmarkEntityRuntime(b *testing.B) {
	b.Run("box_cached_int", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			entityCostSink = makeIntValue(int64(i & 127))
		}
	})
	b.Run("box_uncached_int", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			entityCostSink = makeIntValue(int64(i + 1000000))
		}
	})
	b.Run("object_string_read", func(b *testing.B) {
		o := ObjectValue{"a": IntValue(7)}
		k := MakeString("a")
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			v, e := vmGetProp(o, k)
			if e != "" {
				b.Fatal(e)
			}
			entityCostSink = v
		}
	})
	b.Run("object_integer_read", func(b *testing.B) {
		o := ObjectValue{"42": IntValue(7)}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			v, e := vmGetProp(o, IntValue(42))
			if e != "" {
				b.Fatal(e)
			}
			entityCostSink = v
		}
	})
	b.Run("object_field_write", func(b *testing.B) {
		o := ObjectValue{"a": IntValue(7)}
		k := MakeString("a")
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			vmSetProp(o, k, IntValue(7))
		}
		entityCostSink = o
	})
	b.Run("list_read", func(b *testing.B) {
		xs := ListValue{IntValue(7)}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			v, e := vmGetProp(&xs, IntValue(0))
			if e != "" {
				b.Fatal(e)
			}
			entityCostSink = v
		}
	})
	b.Run("interop_acyclic", func(b *testing.B) {
		ctx := NewContext(".")
		vm := newVM(&bytecodeChunk{}, &ctx)
		o := ObjectValue{"a": IntValue(7)}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			entityCostSink = vm.interopValue(o)
		}
	})
	b.Run("interop_cycle", func(b *testing.B) {
		ctx := NewContext(".")
		vm := newVM(&bytecodeChunk{}, &ctx)
		o := ObjectValue{}
		o["self"] = o
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			entityCostSink = vm.interopValue(o)
		}
	})
	b.Run("interop_shared_graph", func(b *testing.B) {
		ctx := NewContext(".")
		vm := newVM(&bytecodeChunk{}, &ctx)
		root := ObjectValue{}
		xs := ListValue{}
		root["xs"] = &xs
		for i := 0; i < 32; i++ {
			xs = append(xs, ObjectValue{"root": root, "xs": &xs})
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			entityCostSink = vm.interopValue(root)
		}
	})

}

// Frontend timings are explicitly separate from steady-state entity execution.
func BenchmarkEntityFrontend(b *testing.B) {
	f := entityCostFixtures()[0]
	source := f.source() + fmt.Sprintf("\nentityCostRun(%d)", entityCostN)
	b.Run("parse_optimize", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			nodes := entityCostParse(b, source)
			if len(nodes) == 0 {
				b.Fatal("empty AST")
			}
		}
	})
	b.Run("compile_bytecode", func(b *testing.B) {
		nodes := entityCostParse(b, source)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			chunk := compileToByteCode(nodes)
			if len(chunk.code) == 0 {
				b.Fatal("empty chunk")
			}
		}
	})
}
