package wasm

import (
	"fmt"
	"math"
	"math/bits"
)

// Instance owns mutable linear memory. Like most VM instances, it must not be
// called concurrently. Separate instances of the same Module are independent.
type Instance struct {
	module  *Module
	memory  []byte
	globals []uint64
	// table holds function indices; -1 marks an unset (null) funcref entry.
	table []int64
	// hosts holds one resolved host callable per function import, in import
	// order. Entries are never nil after a successful instantiation.
	hosts []HostFunc
}

// HostFunc is a Magnolia-registered host implementation of a Wasm function
// import. Arguments and results are raw value bits; the declared signature is
// available from Module.Imports so embedders can encode/decode correctly.
type HostFunc func(args []uint64) ([]uint64, error)

func (m *Module) Instantiate() (*Instance, error) {
	return m.InstantiateWithHost(nil)
}

// InstantiateWithHost binds every function import to the host callable named
// "module.name" in the given map (nil is allowed only for import-free
// modules). Host calls share the caller's fuel budget via the instruction
// that invoked them; the callable itself is unbounded — embedders must bound
// their own host work.
func (m *Module) InstantiateWithHost(hosts map[string]HostFunc) (*Instance, error) {
	i := &Instance{module: m, globals: make([]uint64, len(m.globals))}
	if len(m.imports) > 0 {
		i.hosts = make([]HostFunc, len(m.imports))
		for idx, imp := range m.imports {
			key := imp.module + "." + imp.name
			fn, ok := hosts[key]
			if !ok {
				return nil, fmt.Errorf("wasm: missing host function %q", key)
			}
			i.hosts[idx] = fn
		}
	}
	for gi, g := range m.globals {
		i.globals[gi] = g.init
	}
	if m.table {
		i.table = make([]int64, m.tmin)
		for ti := range i.table {
			i.table[ti] = -1
		}
		for _, seg := range m.elems {
			if uint64(seg.offset)+uint64(len(seg.funcs)) > uint64(len(i.table)) {
				return nil, fmt.Errorf("wasm trap: element segment out of bounds at instantiation")
			}
			for fi, fidx := range seg.funcs {
				i.table[int(seg.offset)+fi] = int64(fidx)
			}
		}
	}
	if m.memory {
		i.memory = make([]byte, int(m.min)*pageSize)
	}
	for _, s := range m.data {
		if uint64(s.offset)+uint64(len(s.bytes)) > uint64(len(i.memory)) {
			return nil, fmt.Errorf("wasm trap: data segment out of bounds at instantiation")
		}
		copy(i.memory[int(s.offset):], s.bytes)
	}
	if m.hasStart {
		fuel := DefaultFuel
		if uint64(m.startFn) < uint64(len(m.imports)) {
			if _, err := i.hosts[m.startFn](nil); err != nil {
				return nil, fmt.Errorf("wasm: start function: host: %w", err)
			}
		} else {
			if _, err := i.execute(m.startFn-uint32(len(m.imports)), []uint64{}, &fuel, 0); err != nil {
				return nil, fmt.Errorf("wasm: start function: %w", err)
			}
		}
	}
	return i, nil
}

// GlobalRead returns the type, mutability and raw bits of an exported global.
func (i *Instance) GlobalRead(name string) (Type, bool, uint64, error) {
	e, ok := i.module.exports[name]
	if !ok || e.kind != 3 {
		return 0, false, 0, fmt.Errorf("wasm: no exported global %q", name)
	}
	g := i.module.globals[e.index]
	return g.typ, g.mut, i.globals[e.index], nil
}

// GlobalWrite mutates an exported mutable global with raw bits.
func (i *Instance) GlobalWrite(name string, bits uint64) error {
	e, ok := i.module.exports[name]
	if !ok || e.kind != 3 {
		return fmt.Errorf("wasm: no exported global %q", name)
	}
	if !i.module.globals[e.index].mut {
		return fmt.Errorf("wasm: global %q is immutable", name)
	}
	i.globals[e.index] = bits
	return nil
}

