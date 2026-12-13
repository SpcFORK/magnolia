package wasm

import "fmt"

var (
	none   = []Type{}
	one32  = []Type{I32}
	one64  = []Type{I64}
	two32  = []Type{I32, I32}
	two64  = []Type{I64, I64}
	oneF32 = []Type{F32}
	oneF64 = []Type{F64}
	twoF32 = []Type{F32, F32}
	twoF64 = []Type{F64, F64}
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
	case op == 0xa8 || op == 0xa9:
		return oneF32, one32, true
	case op == 0xaa || op == 0xab:
		return oneF64, one32, true
	case op == 0xac || op == 0xad:
		return one32, one64, true
	case op == 0xae || op == 0xaf:
		return oneF32, one64, true
	case op == 0xb0 || op == 0xb1:
		return oneF64, one64, true
	case op == 0xb2 || op == 0xb3:
		return one32, oneF32, true
	case op == 0xb4 || op == 0xb5:
		return one64, oneF32, true
	case op == 0xb6:
		return oneF64, oneF32, true
	case op == 0xb7 || op == 0xb8:
		return one32, oneF64, true
	case op == 0xb9 || op == 0xba:
		return one64, oneF64, true
	case op == 0xbb:
		return oneF32, oneF64, true
	case op == 0xbc:
		return oneF32, one32, true
	case op == 0xbd:
		return oneF64, one64, true
	case op == 0xbe:
		return one32, oneF32, true
	case op == 0xbf:
		return one64, oneF64, true
	case op >= 0x8b && op <= 0x91:
		return oneF32, oneF32, true
	case op >= 0x92 && op <= 0x98:
		return twoF32, oneF32, true
	case op >= 0x99 && op <= 0x9f:
		return oneF64, oneF64, true
	case op >= 0xa0 && op <= 0xa6:
		return twoF64, oneF64, true
	case op >= 0x5b && op <= 0x60:
		return twoF32, one32, true
	case op >= 0x61 && op <= 0x66:
		return twoF64, one32, true
	}
	return nil, nil, false
}

