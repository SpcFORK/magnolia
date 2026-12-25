package wasm

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os/exec"
	"strings"
	"testing"
)

func uleb(n uint32) []byte {
	var b []byte
	for {
		v := byte(n & 127)
		n >>= 7
		if n != 0 {
			v |= 128
		}
		b = append(b, v)
		if n == 0 {
			return b
		}
	}
}
func sleb(n int64) []byte {
	var b []byte
	for {
		v := byte(n & 127)
		n >>= 7
		done := (n == 0 && v&64 == 0) || (n == -1 && v&64 != 0)
		if !done {
			v |= 128
		}
		b = append(b, v)
		if done {
			return b
		}
	}
}
func sec(id byte, b []byte) []byte { return append(append([]byte{id}, uleb(uint32(len(b)))...), b...) }
func mod(sections ...[]byte) []byte {
	out := []byte{0, 97, 115, 109, 1, 0, 0, 0}
	for _, s := range sections {
		out = append(out, s...)
	}
	return out
}
func typeSection(params, results []Type) []byte {
	b := []byte{1, 0x60, byte(len(params))}
	for _, v := range params {
		b = append(b, byte(v))
	}
	b = append(b, byte(len(results)))
	for _, v := range results {
		b = append(b, byte(v))
	}
	return sec(1, b)
}
func bodySection(body []byte) []byte {
	return sec(10, append(append([]byte{1}, uleb(uint32(len(body)))...), body...))
}
func single(params, results []Type, code, memory, data []byte) []byte {
	sections := [][]byte{typeSection(params, results), sec(3, []byte{1, 0})}
	if memory != nil {
		sections = append(sections, sec(5, memory))
	}
	sections = append(sections, sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 0}), bodySection(append([]byte{0}, code...)))
	if data != nil {
		sections = append(sections, sec(11, data))
	}
	return mod(sections...)
}
func instantiate(t *testing.T, m *Module) *Instance {
	t.Helper()
	i, e := m.Instantiate()
	if e != nil {
		t.Fatal(e)
	}
	return i
}
func invoke(t *testing.T, b []byte, args ...Value) []Value {
	t.Helper()
	m, e := Decode(b)
	if e != nil {
		t.Fatal(e)
	}
	v, e := instantiate(t, m).Call("main", args...)
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func TestIntegerExecution(t *testing.T) {
	b := single(two32, one32, []byte{0x20, 0, 0x20, 1, 0x6a, 0x0b}, nil, nil)
	if v := invoke(t, b, Int32(2147483647), Int32(1)); v[0] != Int32(-2147483648) {
		t.Fatal(v)
	}
	b = single(one64, one64, []byte{0x20, 0, 0x42, 1, 0x7c, 0x0f, 0x00, 0x0b}, nil, nil)
	if v := invoke(t, b, Int64(9223372036854775807)); v[0] != Int64(-9223372036854775808) {
		t.Fatal(v)
	}
	// Local declaration, zero initialization, tee, select and drop.
	body := []byte{1, 1, 0x7f, 0x20, 0, 0x41, 7, 0x22, 0, 0x41, 0, 0x1b, 0x41, 9, 0x1a, 0x0b}
	b = mod(typeSection(none, one32), sec(3, []byte{1, 0}), sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 0}), bodySection(body))
	if v := invoke(t, b); v[0] != Int32(7) {
		t.Fatal(v)
	}
}
func TestDirectCalls(t *testing.T) {
	// Both functions share (i64)->i64. main calls function 1, which adds one.
	a := []byte{0, 0x20, 0, 0x10, 1, 0x0b}
	b := []byte{0, 0x20, 0, 0x42, 1, 0x7c, 0x0b}
	code := append([]byte{2, byte(len(a))}, a...)
	code = append(code, byte(len(b)))
	code = append(code, b...)
	bin := mod(typeSection(one64, one64), sec(3, []byte{2, 0, 0}), sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 0}), sec(10, code))
	if v := invoke(t, bin, Int64(41)); v[0] != Int64(42) {
		t.Fatal(v)
	}
	m, e := Decode(bin)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = instantiate(t, m).CallWithFuel("main", 1, Int64(41)); e == nil || !strings.Contains(e.Error(), "budget") {
		t.Fatal(e)
	}
	// Self recursion shares fuel and has a separate depth bound.
	recursive := single(none, none, []byte{0x10, 0, 0x0b}, nil, nil)
	m, e = Decode(recursive)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = instantiate(t, m).CallWithFuel("main", 10); e == nil || !strings.Contains(e.Error(), "budget") {
		t.Fatal(e)
	}
	if _, e = instantiate(t, m).Call("main"); e == nil || !strings.Contains(e.Error(), "depth") {
		t.Fatal(e)
	}
}
func TestMemory(t *testing.T) {
	memory := []byte{1, 1, 1, 2} // one memory, min 1, max 2 pages
	data := []byte{1, 0, 0x41, 0, 0x0b, 3, 'a', 'b', 'c'}
	b := single(none, one32, []byte{0x41, 1, 0x2d, 0, 0, 0x0b}, memory, data)
	if v := invoke(t, b); v[0] != Int32('b') {
		t.Fatal(v)
	}
	// Unaligned access at effective address 1+2 is legal.
	b = single(none, one64, []byte{0x41, 1, 0x42, 0x7f, 0x37, 0, 2, 0x41, 1, 0x29, 0, 2, 0x0b}, memory, nil)
	if v := invoke(t, b); v[0] != Int64(-1) {
		t.Fatal(v)
	}
	for op := byte(0x2c); op <= 0x35; op++ {
		typ, size, signed, _, _ := memoryOp(op)
		code := []byte{0x41, 0, op, 0, 0, 0x0b}
		b = single(none, []Type{typ}, code, memory, []byte{1, 0, 0x41, 0, 0x0b, 4, 255, 255, 255, 255})
		v := invoke(t, b)[0]
		want := uint64(1)<<(size*8) - 1
		if signed {
			want = ^uint64(0)
		}
		if typ == I32 {
			want = uint64(uint32(want))
		}
		if v.Bits != want {
			t.Fatalf("op %x: %x != %x", op, v.Bits, want)
		}
	}
	for _, op := range []byte{0x36, 0x37, 0x3a, 0x3b, 0x3c, 0x3d, 0x3e} {
		typ, size, _, _, _ := memoryOp(op)
		constant := byte(0x41)
		if typ == I64 {
			constant = 0x42
		}
		b = single(none, one32, []byte{0x41, 0, constant, 0x7f, op, 0, 0, 0x41, 0, 0x28, 0, 0, 0x0b}, memory, nil)
		v := invoke(t, b)[0]
		want := uint32(0xffffffff)
		if size < 4 {
			want = 1<<(size*8) - 1
		}
		if uint32(v.Bits) != want {
			t.Fatalf("store %x: %x != %x", op, v.Bits, want)
		}
	}
	// Growth preserves prior bytes and zeroes new pages; failure leaves size unchanged.
	b = single(one32, one32, []byte{0x20, 0, 0x40, 0, 0x0b}, memory, data)
	m, e := Decode(b)
	if e != nil {
		t.Fatal(e)
	}
	i := instantiate(t, m)
	for n, want := range []int32{1, -1, 2} {
		delta := int32(1)
		if n == 2 {
			delta = 0
		}
		v, e := i.Call("main", Int32(delta))
		if e != nil || v[0] != Int32(want) {
			t.Fatalf("grow: %v %v", v, e)
		}
	}
	if len(i.memory) != 2*pageSize || i.memory[0] != 'a' || i.memory[pageSize] != 0 {
		t.Fatal("memory growth contents")
	}
	other := instantiate(t, m)
	i.memory[0] = 'x'
	if other.memory[0] != 'a' {
		t.Fatal("instance memory alias")
	}
	for _, addr := range []int32{-1, 65535} {
		b = single(one32, one32, []byte{0x20, 0, 0x28, 0, 0, 0x0b}, memory, nil)
		m, e = Decode(b)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = instantiate(t, m).Call("main", Int32(addr)); e == nil || !strings.Contains(e.Error(), "out of bounds") {
			t.Fatal(e)
		}
	}
	// Offset addition does not wrap at 32 bits.
	b = single(none, one32, []byte{0x41, 1, 0x28, 0, 255, 255, 255, 255, 15, 0x0b}, memory, nil)
	m, e = Decode(b)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = instantiate(t, m).Call("main"); e == nil {
		t.Fatal("wrapped address accepted")
	}
}
func TestArgumentAndExportChecks(t *testing.T) {
	b := single(one32, one32, []byte{0x20, 0, 0x0b}, nil, nil)
	m, e := Decode(b)
	if e != nil {
		t.Fatal(e)
	}
	p, _, e := m.FunctionType("main")
	if e != nil {
		t.Fatal(e)
	}
	p[0] = I64
	i := instantiate(t, m)
	for _, args := range [][]Value{nil, {Int64(1)}, {Int32(1), Int32(2)}} {
		if _, e := i.Call("main", args...); e == nil {
			t.Fatal("invalid args accepted")
		}
	}
	if _, e := i.Call("missing"); e == nil {
		t.Fatal("missing export accepted")
	}
	if v, e := i.Call("main", Value{I32, 0xffffffffffffffff}); e != nil || v[0] != Int32(-1) {
		t.Fatalf("normalization: %v %v", v, e)
	}
}
func TestRejectMalformedAndUnsupported(t *testing.T) {
	good := single(none, one32, []byte{0x41, 1, 0x0b}, nil, nil)
	cases := map[string][]byte{
		"header":           {0, 97, 115, 109, 2, 0, 0, 0},
		"oversized":        make([]byte, MaxModuleBytes+1),
		"duplicate":        append(append([]byte(nil), good...), sec(10, []byte{0})...),
		"unknown":          mod(sec(12, []byte{0})),
		"custom-name":      mod(sec(0, []byte{1, 255})),
		"imports":          mod(sec(2, []byte{1})),
		"type-index":       mod(typeSection(none, none), sec(3, []byte{1, 1})),
		"trailing-type":    mod(append(typeSection(none, none), 0)),
		"missing-code":     mod(typeSection(none, none), sec(3, []byte{1, 0})),
		"wrong-code-count": mod(typeSection(none, none), sec(3, []byte{1, 0}), sec(10, []byte{0})),
		"bad-export":       mod(sec(7, []byte{1, 1, 'x', 0, 0})),
		"duplicate-export": mod(sec(7, []byte{2, 1, 'x', 0, 0, 1, 'x', 0, 0})),
		"invalid-name":     mod(sec(7, []byte{1, 1, 255, 0, 0})),
		"memory-export":    mod(sec(7, []byte{1, 1, 'm', 2, 0})),
		"memory-max":       mod(sec(5, []byte{1, 1, 2, 1})),
		"memory-cap":       mod(sec(5, []byte{1, 0, 129, 2})),
		"memory-flags":     mod(sec(5, []byte{1, 2, 0})),
		"bad-align":        single(none, one32, []byte{0x41, 0, 0x28, 3, 0, 0x0b}, []byte{1, 0, 1}, nil),
	}
	badCode := map[string][]byte{
		"underflow": {0x6a, 0x0b}, "extra-stack": {0x41, 1, 0x41, 2, 0x0b},
		"type-mismatch": {0x42, 1, 0x0b}, "call-index": {0x10, 1, 0x0b}, "local-index": {0x20, 0, 0x0b},
		"missing-end": {0x41, 1}, "after-end": {0x41, 1, 0x0b, 0x01}, "float": {0x43, 0, 0, 0, 0, 0x0b},
		"structured-control": {0x02, 0x40, 0x0c, 5, 0x0b, 0x41, 1, 0x0b}, "no-memory": {0x3f, 0, 0x0b},
		"bad-i32-leb": {0x41, 128, 128, 128, 128, 8, 0x0b}, "long-i32-leb": {0x41, 128, 128, 128, 128, 128, 0, 0x0b},
		"bad-i64-leb": {0x42, 128, 128, 128, 128, 128, 128, 128, 128, 128, 1, 0x0b},
		"bad-select":  {0x41, 0, 0x42, 0, 0x41, 0, 0x1b, 0x0b},
	}
	for name, code := range badCode {
		cases[name] = single(none, one32, code, nil, nil)
	}
	for name, b := range cases {
		t.Run(name, func(t *testing.T) {
			if _, e := Decode(b); e == nil {
				t.Fatal("accepted invalid or unsupported module")
			}
		})
	}
	for end := 0; end < len(good); end++ {
		if _, e := Decode(good[:end]); e == nil { // header/type-only prefixes may be valid empty modules
			if end > 8 && end != len(mod(typeSection(none, one32))) {
				t.Fatalf("unexpected valid prefix %d", end)
			}
		}
	}
}
func TestLEB128(t *testing.T) {
	for _, width := range []int{32, 64} {
		for _, v := range []int64{-2147483648, -65, -64, -1, 0, 63, 64, 2147483647} {
			r := reader{data: sleb(v)}
			n, e := r.signed(width)
			want := uint64(v)
			if width == 32 {
				want = uint64(uint32(v))
			}
			if e != nil || n != want {
				t.Fatalf("%d/%d: %x %v", width, v, n, e)
			}
		}
	}
	for _, b := range [][]byte{{255, 255, 255, 255, 15}, {128, 128, 128, 128, 0}} {
		r := reader{data: b}
		if _, e := r.u32(); e != nil {
			t.Fatal(e)
		}
	}
	for _, b := range [][]byte{{128}, {255, 255, 255, 255, 16}, {128, 128, 128, 128, 128, 0}} {
		r := reader{data: b}
		if _, e := r.u32(); e == nil {
			t.Fatal("invalid unsigned LEB accepted")
		}
	}
	// Valid padded encodings (up to the type width) must be accepted.
	b := single(none, one32, []byte{0x41, 255, 255, 255, 255, 127, 0x0b}, nil, nil)
	if v := invoke(t, b); v[0] != Int32(-1) {
		t.Fatal(v)
	}
}