// TableRead returns the function index stored at a table slot, or -1 when empty.
func (i *Instance) TableRead(idx uint32) (int64, error) {
	if uint64(idx) >= uint64(len(i.table)) {
		return 0, fmt.Errorf("wasm: table index %d out of range", idx)
	}
	return i.table[idx], nil
}

// TableWrite stores a function index into a table slot.
func (i *Instance) TableWrite(idx uint32, funcIdx uint32) error {
	if uint64(idx) >= uint64(len(i.table)) {
		return fmt.Errorf("wasm: table index %d out of range", idx)
	}
	if uint64(funcIdx) >= uint64(len(i.module.imports)+len(i.module.functions)) {
		return fmt.Errorf("wasm: function index out of range")
	}
	i.table[idx] = int64(funcIdx)
	return nil
}

// Module exposes the underlying compiled module for handle bookkeeping.
func (i *Instance) Module() *Module { return i.module }

// MemRead returns a bounds-checked copy of len bytes at addr from the
// instance's linear memory. It errors when memory is not declared or the
// range is out of bounds.
func (i *Instance) MemRead(addr uint64, n uint64) ([]byte, error) {
	if uint64(len(i.memory)) < addr+n {
		return nil, fmt.Errorf("wasm trap: out of bounds memory access")
	}
	out := make([]byte, n)
	copy(out, i.memory[addr:addr+n])
	return out, nil
}

// MemWrite bounds-checks and copies bytes into the instance's linear memory.
func (i *Instance) MemWrite(addr uint64, data []byte) error {
	if uint64(len(i.memory)) < addr+uint64(len(data)) {
		return fmt.Errorf("wasm trap: out of bounds memory access")
	}
	copy(i.memory[addr:], data)
	return nil
}

// MemoryPages reports the current size of linear memory in 64KiB pages.
func (i *Instance) MemoryPages() uint64 { return uint64(len(i.memory) / pageSize) }

