package runtime

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

func TestBytecodeStaticObjectKeys(t *testing.T) {
	cases := []struct {
		name, source string
		want         Value
	}{
		{"identifier-keys", `o := {a: 7, b: 9}
o.a + o.b`, IntValue(16)},
		{"string-keys", `o := {'long name': 7, 'é': 9}
o.('long name') + o.('é')`, IntValue(16)},
		{"escaped-key", `o := {'line\nfeed': 7}
o.('line\nfeed')`, IntValue(7)},
		{"duplicate", `o := {a: 1, a: 2}
o.a`, IntValue(2)},
		{"duplicate-spellings", `o := {a: 1, 'a': 2}
o.a`, IntValue(2)},
		{"duplicate-null", `o := {a: 1, a: ?}
o.a`, null},
		{"duplicate-empty", `o := {a: 1, a: _}
len(keys(o))`, IntValue(1)},
		{"value-order", `trace := 0
fn value() { trace <- trace * 10 + 1
trace }
o := {a: value(), b: value(), a: value()}
trace + o.a + o.b`, IntValue(233)},
		{"fresh-instances", `fn make() {a: 1, b: 2}
a := make()
b := make()
a.a <- 7
b.a`, IntValue(1)},
		{"literal-string-mutation", `text := 'alpha'
o := {'alpha': 7}
text << 'x'
o.('alpha')`, IntValue(7)},
		{"nested-values", `o := {a: {b: [7, 9]}}
o.a.b.(1)`, IntValue(9)},
		{"closures-as-values", `o := {a: fn() 7, b: fn() 9}
o.a() + o.b()`, IntValue(16)},
		{"rhs-reentrant", `o := {a: 1}
fn value() { o <- {a: 2}
3 }
o <- {a: value(), b: o.a}
o.a + o.b`, IntValue(5)},
		{"dynamic-fallback-order", `trace := 0
fn key() { trace <- trace * 10 + 1
'a' }
fn value() { trace <- trace * 10 + 2
7 }
o := {(key()): value(), b: value()}
trace`, IntValue(122)},
		{"computed-key-snapshot", `key := 'a'
fn value() { key << 'x'
7 }
o := {(key): value()}
o.('a')`, IntValue(7)},
		{"later-key-mutation", `key := 'a'
fn nextKey() { key << 'x'
'b' }
o := {(key): 7, (nextKey()): 9}
o.('a') + o.b`, IntValue(16)},
		{"computed-duplicates", `key := 'a'
o := {(key): 1, a: 2, (key): 3}
o.a`, IntValue(3)},
		{"numeric-computed-key", `key := 42
o := {(key): 7}
o.(42)`, IntValue(7)},

		{"integer-key-fallback", `o := {42: 7, a: 9}
o.(42) + o.a`, IntValue(16)},
		{"atom-key-fallback", `o := {:answer: 7}
o.answer`, IntValue(7)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expectProgramToReturn(t, tc.source, tc.want)
			expectProgramToReturnBytecode(t, tc.source, tc.want)
		})
	}
}

func TestBytecodeStaticObjectAdmission(t *testing.T) {
	for _, tc := range []struct {
		source string
		admit  bool
	}{
		{`{a: 1, b: 2}`, true},
		{`{'a': 1, 'b': 2}`, true},
		{`{a: 1, 'a': 2}`, true},
		{`{a: f(), b: g()}`, true},
		{`{}`, false},
		{`{42: 7}`, false},
		{`{:answer: 7}`, false},
		{`{(key): 7}`, false},
		{`{a: 1, (key()): 7}`, false},
	} {
		t.Run(tc.source, func(t *testing.T) {
			tk := newTokenizer(tc.source, "admission.oak")
			p := newParser(tk.tokenize())
			nodes, err := p.parse()
			if err != nil {
				t.Fatal(err)
			}
			n, ok := nodes[0].(objectNode)
			if !ok {
				t.Fatalf("not object: %T", nodes[0])
			}
			co := newCompiler()
			if got := co.compileStaticObject(n); got != tc.admit {
				t.Fatalf("admission %v, want %v", got, tc.admit)
			}
			if !tc.admit && (len(co.code) != 0 || len(co.constants) != 0 || len(co.locals) != 0) {
				t.Fatal("failed proof mutated compiler")
			}
			if tc.admit {
				chunk := compileToByteCode(nodes)
				if text := disassemble(chunk); !strings.Contains(text, "MAKE_OBJECT_KEYS") {
					t.Fatalf("missing opcode:\n%s", text)
				}
			}
		})
	}
}