// Node is an independent test oracle only. Production never imports/spawns it.
func TestDifferentialNodeIntegerProfile(t *testing.T) {
	node, e := exec.LookPath("node")
	if e != nil {
		t.Skip("independent Node runtime unavailable")
	}
	type row struct {
		Binary string   `json:"binary"`
		Args   []string `json:"args"`
		Wide   []bool   `json:"wide"`
		Want   string   `json:"want"`
	}
	rows := []row{}
	for op := 0; op <= 255; op++ {
		in, out, ok := numeric(byte(op))
		if !ok {
			continue
		}
		// Float results are compared bit-exactly through a reinterpret to an
		// integer; NaN-propagating rows are skipped because IEEE NaN payload
		// propagation is implementation-defined across engines.
		isFloatOp := len(out) == 1 && (out[0] == F32 || out[0] == F64)
		results := out
		code := []byte{}
		for n := range in {
			code = append(code, 0x20, byte(n))
		}
		code = append(code, byte(op))
		if isFloatOp {
			// Compare float results bit-exactly through a reinterpret: the
			// declared function result becomes the integer width.
			if out[0] == F32 {
				code = append(code, 0xbc)
				results = []Type{I32}
			} else {
				code = append(code, 0xbd)
				results = []Type{I64}
			}
		}
		code = append(code, 0x0b)
		bin := single(in, results, code, nil, nil)
		m, e := Decode(bin)
		if e != nil {
			t.Fatal(e)
		}
		values := []int64{0, 1, -1, 31, 32, 63, 64, 127, 2147483647, -2147483648, 9223372036854775807, -9223372036854775808}
		for n, a := range values {
			for _, b := range []int64{0, 1, -1, values[(n+3)%len(values)]} {
				args := []Value{}
				r := row{Binary: base64.StdEncoding.EncodeToString(bin)}
				for idx, typ := range in {
					v := a
					if idx == 1 {
						v = b
					}
					arg := Int64(v)
					switch typ {
					case I32:
						arg = Int32(int32(v))
					case F32:
						arg = Float32(float32(v))
					case F64:
						arg = Float64(float64(v))
					}
					args = append(args, arg)
					r.Args = append(r.Args, arg.String())
					r.Wide = append(r.Wide, typ == I64)
				}
				v, e := instantiate(t, m).Call("main", args...)
				if e != nil {
					r.Want = "trap"
				} else {
					if isFloatOp {
						bits := v[0].Bits
						fv := math.Float64frombits(bits)
						if out[0] == F32 {
							fv = float64(math.Float32frombits(uint32(bits)))
						}
						if math.IsNaN(fv) {
							continue
						}
					}
					r.Want = v[0].String()
				}
				rows = append(rows, r)
			}
		}
	}
	// Include independent memory checks and validation of data segments.
	for _, code := range [][]byte{{0x41, 0, 0x28, 0, 0, 0x0b}, {0x41, 0, 0x2c, 0, 0, 0x0b}, {0x41, 0x7f, 0x28, 0, 0, 0x0b}, {0x41, 1, 0x40, 0, 0x0b}, {0x41, 3, 0x40, 0, 0x0b}} {
		bin := single(none, one32, code, []byte{1, 1, 1, 2}, []byte{1, 0, 0x41, 0, 0x0b, 4, 255, 255, 255, 255})
		m, e := Decode(bin)
		if e != nil {
			t.Fatal(e)
		}
		r := row{Binary: base64.StdEncoding.EncodeToString(bin)}
		v, e := instantiate(t, m).Call("main")
		if e != nil {
			r.Want = "trap"
		} else {
			r.Want = v[0].String()
		}
		rows = append(rows, r)
	}
	// Structured-control differential rows (block/loop/if/br_table).
	control := []struct {
		bin  []byte
		args []Value
	}{}
	control = append(control, struct {
		bin  []byte
		args []Value
	}{single(none, one32, []byte{0x02, 0x7f, 0x41, 7, 0x0b, 0x0b}, nil, nil), nil})
	loopBody := []byte{1, 1, 0x7f, 0x02, 0x40, 0x03, 0x40, 0x20, 0, 0x45, 0x0d, 1, 0x20, 1, 0x20, 0, 0x6a, 0x21, 1, 0x20, 0, 0x41, 1, 0x6b, 0x21, 0, 0x0c, 0, 0x0b, 0x0b, 0x20, 1, 0x0b}
	loopBin := mod(typeSection(one32, one32), sec(3, []byte{1, 0}), sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 0}), bodySection(loopBody))
	control = append(control, struct {
		bin  []byte
		args []Value
	}{loopBin, []Value{Int32(5)}})
	control = append(control, struct {
		bin  []byte
		args []Value
	}{single(one32, one32, []byte{0x20, 0, 0x04, 0x7f, 0x41, 10, 0x05, 0x41, 20, 0x0b, 0x0b}, nil, nil), []Value{Int32(0)}})
	control = append(control, struct {
		bin  []byte
		args []Value
	}{single(one32, one32, []byte{0x02, 0x40, 0x02, 0x40, 0x02, 0x40, 0x20, 0, 0x0e, 2, 0, 1, 2, 0x0b, 0x41, 1, 0x0f, 0x0b, 0x41, 2, 0x0f, 0x0b, 0x41, 3, 0x0b}, nil, nil), []Value{Int32(1)}})
	for _, c := range control {
		m, e := Decode(c.bin)
		if e != nil {
			t.Fatal(e)
		}
		r := row{Binary: base64.StdEncoding.EncodeToString(c.bin)}
		for _, arg := range c.args {
			r.Args = append(r.Args, arg.String())
			r.Wide = append(r.Wide, arg.Type == I64)
		}
		v, e := instantiate(t, m).Call("main", c.args...)
		if e != nil {
			r.Want = "trap"
		} else {
			r.Want = v[0].String()
		}
		rows = append(rows, r)
	}
	// Globals differential rows: initializer, mutation across calls is not
	// visible per row because each row instantiates fresh.
	{
		globals := globalSection([]byte{1, 0x7f, 1, 0x41, 10, 0x0b})
		mainBody := bodySection([]byte{0, 0x23, 0, 0x41, 5, 0x6a, 0x0b})
		bin := mod(typeSection(none, one32), sec(3, []byte{1, 0}), globals,
			sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 0}), mainBody)
		m, e := Decode(bin)
		if e != nil {
			t.Fatal(e)
		}
		r := row{Binary: base64.StdEncoding.EncodeToString(bin)}
		v, e := instantiate(t, m).Call("main")
		if e != nil {
			r.Want = "trap"
		} else {
			r.Want = v[0].String()
		}
		rows = append(rows, r)
	}
	// call_indirect differential rows: dispatch, null entry, type mismatch.
	{
		body0 := []byte{0, 0x20, 0, 0x41, 2, 0x6c, 0x0b}
		body1 := []byte{0, 0x20, 0, 0x41, 3, 0x6c, 0x0b}
		mainBody := []byte{0, 0x20, 1, 0x20, 0, 0x11, 0, 0, 0x0b}
		bin := mod(
			sec(1, []byte{2, 0x60, 1, 0x7f, 1, 0x7f, 0x60, 2, 0x7f, 0x7f, 1, 0x7f}),
			sec(3, []byte{3, 0, 0, 1}),
			tableSection(4, false, 0),
			sec(7, []byte{
				3,
				4, 'm', 'a', 'i', 'n', 0, 2,
				1, 'a', 0, 0,
				1, 'b', 0, 1,
			}),
			elemSection(0, 0, 1),
			multiCode(body0, body1, mainBody),
		)
		mismatch := mod(
			sec(1, []byte{2, 0x60, 1, 0x7f, 1, 0x7f, 0x60, 1, 0x7e, 1, 0x7e}),
			sec(3, []byte{3, 0, 1, 0}),
			tableSection(2, false, 0),
			sec(7, []byte{
				3,
				4, 'm', 'a', 'i', 'n', 0, 2,
				1, 'a', 0, 0,
				1, 'b', 0, 1,
			}),
			elemSection(0, 0, 1),
			multiCode(body0, []byte{0, 0x20, 0, 0x0b}, []byte{0, 0x41, 1, 0x41, 1, 0x11, 0, 0, 0x0b}),
		)
		fixtures := []struct {
			binary []byte
			args   []Value
			want   string
		}{
			{bin, []Value{Int32(0), Int32(10)}, "20"},
			{bin, []Value{Int32(1), Int32(10)}, "30"},
			{bin, []Value{Int32(2), Int32(10)}, "trap"},
			{mismatch, []Value{Int32(1)}, "trap"},
		}
		for _, fx := range fixtures {
			m, e := Decode(fx.binary)
			if e != nil {
				t.Fatal(e)
			}
			r := row{Binary: base64.StdEncoding.EncodeToString(fx.binary)}
			for _, arg := range fx.args {
				r.Args = append(r.Args, arg.String())
				r.Wide = append(r.Wide, arg.Type == I64)
			}
			r.Want = fx.want
			v, e := instantiate(t, m).Call("main", fx.args...)
			got := "trap"
			if e == nil {
				got = v[0].String()
			}
			if got != fx.want {
				t.Fatalf("call_indirect differential fixture: got %s want %s", got, fx.want)
			}
			rows = append(rows, r)
		}
	}
	data, _ := json.Marshal(rows)
	script := `const rows=JSON.parse(require('fs').readFileSync(0,'utf8'));const cache=new Map();let n=0;for(const r of rows){const bytes=Buffer.from(r.binary,'base64');if(!WebAssembly.validate(bytes))throw Error('independent validation rejected case '+n);let m=cache.get(r.binary);if(!m){m=new WebAssembly.Module(bytes);cache.set(r.binary,m)}const i=new WebAssembly.Instance(m);let got;try{got=String(i.exports.main(...(r.args||[]).map((v,j)=>r.wide[j]?BigInt(v):Number(v))))}catch(e){if(!(e instanceof WebAssembly.RuntimeError))throw e;got='trap'}if(got!==r.want)throw Error('case '+n+': '+got+' != '+r.want);n++}console.log(n+' cases passed');`
	cmd := exec.Command(node, "-e", script)
	cmd.Stdin = bytes.NewReader(data)
	output, e := cmd.CombinedOutput()
	if e != nil {
		t.Fatalf("independent differential: %s: %v", output, e)
	}
	t.Log(strings.TrimSpace(string(output)))
}