// Call gives each invocation its own bounded instruction budget. Calls share
// this budget across all frames, including recursive calls.
func (i *Instance) Call(name string, args ...Value) ([]Value, error) {
	return i.CallWithFuel(name, DefaultFuel, args...)
}
func (i *Instance) CallWithFuel(name string, fuel uint64, args ...Value) ([]Value, error) {
	e, ok := i.module.exports[name]
	if !ok || e.kind != 0 {
		return nil, fmt.Errorf("wasm: no exported function %q", name)
	}
	sig := *i.module.funcSignature(e.index)
	if len(args) != len(sig.params) {
		return nil, fmt.Errorf("wasm: expected %d arguments, got %d", len(sig.params), len(args))
	}
	vals := make([]uint64, len(args))
	for n, v := range args {
		if v.Type != sig.params[n] {
			return nil, fmt.Errorf("wasm: argument %d: expected %s", n, sig.params[n])
		}
		vals[n] = v.Bits
		if v.Type == I32 {
			vals[n] = uint64(uint32(v.Bits))
		}
	}
	var result []uint64
	var err error
	if e.index < uint32(len(i.module.imports)) {
		// The export names a host function: call straight into the host.
		result, err = i.hosts[e.index](vals)
		if err != nil {
			return nil, fmt.Errorf("wasm trap: host function: %w", err)
		}
	} else {
		definedIndex := e.index - uint32(len(i.module.imports))
		result, err = i.execute(definedIndex, vals, &fuel, 0)
		if err != nil {
			return nil, fmt.Errorf("wasm trap: %w", err)
		}
	}
	out := make([]Value, len(sig.results))
	for n, t := range sig.results {
		out[n] = Value{t, result[n]}
	}
	return out, nil
}
func (i *Instance) execute(index uint32, args []uint64, fuel *uint64, depth int) ([]uint64, error) {
	if depth >= 128 {
		return nil, fmt.Errorf("call depth exhausted")
	}
	m := i.module
	f := &m.functions[index]
	sig := m.types[f.typeIndex]
	locals := make([]uint64, len(f.locals))
	copy(locals, args)
	globals := i.globals
	stack := make([]uint64, 0, 16)
	pop := func() uint64 { v := stack[len(stack)-1]; stack = stack[:len(stack)-1]; return v }
	result := func() []uint64 {
		if len(sig.results) == 0 {
			return nil
		}
		return []uint64{stack[len(stack)-1]}
	}
	type execCtrl struct {
		op          byte
		start       int
		end         int
		stackHeight int
		labelArity  int
	}
	controls := []execCtrl{{op: 0, start: 0, end: len(f.code) - 1, stackHeight: 0, labelArity: len(sig.results)}}
	branch := func(depth uint32) (int, []uint64, bool) {
		targetIndex := len(controls) - 1 - int(depth)
		target := controls[targetIndex]
		var preserved []uint64
		if target.labelArity > 0 {
			preserved = append([]uint64(nil), stack[len(stack)-target.labelArity:]...)
		}
		stack = append(stack[:target.stackHeight], preserved...)
		if target.op == 0 {
			return 0, result(), true
		}
		if target.op == 0x03 {
			controls = controls[:targetIndex+1]
			return target.start - 1, nil, false
		}
		controls = controls[:targetIndex]
		return target.end, nil, false
	}
	for pc := 0; pc < len(f.code); pc++ {
		ins := f.code[pc]
		if *fuel == 0 {
			return nil, fmt.Errorf("instruction budget exhausted")
		}
		*fuel--
		switch ins.op {
		case 0x00:
			return nil, fmt.Errorf("unreachable")
		case 0x01:
		case 0x02, 0x03:
			controls = append(controls, execCtrl{op: ins.op, start: pc + 1, end: int(ins.end), stackHeight: len(stack), labelArity: len(ins.results)})
		case 0x04:
			cond := pop()
			if uint32(cond) != 0 {
				controls = append(controls, execCtrl{op: ins.op, start: pc + 1, end: int(ins.end), stackHeight: len(stack), labelArity: len(ins.results)})
			} else if ins.jump != 0 {
				controls = append(controls, execCtrl{op: ins.op, start: pc + 1, end: int(ins.end), stackHeight: len(stack), labelArity: len(ins.results)})
				pc = int(ins.jump)
			} else {
				pc = int(ins.end)
			}
		case 0x05:
			top := controls[len(controls)-1]
			controls = controls[:len(controls)-1]
			pc = top.end
		case 0x0b:
			if len(controls) == 1 {
				return result(), nil
			}
			controls = controls[:len(controls)-1]
		case 0x0c:
			next, out, done := branch(ins.x)
			if done {
				return out, nil
			}
			pc = next
		case 0x0d:
			cond := pop()
			if uint32(cond) != 0 {
				next, out, done := branch(ins.x)
				if done {
					return out, nil
				}
				pc = next
			}
		case 0x0e:
			idx := uint32(pop())
			depth := ins.targets[len(ins.targets)-1]
			if uint64(idx) < uint64(len(ins.targets)-1) {
				depth = ins.targets[idx]
			}
			next, out, done := branch(depth)
			if done {
				return out, nil
			}
			pc = next
		case 0x0f:
			return result(), nil
		case 0x10:
			target := m.funcSignature(ins.x)
			base := len(stack) - len(target.params)
			var out []uint64
			var err error
			if uint64(ins.x) < uint64(len(m.imports)) {
				out, err = i.hosts[ins.x](stack[base:])
				if err != nil {
					return nil, fmt.Errorf("wasm trap: host function: %w", err)
				}
			} else {
				out, err = i.execute(ins.x-uint32(len(m.imports)), stack[base:], fuel, depth+1)
				if err != nil {
					return nil, err
				}
			}
			stack = append(stack[:base], out...)
		case 0x11:
			tidx := uint32(pop())
			if uint64(tidx) >= uint64(len(i.table)) || i.table[tidx] < 0 {
				return nil, fmt.Errorf("wasm trap: undefined element")
			}
			fidx := i.table[tidx]
			var declared uint32
			if fidx < int64(len(m.imports)) {
				declared = m.imports[fidx].typeIndex
			} else {
				declared = m.functions[fidx-int64(len(m.imports))].typeIndex
			}
			if m.typeIDs[declared] != m.typeIDs[ins.x] {
				return nil, fmt.Errorf("wasm trap: indirect call type mismatch")
			}
			target := m.types[ins.x]
			base := len(stack) - len(target.params)
			var out []uint64
			var err error
			if fidx < int64(len(m.imports)) {
				out, err = i.hosts[fidx](stack[base:])
				if err != nil {
					return nil, fmt.Errorf("wasm trap: host function: %w", err)
				}
			} else {
				out, err = i.execute(uint32(fidx)-uint32(len(m.imports)), stack[base:], fuel, depth+1)
				if err != nil {
					return nil, err
				}
			}
			stack = append(stack[:base], out...)
		case 0x1a:
			pop()
		case 0x1b:
			c := pop()
			b := pop()
			a := pop()
			if uint32(c) != 0 {
				stack = append(stack, a)
			} else {
				stack = append(stack, b)
			}
		case 0x20:
			stack = append(stack, locals[ins.x])
		case 0x23:
			stack = append(stack, globals[ins.x])
		case 0x24:
			globals[ins.x] = pop()
		case 0x21:
			locals[ins.x] = pop()
		case 0x22:
			locals[ins.x] = stack[len(stack)-1]
		case 0x41, 0x42:
			stack = append(stack, ins.bits)
		case 0x43, 0x44:
			stack = append(stack, ins.bits)
		case 0x3f:
			stack = append(stack, uint64(len(i.memory)/pageSize))
		case 0x40:
			delta := uint64(uint32(pop()))
			old := uint64(len(i.memory) / pageSize)
			if old+delta > uint64(m.max) {
				stack = append(stack, uint64(math.MaxUint32))
			} else {
				i.memory = append(i.memory, make([]byte, int(delta)*pageSize)...)
				stack = append(stack, old)
			}
		default:
			if t, size, signed, store, ok := memoryOp(ins.op); ok {
				var v uint64
				if store {
					v = pop()
				}
				addr := uint64(uint32(pop())) + uint64(ins.y)
				if addr+uint64(size) > uint64(len(i.memory)) {
					return nil, fmt.Errorf("out of bounds memory access")
				}
				if store {
					for j := uint32(0); j < size; j++ {
						i.memory[addr+uint64(j)] = byte(v >> uint(8*j))
					}
				} else {
					for j := uint32(0); j < size; j++ {
						v |= uint64(i.memory[addr+uint64(j)]) << uint(8*j)
					}
					if signed {
						shift := uint(64 - size*8)
						v = uint64(int64(v<<shift) >> shift)
					}
					if t == I32 || t == F32 {
						v = uint64(uint32(v))
					}
					stack = append(stack, v)
				}
			} else {
				in, _, _ := numeric(ins.op)
				var a, b uint64
				if len(in) == 2 {
					b = pop()
				}
				a = pop()
				v, err := number(ins.op, a, b)
				if err != nil {
					return nil, err
				}
				stack = append(stack, v)
			}
		}
	}
	return nil, fmt.Errorf("missing end") // unreachable for a validated module
}