// A synthetic legacy MAKE_OBJECT chunk remains executable after adding the
// optional instruction. Both layouts use the existing .mgb string pool format.
func TestBytecodeObjectChunkCompatibility(t *testing.T) {
	consts := []constEntry{{kind: constString, str: "a"}}
	legacy := []byte{byte(opConstStr), 0, 0, byte(opConstInt), 1, 0, 0, 0, byte(opConstStr), 0, 0, byte(opConstInt), 2, 0, 0, 0, byte(opMakeObj), 2, 0, byte(opHalt)}
	native := []byte{byte(opConstInt), 1, 0, 0, 0, byte(opConstInt), 2, 0, 0, 0, byte(opMakeObjKeys), 2, 0, 0, 0, 0, 0, byte(opHalt)}
	for _, code := range [][]byte{legacy, native} {
		var blob bytes.Buffer
		blob.WriteString(mgbMagic)
		binary.Write(&blob, binary.LittleEndian, uint16(mgbVersion))
		section := func(data []byte) { binary.Write(&blob, binary.LittleEndian, uint32(len(data))); blob.Write(data) }
		section(code)
		var pool bytes.Buffer
		binary.Write(&pool, binary.LittleEndian, uint32(len(consts)))
		for _, constant := range consts {
			pool.WriteByte(byte(constant.kind))
			binary.Write(&pool, binary.LittleEndian, uint32(len(constant.str)))
			pool.WriteString(constant.str)
		}
		section(pool.Bytes())
		section([]byte{0, 0, 0, 0})
		section([]byte{0, 0, 0, 0})
		chunk, err := loadBytecodeChunk(blob.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		ctx := NewContext(t.TempDir())
		ctx.LoadBuiltins()
		got, err := ctx.EvalBytecodeChunk(chunk)
		if err != nil {
			t.Fatal(err)
		}
		if !got.Eq(ObjectValue{"a": IntValue(2)}) {
			t.Fatalf("got %v", got)
		}
		if strings.Contains(disassemble(chunk), "invalid") {
			t.Fatal("invalid disassembly")
		}
	}
}

func TestBytecodeStaticObjectMalformedOperands(t *testing.T) {
	for _, tc := range []struct {
		name string
		code []byte
		pool []constEntry
	}{
		{"missing-computed-key", []byte{byte(opCaptureObjKey)}, nil},
		{"missing-count", []byte{byte(opMakeObjKeys)}, nil},
		{"short-count", []byte{byte(opMakeObjKeys), 1}, nil},
		{"missing-key", []byte{byte(opConstNull), byte(opMakeObjKeys), 1, 0}, nil},
		{"stack-underflow", []byte{byte(opMakeObjKeys), 1, 0, 0, 0}, nil},
		{"bad-index", []byte{byte(opConstNull), byte(opMakeObjKeys), 1, 0, 0, 0}, nil},
		{"wrong-kind", []byte{byte(opConstNull), byte(opMakeObjKeys), 1, 0, 0, 0}, []constEntry{{kind: constFloat, f: 7}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			chunk := &bytecodeChunk{code: tc.code, constants: tc.pool}
			ctx := NewContext(t.TempDir())
			ctx.LoadBuiltins()
			if _, err := newVM(chunk, &ctx).run(); err == nil {
				t.Fatal("expected invalid operand error")
			}
			// Variable-length disassembly must also terminate on short operands.
			if text := disassemble(chunk); !strings.Contains(text, "OBJECT_KEY") {
				t.Fatalf("missing opcode: %s", text)
			}
		})
	}
}

// Prebuilt bytecode and VM exclude parse/compile costs. Both allocation
// measurements include identical run setup and result escape. The fresh map
// still allocates; assert a relative key-materialization allocation reduction.
func TestBytecodeStaticObjectKeyAllocationBudget(t *testing.T) {
	code := []byte{byte(opConstNull), byte(opConstNull), byte(opMakeObjKeys), 2, 0, 0, 0, 1, 0, byte(opHalt)}
	chunk := &bytecodeChunk{code: code, constants: []constEntry{{kind: constString, str: "a"}, {kind: constString, str: "b"}}}
	ctx := NewContext(t.TempDir())
	vm := newVM(chunk, &ctx)
	run := func() {
		vm.pc = 0
		vm.sp = 0
		v, err := vm.run()
		if err != nil {
			t.Fatal(err)
		}
		entityCostSink = v
	}
	// vm.run creates a fixed top-level-local window. Compare the optimized and
	// legacy constructors with identical setup rather than baking in Go's map size.
	optimized := testing.AllocsPerRun(100, run)
	chunk.code = []byte{byte(opConstStr), 0, 0, byte(opConstNull), byte(opConstStr), 1, 0, byte(opConstNull), byte(opMakeObj), 2, 0, byte(opHalt)}
	legacy := testing.AllocsPerRun(100, run)
	if optimized >= legacy {
		t.Fatalf("constant keys allocate %v, legacy %v", optimized, legacy)
	}
	// Two materialized mutable StringValue headers and their byte buffers vanish.
	if legacy-optimized < 4 {
		t.Fatalf("key allocation reduction %v, want at least 4", legacy-optimized)
	}
}

func TestBytecodeComputedObjectKeyErrorOrder(t *testing.T) {
	for _, source := range []string{`{(false): effect()}`, `{false: effect()}`, `{(?): effect()}`} {
		for _, bytecode := range []bool{false, true} {
			ctx := NewContext(t.TempDir())
			ctx.LoadBuiltins()
			calls := 0
			ctx.LoadFunc("effect", func(args []Value) (Value, *runtimeError) { calls++; return IntValue(7), nil })
			eval := ctx.Eval
			if bytecode {
				eval = ctx.EvalBytecode
			}
			if _, err := eval(strings.NewReader(source)); err == nil {
				t.Fatalf("bytecode=%v source=%s: invalid key accepted", bytecode, source)
			}
			if calls != 0 {
				t.Fatalf("bytecode=%v source=%s: value ran before invalid key rejected", bytecode, source)
			}
		}
	}
}