func FuzzDecode(f *testing.F) {
	f.Add(single(none, one32, []byte{0x41, 1, 0x0b}, nil, nil))
	f.Add(single(one64, one64, []byte{0x20, 0, 0x0b}, nil, nil))
	f.Add([]byte("not wasm"))
	f.Fuzz(func(t *testing.T, b []byte) {
		m, e := Decode(b)
		if e != nil {
			return
		}
		if m.min > 1 {
			return
		}
		for name, exp := range m.exports {
			if exp.kind != 0 {
				continue
			}
			p, _, e := m.FunctionType(name)
			if e != nil {
				t.Fatal(e)
			}
			args := make([]Value, len(p))
			for n, typ := range p {
				args[n] = Value{Type: typ}
			}
			instance, e := m.Instantiate()
			if e != nil {
				return
			}
			_, _ = instance.CallWithFuel(name, 32, args...)
			break
		}
	})
}

func ExampleDecode() {
	// (module (func (export "main") (result i32) i32.const 42))
	binary := []byte{0, 97, 115, 109, 1, 0, 0, 0, 1, 5, 1, 96, 0, 1, 127, 3, 2, 1, 0, 7, 8, 1, 4, 109, 97, 105, 110, 0, 0, 10, 6, 1, 4, 0, 65, 42, 11}
	m, err := Decode(binary)
	if err != nil {
		panic(err)
	}
	instance, err := m.Instantiate()
	if err != nil {
		panic(err)
	}
	result, err := instance.Call("main")
	if err != nil {
		panic(err)
	}
	fmt.Println(result[0])
	// Output: 42
}