// floatNumber implements the f32/f64 comparison, arithmetic and conversion
// opcodes. Float values are held as raw IEEE-754 bits (f32 in the low 32 bits
// of the stack word); results are masked to the canonical width.
func floatNumberImpl(op byte, a, b uint64) (uint64, error) {
	f32b := math.Float32bits
	f32 := math.Float32frombits
	f64b := math.Float64bits
	f64 := math.Float64frombits
	trap := func(msg string) (uint64, error) { return 0, fmt.Errorf("wasm trap: %s", msg) }
	f32result := func(f float32) uint64 { return uint64(f32b(f)) }
	// comparisons: (f32|f64, same) -> i32
	if op >= 0x5b && op <= 0x66 {
		if op <= 0x60 {
			x, y := float64(f32(uint32(a))), float64(f32(uint32(b)))
			switch op {
			case 0x5b:
				return truth(x == y), nil
			case 0x5c:
				return truth(x != y), nil
			case 0x5d:
				return truth(x < y), nil
			case 0x5e:
				return truth(x > y), nil
			case 0x5f:
				return truth(x <= y), nil
			case 0x60:
				return truth(x >= y), nil
			}
		}
		x, y := f64(a), f64(b)
		switch op {
		case 0x61:
			return truth(x == y), nil
		case 0x62:
			return truth(x != y), nil
		case 0x63:
			return truth(x < y), nil
		case 0x64:
			return truth(x > y), nil
		case 0x65:
			return truth(x <= y), nil
		case 0x66:
			return truth(x >= y), nil
		}
	}
	if op >= 0x8b && op <= 0x98 {
		x := f32(uint32(a))
		if op >= 0x92 {
			y := f32(uint32(b))
			switch op {
			case 0x92:
				return f32result(x + y), nil
			case 0x93:
				return f32result(x - y), nil
			case 0x94:
				return f32result(x * y), nil
			case 0x95:
				return f32result(x / y), nil
			case 0x96:
				// min: NaN propagation, -0 beats +0
				if math.IsNaN(float64(x)) || math.IsNaN(float64(y)) {
					return f32result(float32(math.NaN())), nil
				}
				if x == 0 && y == 0 {
					if math.Signbit(float64(x)) {
						return f32result(x), nil
					}
					return f32result(y), nil
				}
				if y < x {
					return f32result(y), nil
				}
				return f32result(x), nil
			case 0x97:
				if math.IsNaN(float64(x)) || math.IsNaN(float64(y)) {
					return f32result(float32(math.NaN())), nil
				}
				if x == 0 && y == 0 {
					if !math.Signbit(float64(x)) {
						return f32result(x), nil
					}
					return f32result(y), nil
				}
				if y > x {
					return f32result(y), nil
				}
				return f32result(x), nil
			case 0x98:
				return f32result(float32(math.Copysign(float64(x), float64(y)))), nil
			}
		}
		switch op {
		case 0x8b:
			return f32result(float32(math.Abs(float64(x)))), nil
		case 0x8c:
			return f32result(float32(-float64(x))), nil
		case 0x8d:
			return f32result(float32(math.Ceil(float64(x)))), nil
		case 0x8e:
			return f32result(float32(math.Floor(float64(x)))), nil
		case 0x8f:
			return f32result(float32(math.Trunc(float64(x)))), nil
		case 0x90:
			return f32result(float32(math.RoundToEven(float64(x)))), nil
		case 0x91:
			return f32result(float32(math.Sqrt(float64(x)))), nil
		}
	}
	if op >= 0x99 && op <= 0xa6 {
		x := f64(a)
		if op >= 0xa0 {
			y := f64(b)
			switch op {
			case 0xa0:
				return f64b(x + y), nil
			case 0xa1:
				return f64b(x - y), nil
			case 0xa2:
				return f64b(x * y), nil
			case 0xa3:
				return f64b(x / y), nil
			case 0xa4:
				if math.IsNaN(x) || math.IsNaN(y) {
					return f64b(math.NaN()), nil
				}
				if x == 0 && y == 0 {
					if math.Signbit(x) {
						return f64b(x), nil
					}
					return f64b(y), nil
				}
				if y < x {
					return f64b(y), nil
				}
				return f64b(x), nil
			case 0xa5:
				if math.IsNaN(x) || math.IsNaN(y) {
					return f64b(math.NaN()), nil
				}
				if x == 0 && y == 0 {
					if !math.Signbit(x) {
						return f64b(x), nil
					}
					return f64b(y), nil
				}
				if y > x {
					return f64b(y), nil
				}
				return f64b(x), nil
			case 0xa6:
				return f64b(math.Copysign(x, y)), nil
			}
		}
		switch op {
		case 0x99:
			return f64b(math.Abs(x)), nil
		case 0x9a:
			return f64b(-x), nil
		case 0x9b:
			return f64b(math.Ceil(x)), nil
		case 0x9c:
			return f64b(math.Floor(x)), nil
		case 0x9d:
			return f64b(math.Trunc(x)), nil
		case 0x9e:
			return f64b(math.RoundToEven(x)), nil
		case 0x9f:
			return f64b(math.Sqrt(x)), nil
		}
	}
	// conversions
	switch op {
	case 0xa8, 0xa9: // i32.trunc_f32_s/u
		t := math.Trunc(float64(f32(uint32(a))))
		if math.IsNaN(t) {
			return trap("invalid conversion to integer")
		}
		if op == 0xa8 {
			if t < -2147483648 || t >= 2147483648 {
				return trap("integer overflow")
			}
			return uint64(uint32(int32(t))), nil
		}
		if t <= -1 || t >= 4294967296 {
			return trap("integer overflow")
		}
		return uint64(uint32(int64(t))), nil
	case 0xaa, 0xab: // i32.trunc_f64_s/u
		t := math.Trunc(f64(a))
		if math.IsNaN(t) {
			return trap("invalid conversion to integer")
		}
		if op == 0xaa {
			if t < -2147483648 || t >= 2147483648 {
				return trap("integer overflow")
			}
			return uint64(uint32(int32(t))), nil
		}
		if t <= -1 || t >= 4294967296 {
			return trap("integer overflow")
		}
		return uint64(uint32(int64(t))), nil
	case 0xae, 0xaf: // i64.trunc_f32_s/u
		t := math.Trunc(float64(f32(uint32(a))))
		if math.IsNaN(t) {
			return trap("invalid conversion to integer")
		}
		if op == 0xae {
			if t < -9223372036854775808 || t >= 9223372036854775808 {
				return trap("integer overflow")
			}
			return uint64(int64(t)), nil
		}
		if t <= -1 || t >= 18446744073709551616 {
			return trap("integer overflow")
		}
		return uint64(t), nil
	case 0xb0, 0xb1: // i64.trunc_f64_s/u
		t := math.Trunc(f64(a))
		if math.IsNaN(t) {
			return trap("invalid conversion to integer")
		}
		if op == 0xb0 {
			if t < -9223372036854775808 || t >= 9223372036854775808 {
				return trap("integer overflow")
			}
			return uint64(int64(t)), nil
		}
		if t <= -1 || t >= 18446744073709551616 {
			return trap("integer overflow")
		}
		return uint64(t), nil
	case 0xb2:
		return f32result(float32(int32(uint32(a)))), nil
	case 0xb3:
		return f32result(float32(uint32(a))), nil
	case 0xb4:
		return f32result(float32(int64(a))), nil
	case 0xb5:
		return f32result(float32(a)), nil
	case 0xb6:
		return f32result(float32(f64(a))), nil
	case 0xb7:
		return f64b(float64(int32(uint32(a)))), nil
	case 0xb8:
		return f64b(float64(uint32(a))), nil
	case 0xb9:
		return f64b(float64(int64(a))), nil
	case 0xba:
		return f64b(float64(a)), nil
	case 0xbb:
		return f64b(float64(f32(uint32(a)))), nil
	case 0xbc:
		return uint64(uint32(a)), nil
	case 0xbd:
		return a, nil
	case 0xbe:
		return uint64(uint32(a)), nil
	case 0xbf:
		return a, nil
	}
	return 0, fmt.Errorf("unsupported instruction 0x%02x", op)
}