func memoryOp(op byte) (typ Type, size uint32, signed, store, ok bool) {
	switch op {
	case 0x28:
		return I32, 4, false, false, true
	case 0x2a:
		return F32, 4, false, false, true
	case 0x2b:
		return F64, 8, false, false, true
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
	case 0x38:
		return F32, 4, false, true, true
	case 0x39:
		return F64, 8, false, true, true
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
		if Type(t) != I32 && Type(t) != I64 && Type(t) != F32 && Type(t) != F64 {
			return fmt.Errorf("unsupported local type")
		}
		if uint64(len(f.locals))+uint64(n) > maxLocals {
			return fmt.Errorf("too many locals")
		}
		for i := uint32(0); i < n; i++ {
			f.locals = append(f.locals, Type(t))
		}
	}
	type ctrl struct {
		op       byte
		start    []Type
		end      []Type
		height   int
		unreach  bool
		elseSeen bool
		code     int
		elseCode int
	}
	stack := []Type{}
	frames := []ctrl{{op: 0, start: none, end: sig.results, height: 0, code: -1, elseCode: -1}}
	frame := func() *ctrl { return &frames[len(frames)-1] }
	pop := func(want Type) (Type, error) {
		fr := frame()
		if len(stack) == fr.height {
			if fr.unreach {
				return want, nil
			}
			return 0, fmt.Errorf("operand stack underflow")
		}
		if len(stack) < fr.height {
			return 0, fmt.Errorf("operand stack underflow")
		}
		got := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if want != 0 && got != 0 && got != want {
			return 0, fmt.Errorf("type mismatch: got %s, want %s", got, want)
		}
		return got, nil
	}
	popTypes := func(types []Type) ([]Type, error) {
		out := make([]Type, len(types))
		for i := len(types) - 1; i >= 0; i-- {
			t, e := pop(types[i])
			if e != nil {
				return nil, e
			}
			if t == 0 {
				t = types[i]
			}
			out[i] = t
		}
		return out, nil
	}
	apply := func(in, out []Type) error {
		if _, e := popTypes(in); e != nil {
			return e
		}
		stack = append(stack, out...)
		return nil
	}
	setUnreachable := func() {
		fr := frame()
		fr.unreach = true
		stack = stack[:fr.height]
	}
	pushFrame := func(op byte, params, results []Type, code int) error {
		if _, e := popTypes(params); e != nil {
			return e
		}
		frames = append(frames, ctrl{op: op, start: params, end: results, height: len(stack), code: code, elseCode: -1})
		stack = append(stack, params...)
		return nil
	}
	labelTypes := func(depth uint32) ([]Type, error) {
		if uint64(depth) >= uint64(len(frames)) {
			return nil, fmt.Errorf("branch depth out of range")
		}
		fr := frames[len(frames)-1-int(depth)]
		if fr.op == 0x03 {
			return fr.start, nil
		}
		return fr.end, nil
	}
	sameTypes := func(a, b []Type) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}
	blockType := func() ([]Type, []Type, error) {
		v, e := r.signed(33)
		if e != nil {
			return nil, nil, e
		}
		switch int64(v) {
		case -64:
			return none, none, nil
		case -1:
			return none, one32, nil
		case -2:
			return none, one64, nil
		case -3:
			return none, []Type{F32}, nil
		case -4:
			return none, []Type{F64}, nil
		}
		return nil, nil, fmt.Errorf("unsupported block type")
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
			if len(frames) == 1 {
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
			fr := frame()
			if fr.op == 0x04 && !fr.elseSeen && !sameTypes(fr.start, fr.end) {
				return fmt.Errorf("if without else must have matching input and output types")
			}
			if _, e := popTypes(fr.end); e != nil {
				return e
			}
			if len(stack) != fr.height {
				return fmt.Errorf("extra operands at block end")
			}
			endIndex := len(f.code)
			if fr.code >= 0 {
				f.code[fr.code].end = uint32(endIndex)
			}
			if fr.elseCode >= 0 {
				f.code[fr.elseCode].end = uint32(endIndex)
			}
			frames = frames[:len(frames)-1]
			stack = append(stack, fr.end...)
			f.code = append(f.code, ins)
			continue
		}
		switch op {
		case 0x00:
			setUnreachable()
		case 0x01:
		case 0x02, 0x03:
			params, results, e := blockType()
			if e != nil {
				return e
			}
			ins.params, ins.results = params, results
			if e := pushFrame(op, params, results, len(f.code)); e != nil {
				return e
			}
		case 0x04:
			params, results, e := blockType()
			if e != nil {
				return e
			}
			if _, e := pop(I32); e != nil {
				return e
			}
			ins.params, ins.results = params, results
			if e := pushFrame(op, params, results, len(f.code)); e != nil {
				return e
			}
		case 0x05:
			fr := frame()
			if fr.op != 0x04 || fr.elseSeen {
				return fmt.Errorf("else without matching if")
			}
			if _, e := popTypes(fr.end); e != nil {
				return e
			}
			if len(stack) != fr.height {
				return fmt.Errorf("extra operands at else")
			}
			fr.elseSeen = true
			fr.unreach = false
			stack = stack[:fr.height]
			stack = append(stack, fr.start...)
			if fr.code >= 0 {
				f.code[fr.code].jump = uint32(len(f.code))
			}
			fr.elseCode = len(f.code)
		case 0x0c:
			ins.x, e = r.u32()
			if e != nil {
				return e
			}
			types, e := labelTypes(ins.x)
			if e != nil {
				return e
			}
			if _, e := popTypes(types); e != nil {
				return e
			}
			setUnreachable()
		case 0x0d:
			ins.x, e = r.u32()
			if e != nil {
				return e
			}
			if _, e := pop(I32); e != nil {
				return e
			}
			types, e := labelTypes(ins.x)
			if e != nil {
				return e
			}
			popped, e := popTypes(types)
			if e != nil {
				return e
			}
			stack = append(stack, popped...)
		case 0x0e:
			n, e := r.count(maxItems)
			if e != nil {
				return e
			}
			ins.targets = make([]uint32, 0, n+1)
			for i := uint32(0); i < n; i++ {
				d, e := r.u32()
				if e != nil {
					return e
				}
				ins.targets = append(ins.targets, d)
			}
			def, e := r.u32()
			if e != nil {
				return e
			}
			ins.targets = append(ins.targets, def)
			if _, e := pop(I32); e != nil {
				return e
			}
			types, e := labelTypes(ins.targets[0])
			if e != nil {
				return e
			}
			for _, d := range ins.targets[1:] {
				other, e := labelTypes(d)
				if e != nil {
					return e
				}
				if !sameTypes(types, other) {
					return fmt.Errorf("br_table targets have mismatched label types")
				}
			}
			if _, e := popTypes(types); e != nil {
				return e
			}
			setUnreachable()
		case 0x0f:
			if e = apply(sig.results, none); e != nil {
				return e
			}
			setUnreachable()
		case 0x10:
			ins.x, e = r.u32()
			if e != nil {
				return e
			}
			if uint64(ins.x) >= uint64(len(m.imports)+len(m.functions)) {
				return fmt.Errorf("call index out of range")
			}
			s := m.funcSignature(ins.x)
			if e = apply(s.params, s.results); e != nil {
				return e
			}
		case 0x11:
			ins.x, e = r.u32()
			if e != nil {
				return e
			}
			zero, e := r.byte()
			if e != nil {
				return e
			}
			if zero != 0 {
				return fmt.Errorf("call_indirect reserved byte must be zero")
			}
			if uint64(ins.x) >= uint64(len(m.types)) {
				return fmt.Errorf("type index out of range")
			}
			if !m.table {
				return fmt.Errorf("call_indirect without table")
			}
			if _, e := pop(I32); e != nil {
				return e
			}
			s := m.types[ins.x]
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
		case 0x23:
			ins.x, e = r.u32()
			if e != nil {
				return e
			}
			if uint64(ins.x) >= uint64(len(m.globals)) {
				return fmt.Errorf("global index out of range")
			}
			stack = append(stack, m.globals[ins.x].typ)
		case 0x24:
			ins.x, e = r.u32()
			if e != nil {
				return e
			}
			if uint64(ins.x) >= uint64(len(m.globals)) {
				return fmt.Errorf("global index out of range")
			}
			if !m.globals[ins.x].mut {
				return fmt.Errorf("global %d is immutable", ins.x)
			}
			if _, e = pop(m.globals[ins.x].typ); e != nil {
				return e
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
		case 0x43, 0x44:
			raw, e := r.take(4)
			if e != nil {
				return e
			}
			if op == 0x44 {
				b2, e := r.take(4)
				if e != nil {
					return e
				}
				raw = append(raw, b2...)
			}
			ins.bits = 0
			for i, by := range raw {
				ins.bits |= uint64(by) << uint(8*i)
			}
			if op == 0x43 {
				stack = append(stack, F32)
			} else {
				stack = append(stack, F64)
			}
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