func TestResourceLimits(t *testing.T) {
	cases := map[string][]byte{}
	cases["types"] = mod(sec(1, uleb(maxItems+1)))
	cases["locals"] = mod(typeSection(none, none), sec(3, []byte{1, 0}), bodySection(append(append([]byte{1}, uleb(maxLocals+1)...), 0x7f, 0x0b)))
	code := []byte{}
	for n := 0; n <= maxStack; n++ {
		code = append(code, 0x41, 0)
	}
	code = append(code, 0x0b)
	cases["stack"] = single(none, none, code, nil, nil)
	code = bytes.Repeat([]byte{1}, maxInstructions)
	code = append(code, 0x0b)
	cases["instructions"] = single(none, none, code, nil, nil)
	for name, bin := range cases {
		t.Run(name, func(t *testing.T) {
			if _, e := Decode(bin); e == nil {
				t.Fatal("resource limit not enforced")
			}
		})
	}
}

func TestConstantExtremesAndOwnership(t *testing.T) {
	for _, n := range []int64{-9223372036854775808, 9223372036854775807, -2147483648, 2147483647} {
		code := append([]byte{0x42}, sleb(n)...)
		code = append(code, 0x0b)
		bin := single(none, one64, code, nil, nil)
		if v := invoke(t, bin); v[0] != Int64(n) {
			t.Fatal(v)
		}
	}
	bin := single(none, one32, []byte{0x41, 0, 0x2d, 0, 0, 0x0b}, []byte{1, 0, 1}, []byte{1, 0, 0x41, 0, 0x0b, 1, 7})
	m, e := Decode(bin)
	if e != nil {
		t.Fatal(e)
	}
	for n := range bin {
		bin[n] = 0
	}
	if v, e := instantiate(t, m).Call("main"); e != nil || v[0] != Int32(7) {
		t.Fatalf("module aliases input: %v %v", v, e)
	}
}