func init() { floatNumber = floatNumberImpl }

func truth(v bool) uint64 {
	if v {
		return 1
	}
	return 0
}

var floatNumber func(op byte, a, b uint64) (uint64, error)

func number(op byte, a, b uint64) (uint64, error) {
	if op >= 0x5b && op <= 0x66 || op >= 0x8b && op <= 0xa6 || op >= 0xa8 && op <= 0xbf && op != 0xac && op != 0xad && op != 0xa7 {
		return floatNumber(op, a, b)
	}
	x, y := uint32(a), uint32(b)
	switch op {
	case 0x45:
		return truth(x == 0), nil
	case 0x46:
		return truth(x == y), nil
	case 0x47:
		return truth(x != y), nil
	case 0x48:
		return truth(int32(x) < int32(y)), nil
	case 0x49:
		return truth(x < y), nil
	case 0x4a:
		return truth(int32(x) > int32(y)), nil
	case 0x4b:
		return truth(x > y), nil
	case 0x4c:
		return truth(int32(x) <= int32(y)), nil
	case 0x4d:
		return truth(x <= y), nil
	case 0x4e:
		return truth(int32(x) >= int32(y)), nil
	case 0x4f:
		return truth(x >= y), nil
	case 0x50:
		return truth(a == 0), nil
	case 0x51:
		return truth(a == b), nil
	case 0x52:
		return truth(a != b), nil
	case 0x53:
		return truth(int64(a) < int64(b)), nil
	case 0x54:
		return truth(a < b), nil
	case 0x55:
		return truth(int64(a) > int64(b)), nil
	case 0x56:
		return truth(a > b), nil
	case 0x57:
		return truth(int64(a) <= int64(b)), nil
	case 0x58:
		return truth(a <= b), nil
	case 0x59:
		return truth(int64(a) >= int64(b)), nil
	case 0x5a:
		return truth(a >= b), nil
	case 0x67:
		return uint64(bits.LeadingZeros32(x)), nil
	case 0x68:
		return uint64(bits.TrailingZeros32(x)), nil
	case 0x69:
		return uint64(bits.OnesCount32(x)), nil
	case 0x6a:
		return uint64(x + y), nil
	case 0x6b:
		return uint64(x - y), nil
	case 0x6c:
		return uint64(x * y), nil
	case 0x6d:
		if y == 0 {
			return 0, fmt.Errorf("integer divide by zero")
		}
		if x == 1<<31 && y == math.MaxUint32 {
			return 0, fmt.Errorf("integer overflow")
		}
		return uint64(uint32(int32(x) / int32(y))), nil
	case 0x6e:
		if y == 0 {
			return 0, fmt.Errorf("integer divide by zero")
		}
		return uint64(x / y), nil
	case 0x6f:
		if y == 0 {
			return 0, fmt.Errorf("integer divide by zero")
		}
		return uint64(uint32(int32(x) % int32(y))), nil
	case 0x70:
		if y == 0 {
			return 0, fmt.Errorf("integer divide by zero")
		}
		return uint64(x % y), nil
	case 0x71:
		return uint64(x & y), nil
	case 0x72:
		return uint64(x | y), nil
	case 0x73:
		return uint64(x ^ y), nil
	case 0x74:
		return uint64(x << (y & 31)), nil
	case 0x75:
		return uint64(uint32(int32(x) >> (y & 31))), nil
	case 0x76:
		return uint64(x >> (y & 31)), nil
	case 0x77:
		return uint64(bits.RotateLeft32(x, int(y&31))), nil
	case 0x78:
		return uint64(bits.RotateLeft32(x, -int(y&31))), nil
	case 0x79:
		return uint64(bits.LeadingZeros64(a)), nil
	case 0x7a:
		return uint64(bits.TrailingZeros64(a)), nil
	case 0x7b:
		return uint64(bits.OnesCount64(a)), nil
	case 0x7c:
		return a + b, nil
	case 0x7d:
		return a - b, nil
	case 0x7e:
		return a * b, nil
	case 0x7f:
		if b == 0 {
			return 0, fmt.Errorf("integer divide by zero")
		}
		if a == 1<<63 && b == math.MaxUint64 {
			return 0, fmt.Errorf("integer overflow")
		}
		return uint64(int64(a) / int64(b)), nil
	case 0x80:
		if b == 0 {
			return 0, fmt.Errorf("integer divide by zero")
		}
		return a / b, nil
	case 0x81:
		if b == 0 {
			return 0, fmt.Errorf("integer divide by zero")
		}
		return uint64(int64(a) % int64(b)), nil
	case 0x82:
		if b == 0 {
			return 0, fmt.Errorf("integer divide by zero")
		}
		return a % b, nil
	case 0x83:
		return a & b, nil
	case 0x84:
		return a | b, nil
	case 0x85:
		return a ^ b, nil
	case 0x86:
		return a << (b & 63), nil
	case 0x87:
		return uint64(int64(a) >> (b & 63)), nil
	case 0x88:
		return a >> (b & 63), nil
	case 0x89:
		return bits.RotateLeft64(a, int(b&63)), nil
	case 0x8a:
		return bits.RotateLeft64(a, -int(b&63)), nil
	case 0xa7:
		return uint64(x), nil
	case 0xac:
		return uint64(int64(int32(x))), nil
	case 0xad:
		return uint64(x), nil
	}
	return 0, fmt.Errorf("unsupported numeric instruction 0x%x", op)
}
