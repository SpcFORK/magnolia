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
}

func (m *Module) Instantiate() (*Instance, error) {
	i := &Instance{module: m, globals: make([]uint64, len(m.globals))}
	for gi, g := range m.globals {
		i.globals[gi] = g.init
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
	return i, nil
}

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
	sig := i.module.types[i.module.functions[e.index].typeIndex]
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
	result, err := i.execute(e.index, vals, &fuel, 0)
	if err != nil {
		return nil, fmt.Errorf("wasm trap: %w", err)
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
			target := m.types[m.functions[ins.x].typeIndex]
			base := len(stack) - len(target.params)
			out, err := i.execute(ins.x, stack[base:], fuel, depth+1)
			if err != nil {
				return nil, err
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
					if t == I32 {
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
func truth(v bool) uint64 {
	if v {
		return 1
	}
	return 0
}
func number(op byte, a, b uint64) (uint64, error) {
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