func TestDataInstantiationTrap(t *testing.T) {
	// Valid binary/type structure, but a segment cannot fit zero-page memory.
	bin := single(none, none, []byte{0x0b}, []byte{1, 0, 0}, []byte{1, 0, 0x41, 0, 0x0b, 1, 1})
	m, e := Decode(bin)
	if e != nil {
		t.Fatalf("instantiation failure reported as validation failure: %v", e)
	}
	if i, e := m.Instantiate(); e == nil || i != nil || !strings.Contains(e.Error(), "instantiation") {
		t.Fatalf("instance=%v error=%v", i, e)
	}
	node, e := exec.LookPath("node")
	if e != nil {
		t.Skip("independent Node runtime unavailable")
	}
	script := `const b=Buffer.from(process.argv[1],'base64');if(!WebAssembly.validate(b))throw Error('not valid');try{new WebAssembly.Instance(new WebAssembly.Module(b));throw Error('did not trap')}catch(e){if(!(e instanceof WebAssembly.RuntimeError))throw e}`
	if out, e := exec.Command(node, "-e", script, base64.StdEncoding.EncodeToString(bin)).CombinedOutput(); e != nil {
		t.Fatalf("independent instantiation: %s %v", out, e)
	}
}

func TestUnusedFunctionStillValidated(t *testing.T) {
	code := []byte{2, 2, 0, 0x0b, 3, 0, 0x1a, 0x0b}
	bin := mod(typeSection(none, none), sec(3, []byte{2, 0, 0}), sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 0}), sec(10, code))
	if _, e := Decode(bin); e == nil || !strings.Contains(e.Error(), "function 1") {
		t.Fatalf("unused invalid function accepted: %v", e)
	}
}

func TestStructuredControl(t *testing.T) {
	// (block (result i32) (i32.const 7))
	b := single(none, one32, []byte{0x02, 0x7f, 0x41, 7, 0x0b, 0x0b}, nil, nil)
	if v := invoke(t, b); v[0] != Int32(7) {
		t.Fatal(v)
	}
	// Sum 1..n with block/loop/br_if/br. One i32 local (index 1) is the accumulator.
	body := []byte{1, 1, 0x7f,
		0x02, 0x40, 0x03, 0x40,
		0x20, 0, 0x45, 0x0d, 1,
		0x20, 1, 0x20, 0, 0x6a, 0x21, 1,
		0x20, 0, 0x41, 1, 0x6b, 0x21, 0,
		0x0c, 0, 0x0b, 0x0b, 0x20, 1, 0x0b}
	bin := mod(typeSection(one32, one32), sec(3, []byte{1, 0}), sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 0}), bodySection(body))
	if v := invoke(t, bin, Int32(5)); v[0] != Int32(15) {
		t.Fatal(v)
	}
	if v := invoke(t, bin, Int32(0)); v[0] != Int32(0) {
		t.Fatal(v)
	}
	// if/else with a result.
	b = single(one32, one32, []byte{0x20, 0, 0x04, 0x7f, 0x41, 10, 0x05, 0x41, 20, 0x0b, 0x0b}, nil, nil)
	if v := invoke(t, b, Int32(1)); v[0] != Int32(10) {
		t.Fatal(v)
	}
	if v := invoke(t, b, Int32(0)); v[0] != Int32(20) {
		t.Fatal(v)
	}
	// br_table over three nested blocks.
	code := []byte{0x02, 0x40, 0x02, 0x40, 0x02, 0x40, 0x20, 0, 0x0e, 2, 0, 1, 2,
		0x0b, 0x41, 1, 0x0f, 0x0b, 0x41, 2, 0x0f, 0x0b, 0x41, 3, 0x0b}
	b = single(one32, one32, code, nil, nil)
	for in, want := range map[int32]int32{0: 1, 1: 2, 2: 3, 99: 3} {
		if v := invoke(t, b, Int32(in)); v[0] != Int32(want) {
			t.Fatalf("br_table %d: %v", in, v)
		}
	}
	// Branching to the implicit function label returns the function result.
	b = single(none, one32, []byte{0x41, 9, 0x0c, 0, 0x00, 0x0b}, nil, nil)
	if v := invoke(t, b); v[0] != Int32(9) {
		t.Fatal(v)
	}
}

func TestStructuredControlRejects(t *testing.T) {
	cases := map[string][]byte{
		"branch depth":         single(none, none, []byte{0x0c, 1, 0x0b}, nil, nil),
		"if result no else":    single(none, one32, []byte{0x41, 1, 0x04, 0x7f, 0x41, 2, 0x0b, 0x0b}, nil, nil),
		"else without if":      single(none, none, []byte{0x05, 0x0b}, nil, nil),
		"block result missing": single(none, one32, []byte{0x02, 0x7f, 0x0b, 0x0b}, nil, nil),
		"extra at end":         single(none, none, []byte{0x02, 0x40, 0x41, 1, 0x0b, 0x0b}, nil, nil),
		"bad block type":       single(none, none, []byte{0x02, 0x00, 0x0b, 0x0b}, nil, nil),
	}
	for name, bin := range cases {
		t.Run(name, func(t *testing.T) {
			if _, e := Decode(bin); e == nil {
				t.Fatal("invalid structured control accepted")
			}
		})
	}
}

func globalSection(entries []byte) []byte { return sec(6, entries) }

