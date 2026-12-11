package wasm

import "fmt"

var (
	none  = []Type{}
	one32 = []Type{I32}
	one64 = []Type{I64}
	two32 = []Type{I32, I32}
	two64 = []Type{I64, I64}
)

func numeric(op byte) (in, out []Type, ok bool) {
	switch {
	case op == 0x45:
		return one32, one32, true
	case op >= 0x46 && op <= 0x4f:
		return two32, one32, true
	case op == 0x50:
		return one64, one32, true
	case op >= 0x51 && op <= 0x5a:
		return two64, one32, true
	case op >= 0x67 && op <= 0x69:
		return one32, one32, true
	case op >= 0x6a && op <= 0x78:
		return two32, one32, true
	case op >= 0x79 && op <= 0x7b:
		return one64, one64, true
	case op >= 0x7c && op <= 0x8a:
		return two64, one64, true
	case op == 0xa7:
		return one64, one32, true
	case op == 0xac || op == 0xad:
		return one32, one64, true
	}
	return nil, nil, false
}

func memoryOp(op byte) (typ Type, size uint32, signed, store, ok bool) {
	switch op {
	case 0x28:
		return I32, 4, false, false, true
	case 0x29:
		return I64, 8, false, false, true
	case 0x2c:
		return I32, 1, true, false, true
	case 0x2d:
		return I32, 1, false, false, true
	case 0x2e:
		return I32, 2, true, false, true
	case 0x2f:
		return I32, 2, false, false, true
	case 0x30:
		return I64, 1, true, false, true
	case 0x31:
		return I64, 1, false, false, true
	case 0x32:
		return I64, 2, true, false, true
	case 0x33:
		return I64, 2, false, false, true
	case 0x34:
		return I64, 4, true, false, true
	case 0x35:
		return I64, 4, false, false, true
	case 0x36:
		return I32, 4, false, true, true
	case 0x37:
		return I64, 8, false, true, true
	case 0x3a:
		return I32, 1, false, true, true
	case 0x3b:
		return I32, 2, false, true, true
	case 0x3c:
		return I64, 1, false, true, true
	case 0x3d:
		return I64, 2, false, true, true
	case 0x3e:
		return I64, 4, false, true, true
	}
	return 0, 0, false, false, false
}

func (m *Module) decodeFunction(index int, body []byte, total *int) error {
	f := &m.functions[index]
	sig := m.types[f.typeIndex]
	f.locals = append([]Type(nil), sig.params...)
	r := reader{data: body}
	groups, e := r.count(maxLocals)
	if e != nil {
		return e
	}
	for g := uint32(0); g < groups; g++ {
		n, e := r.count(maxLocals)
		if e != nil {
			return e
		}
		t, e := r.byte()
		if e != nil {
			return e
		}
		if Type(t) != I32 && Type(t) != I64 {
			return fmt.Errorf("unsupported local type")
		}
		if uint64(len(f.locals))+uint64(n) > maxLocals {
			return fmt.Errorf("too many locals")
		}
		for i := uint32(0); i < n; i++ {
			f.locals = append(f.locals, Type(t))
		}
	}
	stack := []Type{}
	unreachable := false
	pop := func(want Type) (Type, error) {
		if len(stack) == 0 {
			if unreachable {
				return want, nil
			}
			return 0, fmt.Errorf("operand stack underflow")
		}
		got := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if want != 0 && got != 0 && got != want {
			return 0, fmt.Errorf("type mismatch: got %s, want %s", got, want)
		}
		return got, nil
	}
	apply := func(in, out []Type) error {
		for i := len(in) - 1; i >= 0; i-- {
			if _, e := pop(in[i]); e != nil {
				return e
			}
		}
		stack = append(stack, out...)
		return nil
	}
	for r.pos < len(r.data) {
		op, e := r.byte()
		if e != nil {
			return e
		}
		*total++
		if *total > maxInstructions {
			return fmt.Errorf("instruction limit exceeded")
		}
		ins := instruction{op: op}
		if op == 0x0b {
			if e := apply(sig.results, none); e != nil {
				return e
			}
			if len(stack) != 0 {
				return fmt.Errorf("extra operands at function end")
			}
			if r.pos != len(r.data) {
				return fmt.Errorf("bytes after function end")
			}
			f.code = append(f.code, ins)
			return nil
		}
		switch op {
		case 0x00:
			unreachable = true
			stack = stack[:0]
		case 0x01:
		case 0x0f:
			if e = apply(sig.results, none); e != nil {
				return e
			}
			unreachable = true
			stack = stack[:0]
		case 0x10:
			ins.x, e = r.u32()
			if e != nil {
				return e
			}
			if uint64(ins.x) >= uint64(len(m.functions)) {
				return fmt.Errorf("call index out of range")
			}
			s := m.types[m.functions[ins.x].typeIndex]
			if e = apply(s.params, s.results); e != nil {
				return e
			}
		case 0x1a:
			if _, e = pop(0); e != nil {
				return e
			}
		case 0x1b:
			if _, e = pop(I32); e != nil {
				return e
			}
			a, e := pop(0)
			if e != nil {
				return e
			}
			b, e := pop(a)
			if e != nil {
				return e
			}
			if a == 0 {
				a = b
			}
			stack = append(stack, a)
		case 0x20, 0x21, 0x22:
			ins.x, e = r.u32()
			if e != nil {
				return e
			}
			if uint64(ins.x) >= uint64(len(f.locals)) {
				return fmt.Errorf("local index out of range")
			}
			t := f.locals[ins.x]
			if op != 0x20 {
				if _, e = pop(t); e != nil {
					return e
				}
			}
			if op != 0x21 {
				stack = append(stack, t)
			}
		case 0x41, 0x42:
			t := I32
			w := 32
			if op == 0x42 {
				t = I64
				w = 64
			}
			ins.bits, e = r.signed(w)
			if e != nil {
				return e
			}
			stack = append(stack, t)
		case 0x3f, 0x40:
			if !m.memory {
				return fmt.Errorf("memory instruction without memory")
			}
			zero, e := r.byte()
			if e != nil {
				return e
			}
			if zero != 0 {
				return fmt.Errorf("invalid memory reserved byte")
			}
			if op == 0x40 {
				if _, e = pop(I32); e != nil {
					return e
				}
			}
			stack = append(stack, I32)
		default:
			if t, size, _, store, ok := memoryOp(op); ok {
				if !m.memory {
					return fmt.Errorf("memory instruction without memory")
				}
				ins.x, e = r.u32()
				if e != nil {
					return e
				}
				if uint64(1)<<min(ins.x, 32) > uint64(size) {
					return fmt.Errorf("memory alignment exceeds natural alignment")
				}
				ins.y, e = r.u32()
				if e != nil {
					return e
				}
				if store {
					if e = apply([]Type{I32, t}, none); e != nil {
						return e
					}
				} else {
					if e = apply(one32, []Type{t}); e != nil {
						return e
					}
				}
			} else if in, out, ok := numeric(op); ok {
				if e = apply(in, out); e != nil {
					return e
				}
			} else {
				return fmt.Errorf("unsupported instruction 0x%02x", op)
			}
		}
		if len(stack) > maxStack {
			return fmt.Errorf("operand stack limit exceeded")
		}
		f.code = append(f.code, ins)
	}
	return fmt.Errorf("missing function end")
}