func TestGlobals(t *testing.T) {
	// (global $g (mut i32) (i32.const 10)) (global $h i64 (i64.const 7))
	globals := globalSection([]byte{
		2, 0x7f, 1, 0x41, 10, 0x0b, // mutable i32 = 10
		0x7e, 0, 0x42, 7, 0x0b, // immutable i64 = 7
	})
	// main: (result i32) global.get 0; i32.const 5; i32.add
	main := bodySection([]byte{0, 0x23, 0, 0x41, 5, 0x6a, 0x0b})
	// setter: (result i32) i32.const 42; global.set 0; global.get 0
	setter := bodySection([]byte{0, 0x41, 42, 0x24, 0, 0x23, 0, 0x0b})
	// widen: (result i64) i64.extend_i32_u (global.get 0)
	widen := bodySection([]byte{0, 0x23, 0, 0xa7, 0x0b})
	mainBody := []byte{0, 0x23, 0, 0x41, 5, 0x6a, 0x0b}
	setterBody := []byte{0, 0x41, 42, 0x24, 0, 0x23, 0, 0x0b}
	widenBody := []byte{0, 0x23, 0, 0xad, 0x0b}
	codeBody := []byte{3}
	codeBody = append(codeBody, uleb(uint32(len(mainBody)))...)
	codeBody = append(codeBody, mainBody...)
	codeBody = append(codeBody, uleb(uint32(len(setterBody)))...)
	codeBody = append(codeBody, setterBody...)
	codeBody = append(codeBody, uleb(uint32(len(widenBody)))...)
	codeBody = append(codeBody, widenBody...)
	code := sec(10, codeBody)
	bin := mod(sec(1, []byte{2, 0x60, 0, 1, 0x7f, 0x60, 0, 1, 0x7e}), sec(3, []byte{3, 0, 0, 1}),
		globals, sec(7, []byte{
			3,
			4, 'm', 'a', 'i', 'n', 0, 0,
			6, 's', 'e', 't', 't', 'e', 'r', 0, 1,
			5, 'w', 'i', 'd', 'e', 'n', 0, 2,
		}), code)
	_ = main
	_ = setter
	_ = widen
	if v := invoke(t, bin); v[0] != Int32(15) {
		t.Fatal(v)
	}
	m, err := Decode(bin)
	if err != nil {
		t.Fatal(err)
	}
	inst := instantiate(t, m)
	out, err := inst.Call("setter")
	if err != nil || out[0] != Int32(42) {
		t.Fatalf("setter: %v %v", out, err)
	}
	// mutation persists on the same instance
	out, err = inst.Call("main")
	if err != nil || out[0] != Int32(47) {
		t.Fatalf("after set: %v %v", out, err)
	}
	// but fresh instances start at the initializer
	out, err = instantiate(t, m).Call("main")
	if err != nil || out[0] != Int32(15) {
		t.Fatalf("fresh: %v %v", out, err)
	}
	if v := invoke(t, bin); v[0] != Int32(15) {
		t.Fatal(v)
	}
	out, err = inst.Call("widen")
	if err != nil || out[0] != Int64(42) {
		t.Fatalf("widen: %v %v", out, err)
	}
}

func TestGlobalsReject(t *testing.T) {
	globals := globalSection([]byte{
		2, 0x7f, 1, 0x41, 10, 0x0b, // mutable i32 = 10
		0x7e, 0, 0x42, 7, 0x0b, // immutable i64 = 7
	})
	setter := bodySection([]byte{0, 0x41, 42, 0x24, 0, 0x23, 0, 0x0b})
	cases := map[string][]byte{
		"immutable set": mod(typeSection(none, one32), sec(3, []byte{1, 0}),
			globalSection([]byte{0x7f, 0, 0x41, 10, 0x0b}), sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 0}), setter),
		"index oob":      single(none, one32, []byte{0x23, 3, 0x0b}, nil, nil),
		"set index oob":  single(none, none, []byte{0x41, 1, 0x24, 5, 0x0b}, nil, nil),
		"init mismatch":  mod(globalSection([]byte{0x7f, 0, 0x42, 7, 0x0b})),
		"init nonconst":  mod(globalSection([]byte{0x7f, 0, 0x23, 0, 0x0b})),
		"init no end":    mod(globalSection([]byte{0x7f, 0, 0x41, 9})),
		"init float":     mod(globalSection([]byte{0x7d, 0, 0x41, 9, 0x0b})),
		"bad mutability": mod(globalSection([]byte{0x7f, 2, 0x41, 9, 0x0b})),
	}
	for name, bin := range cases {
		t.Run(name, func(t *testing.T) {
			if _, e := Decode(bin); e == nil {
				t.Fatal("invalid globals accepted")
			}
		})
	}
	_ = globals
}

func tableSection(min uint32, withMax bool, max uint32) []byte {
	b := []byte{1, 0x70, 0}
	b = append(b, uleb(min)...)
	if withMax {
		b = append(b, uleb(max)...)
	}
	return sec(4, b)
}

func elemSection(offset int32, funcIdx ...uint32) []byte {
	b := []byte{1, 0, 0x41}
	b = append(b, sleb(int64(offset))...)
	b = append(b, 0x0b, byte(len(funcIdx)))
	for _, f := range funcIdx {
		b = append(b, uleb(f)...)
	}
	return sec(9, b)
}

func multiCode(bodies ...[]byte) []byte {
	out := []byte{byte(len(bodies))}
	for _, body := range bodies {
		out = append(out, uleb(uint32(len(body)))...)
		out = append(out, body...)
	}
	return sec(10, out)
}

func TestCallIndirect(t *testing.T) {
	// func0: (i32)->i32 doubles; func1: (i32)->i32 triples.
	// main(selector, arg): table[selector](arg).
	// type0 = (i32)->i32 shared by both table funcs and call_indirect.
	body0 := []byte{0, 0x20, 0, 0x41, 2, 0x6c, 0x0b}          // arg * 2
	body1 := []byte{0, 0x20, 0, 0x41, 3, 0x6c, 0x0b}          // arg * 3
	mainBody := []byte{0, 0x20, 1, 0x20, 0, 0x11, 0, 0, 0x0b} // arg, selector; call_indirect type0
	bin := mod(
		sec(1, []byte{2, 0x60, 1, 0x7f, 1, 0x7f, 0x60, 2, 0x7f, 0x7f, 1, 0x7f}), // type0 (i32)->i32, type1 (i32,i32)->i32
		sec(3, []byte{3, 0, 0, 1}),
		tableSection(4, false, 0),
		sec(7, []byte{
			3,
			4, 'm', 'a', 'i', 'n', 0, 2,
			1, 'a', 0, 0,
			1, 'b', 0, 1,
		}),
		elemSection(0, 0, 1),
		multiCode(body0, body1, mainBody),
	)
	if v := invoke(t, bin, Int32(0), Int32(10)); v[0] != Int32(20) {
		t.Fatalf("dispatch to func0: %v", v)
	}
	if v := invoke(t, bin, Int32(1), Int32(10)); v[0] != Int32(30) {
		t.Fatalf("dispatch to func1: %v", v)
	}

	// Runtime traps: null entries and out-of-range indices.
	if _, err := instanceCall(t, bin, Int32(2), Int32(10)); err == nil || !strings.Contains(err.Error(), "undefined element") {
		t.Fatalf("expected null element trap, got %v", err)
	}
	if _, err := instanceCall(t, bin, Int32(4), Int32(10)); err == nil || !strings.Contains(err.Error(), "undefined element") {
		t.Fatalf("expected OOB element trap, got %v", err)
	}

	// Signature mismatch: a third function with type (i64)->i64 sits in the
	// table; calling it through type0's call_indirect traps.
	//   type0 (i32)->i32, type1 (i64)->i64
	//   func0 (type0), func1 (type1); table [func0, func1]
	//   main: call_indirect type0 on table[selector]
	mismatchMain := []byte{0, 0x41, 1, 0x41, 1, 0x11, 0, 0, 0x0b} // i32.const 1 (arg), i32.const 1 (index), call_indirect type0
	mismatch := mod(
		sec(1, []byte{2, 0x60, 1, 0x7f, 1, 0x7f, 0x60, 1, 0x7e, 1, 0x7e}),
		sec(3, []byte{3, 0, 1, 0}),
		tableSection(2, false, 0),
		sec(7, []byte{
			3,
			4, 'm', 'a', 'i', 'n', 0, 2,
			1, 'a', 0, 0,
			1, 'b', 0, 1,
		}),
		elemSection(0, 0, 1),
		multiCode(body0, []byte{0, 0x20, 0, 0x0b}, mismatchMain),
	)
	m, err := Decode(mismatch)
	if err != nil {
		t.Fatal(err)
	}
	_, err = instantiate(t, m).Call("main", Int32(1))
	if err == nil || !strings.Contains(err.Error(), "type mismatch") {
		t.Fatalf("expected indirect type mismatch trap, got %v", err)
	}

	// Element segment out of bounds traps at instantiation, not validation.
	oob := mod(
		typeSection(one32, one32),
		sec(3, []byte{2, 0, 0}),
		tableSection(2, false, 0),
		sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 0}),
		elemSection(2, 0),
		multiCode(body0, body0),
	)
	if _, err := Decode(oob); err != nil {
		t.Fatalf("element OOB must fail at instantiation: %v", err)
	}
	if om, oerr := Decode(oob); oerr == nil {
		if _, err := om.Instantiate(); err == nil || !strings.Contains(err.Error(), "element segment out of bounds") {
			t.Fatalf("expected element instantiation trap, got %v", err)
		}
	}
}

func instanceCall(t *testing.T, bin []byte, args ...Value) ([]Value, error) {
	t.Helper()
	m, err := Decode(bin)
	if err != nil {
		t.Fatal(err)
	}
	return instantiate(t, m).Call("main", args...)
}

func TestCallIndirectReject(t *testing.T) {
	body0 := []byte{0, 0x0b}
	mainBody := []byte{0, 0x11, 0, 0, 0x0b}
	cases := map[string][]byte{
		"no table": mod(typeSection(none, none), sec(3, []byte{1, 0}),
			sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 0}), multiCode(mainBody)),
		"reserved byte": mod(typeSection(none, none), sec(3, []byte{1, 0}),
			tableSection(1, false, 0), sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 0}),
			multiCode([]byte{0, 0x11, 0, 1, 0x0b})),
		"type oob": mod(typeSection(none, none), sec(3, []byte{1, 0}),
			tableSection(1, false, 0), sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 0}),
			multiCode([]byte{0, 0x41, 0, 0x11, 9, 0, 0x0b})),
		"elem func oob": mod(typeSection(none, none), sec(3, []byte{2, 0, 0}),
			tableSection(1, false, 0), elemSection(0, 5), multiCode(body0, body0)),
		"elem kind": mod(typeSection(none, none), sec(3, []byte{1, 0}),
			tableSection(1, false, 0), sec(9, []byte{1, 1, 1, 0}), multiCode(body0)),
		"elem offset loop": mod(typeSection(none, none), sec(3, []byte{1, 0}),
			tableSection(1, false, 0), sec(9, []byte{1, 0, 0x23, 0, 0x0b, 1, 0}), multiCode(body0)),
		"elem float offset": mod(typeSection(none, none), sec(3, []byte{1, 0}),
			tableSection(1, false, 0), sec(9, []byte{1, 0, 0x43, 0, 0, 0, 0, 0x0b, 1, 0}), multiCode(body0)),
		"table elem type": mod(sec(4, []byte{1, 0x6f, 0, 1})),
		"table max small": mod(sec(4, []byte{1, 0x70, 0, 5, 2})),
		"table flags":     mod(sec(4, []byte{1, 0x70, 2, 1})),
	}
	for name, bin := range cases {
		t.Run(name, func(t *testing.T) {
			if _, e := Decode(bin); e == nil {
				t.Fatal("invalid table/element module accepted")
			}
		})
	}
}

func TestFloatOps(t *testing.T) {
	// f64.const 2.5 demoted to f32 and reinterpreted bit-exactly.
	code := []byte{0x44, 0, 0, 0, 0, 0, 0, 4, 0x40, 0xb6, 0xbc, 0x0b}
	// f32(2.5) bits 0x40200000 = 1075838976
	b := single(none, one32, code, nil, nil)
	if v := invoke(t, b); v[0] != Int32(1075838976) {
		t.Fatalf("demote/reinterpret: %v", v)
	}

	// min(+0,-0) is -0 (bit 0x80000000) via f32.min + reinterpret.
	code = []byte{0x43, 0, 0, 0, 0, 0x43, 0, 0, 0, 0x80, 0x96, 0xbc, 0x0b}
	b = single(none, one32, code, nil, nil)
	if v := invoke(t, b); v[0] != Int32(-2147483648) {
		t.Fatalf("min +0/-0: %v", v)
	}
	// max(-0,+0) is +0.
	code = []byte{0x43, 0, 0, 0, 0x80, 0x43, 0, 0, 0, 0, 0x97, 0xbc, 0x0b}
	b = single(none, one32, code, nil, nil)
	if v := invoke(t, b); v[0] != Int32(0) {
		t.Fatalf("max -0/+0: %v", v)
	}

	// NaN handling: 0/0 -> NaN; NaN input to trunc traps.
	code = []byte{0x43, 0, 0, 0, 0, 0x43, 0, 0, 0, 0, 0x95, 0xbc, 0x0b}
	b = single(none, one32, code, nil, nil)
	v := invoke(t, b)
	// NaN payload/sign is implementation-defined; accept canonical ±NaN and
	// the arithmetic NaN, but require *a* canonical quiet NaN.
	switch uint32(v[0].Bits) {
	case 0x7fc00000, 0xffc00000, 0x7fa00000, 0xffa00000:
	default:
		t.Fatalf("0/0 NaN bits: %v", v)
	}
	code = []byte{0x43, 0, 0, 0xC0, 0x7f, 0xa8, 0x0b}
	b = single(none, one32, code, nil, nil)
	m, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := instantiate(t, m).Call("main"); err == nil || !strings.Contains(err.Error(), "invalid conversion") {
		t.Fatalf("NaN trunc: %v", err)
	}

	// trunc overflow: f32.const 2147483648.0 -> i32.trunc_f32_s traps.
	code = []byte{0x43, 0, 0, 0, 0x4F, 0xa8, 0x0b}
	b = single(none, one32, code, nil, nil)
	m, err = Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := instantiate(t, m).Call("main"); err == nil || !strings.Contains(err.Error(), "overflow") {
		t.Fatalf("trunc overflow: %v", err)
	}

	// f32 block result via type immediate -3.
	b = single(none, []Type{F32}, []byte{0x02, 0x7d, 0x43, 0, 0, 0xC0, 0x3F, 0x0b, 0x0b}, nil, nil)
	if v := invoke(t, b); v[0].Type != F32 || v[0].Bits != 0x3FC00000 {
		t.Fatalf("f32 block result: %v", v)
	}

	// f32 global with i32.reinterpret readback.
	globals := globalSection([]byte{1, 0x7d, 0, 0x43, 0, 0, 0xC0, 0x3f, 0x0b})
	mainBody := bodySection([]byte{0, 0x23, 0, 0xbc, 0x0b})
	bin := mod(typeSection(none, one32), sec(3, []byte{1, 0}), globals,
		sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 0}), mainBody)
	if v := invoke(t, bin); v[0] != Int32(0x3FC00000) {
		t.Fatalf("f32 global: %v", v)
	}

	// f32 load/store roundtrip through memory.
	code = []byte{0, 0x41, 0, 0x23, 0, 0x38, 2, 0, 0x41, 0, 0x2a, 2, 0, 0xbc, 0x0b}
	bin = mod(typeSection(none, one32), sec(3, []byte{1, 0}),
		sec(5, []byte{1, 0, 1}), globals,
		sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 0}), bodySection(code))
	if v := invoke(t, bin); v[0] != Int32(0x3FC00000) {
		t.Fatalf("f32 load/store: %v", v)
	}
}

// importSection builds a function-import section; entries are (module, name, typeidx).
func importSection(entries ...[]byte) []byte {
	b := []byte{byte(len(entries))}
	for _, e := range entries {
		b = append(b, e...)
	}
	return sec(2, b)
}

func importEntry(module, name string, typeIdx uint32) []byte {
	out := []byte{byte(len(module))}
	out = append(out, module...)
	out = append(out, byte(len(name)))
	out = append(out, name...)
	out = append(out, 0)
	out = append(out, uleb(typeIdx)...)
	return out
}

func TestHostImports(t *testing.T) {
	// (import "host" "inc" (func $inc (param i32) (result i32)))
	// (func (export "main") (param i32) (result i32) local.get 0; call $inc)
	// imports occupy index 0; defined func is index 1.
	mainBody := []byte{0, 0x20, 0, 0x10, 0, 0x0b}
	bin := mod(
		typeSection(one32, one32),
		importSection(importEntry("host", "inc", 0)),
		sec(3, []byte{1, 0}),
		sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 1}),
		bodySection(mainBody),
	)
	m, err := Decode(bin)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Imports()) != 1 || m.Imports()[0].Module != "host" || m.Imports()[0].Name != "inc" {
		t.Fatalf("unexpected imports: %v", m.Imports())
	}
	if _, err := m.Instantiate(); err == nil || !strings.Contains(err.Error(), "missing host function") {
		t.Fatalf("expected missing host function error, got %v", err)
	}
	inst, err := m.InstantiateWithHost(map[string]HostFunc{
		"host.inc": func(args []uint64) ([]uint64, error) {
			return []uint64{uint64(uint32(args[0]) + 1)}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	out, err := inst.Call("main", Int32(41))
	if err != nil || out[0] != Int32(42) {
		t.Fatalf("host import call: %v %v", out, err)
	}

	// Host errors surface as traps.
	inst2, err := m.InstantiateWithHost(map[string]HostFunc{
		"host.inc": func(args []uint64) ([]uint64, error) {
			return nil, errors.New("host refused")
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = inst2.Call("main", Int32(1))
	if err == nil || !strings.Contains(err.Error(), "host refused") {
		t.Fatalf("expected host error trap, got %v", err)
	}

	// Imported functions can sit in the table and be called indirectly.
	//   type0 (i32)->i32 (import + table func), type1 (i32,i32)->i32 (main).
	//   main(selector, arg): call_indirect table[selector] on arg.
	selectorMain := []byte{0, 0x20, 1, 0x20, 0, 0x11, 0, 0, 0x0b}
	bin2 := mod(
		sec(1, []byte{2, 0x60, 1, 0x7f, 1, 0x7f, 0x60, 2, 0x7f, 0x7f, 1, 0x7f}),
		importSection(importEntry("host", "inc", 0)),
		sec(3, []byte{2, 0, 1}), // defined: helper (type0), main (type1)
		tableSection(2, false, 0),
		sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 2}), // absolute index: 1 import + 1 = defined main
		elemSection(0, 0, 1),                           // table[0]=import, table[1]=defined func
		multiCode(
			[]byte{0, 0x20, 0, 0x41, 0x0a, 0x6a, 0x0b}, // defined: arg + 10
			selectorMain,
		),
	)
	m2, err := Decode(bin2)
	if err != nil {
		t.Fatal(err)
	}
	inst3, err := m2.InstantiateWithHost(map[string]HostFunc{
		"host.inc": func(args []uint64) ([]uint64, error) {
			return []uint64{args[0] + 100}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out, err := inst3.Call("main", Int32(0), Int32(1)); err != nil || out[0] != Int32(101) {
		t.Fatalf("indirect host call: %v %v", out, err)
	}
	if out, err := inst3.Call("main", Int32(1), Int32(1)); err != nil || out[0] != Int32(11) {
		t.Fatalf("indirect defined call: %v %v", out, err)
	}

	// Validation rejects unknown import kinds and bad type indices.
	if _, err := Decode(mod(sec(2, []byte{1, 4, 'e', 'n', 'v', 1, 'm', 1, 1}))); err == nil {
		t.Fatal("memory import accepted")
	}
	if _, err := Decode(mod(
		importSection(importEntry("host", "x", 9)),
	)); err == nil {
		t.Fatal("bad import type index accepted")
	}

	// Imported function indices work in direct calls from other functions and
	// in element segments pointing at imports (covered above), and exported
	// functions can be imports themselves.
	exportedImport := mod(
		typeSection(one32, one32),
		importSection(importEntry("host", "inc", 0)),
		sec(7, []byte{1, 2, 'f', 'n', 0, 0}),
	)
	if m3, err := Decode(exportedImport); err != nil || m3 == nil {
		t.Fatalf("exported import: %v", err)
	}
}

func TestHostImportsNodeDifferential(t *testing.T) {
	node, e := exec.LookPath("node")
	if e != nil {
		t.Skip("independent Node runtime unavailable")
	}
	mainBody := []byte{0, 0x20, 0, 0x10, 0, 0x0b}
	bin := mod(
		typeSection(one32, one32),
		importSection(importEntry("host", "inc", 0)),
		sec(3, []byte{1, 0}),
		sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 1}),
		bodySection(mainBody),
	)
	data, _ := json.Marshal([]map[string]any{{
		"binary": base64.StdEncoding.EncodeToString(bin),
		"args":   []string{"41"},
		"wide":   []bool{false},
	}})
	script := `const rows=JSON.parse(require('fs').readFileSync(0,'utf8'));let n=0;for(const r of rows){const bytes=Buffer.from(r.binary,'base64');const m=new WebAssembly.Module(bytes);const i=new WebAssembly.Instance(m,{host:{inc:(x)=>x+1}});const got=String(i.exports.main(...(r.args||[]).map((v,j)=>r.wide[j]?BigInt(v):Number(v))));if(got!=='42')throw Error('case '+n+': '+got);n++}console.log(n+' import cases passed');`
	cmd := exec.Command(node, "-e", script)
	cmd.Stdin = bytes.NewReader(data)
	output, e := cmd.CombinedOutput()
	if e != nil {
		t.Fatalf("independent import differential: %s: %v", output, e)
	}
	t.Log(strings.TrimSpace(string(output)))
}
