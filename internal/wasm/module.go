// Package wasm implements Magnolia's dependency-free experimental WebAssembly
// engine. The accepted profile is documented in docs/wasm-engine.md. Unsupported
// features are rejected during decoding/validation, never silently approximated.
package wasm

import (
	"encoding/binary"
	"fmt"
	"math"
	"sort"
	"strconv"
	"unicode/utf8"
)

const (
	MaxModuleBytes         = 4 << 20
	maxItems               = 1024
	maxLocals              = 4096
	maxStack               = 4096
	maxInstructions        = 65536
	maxPages               = 256
	pageSize               = 65536
	DefaultFuel     uint64 = 1_000_000
)

type Type byte

const (
	I32 Type = 0x7f
	I64 Type = 0x7e
	F32 Type = 0x7d
	F64 Type = 0x7c
)

func (t Type) String() string {
	switch t {
	case I32:
		return "i32"
	case I64:
		return "i64"
	case F32:
		return "f32"
	case F64:
		return "f64"
	}
	return "unknown"
}

type Value struct {
	Type Type
	Bits uint64
}

func Int32(n int32) Value     { return Value{I32, uint64(uint32(n))} }
func Int64(n int64) Value     { return Value{I64, uint64(n)} }
func Float32(f float32) Value { return Value{F32, uint64(math.Float32bits(f))} }
func Float64(f float64) Value { return Value{F64, math.Float64bits(f)} }
func (v Value) String() string {
	switch v.Type {
	case I32:
		return fmt.Sprint(int32(v.Bits))
	case F32:
		return strconv.FormatFloat(float64(math.Float32frombits(uint32(v.Bits))), 'g', -1, 32)
	case F64:
		return strconv.FormatFloat(math.Float64frombits(v.Bits), 'g', -1, 64)
	}
	return fmt.Sprint(int64(v.Bits))
}

type signature struct{ params, results []Type }
type instruction struct {
	op      byte
	x, y    uint32
	bits    uint64
	targets []uint32
	jump    uint32
	end     uint32
	params  []Type
	results []Type
}
type function struct {
	typeIndex uint32
	locals    []Type
	code      []instruction
}
type export struct {
	kind  byte
	index uint32
}
type segment struct {
	offset uint32
	bytes  []byte
}

type importFunc struct {
	module    string
	name      string
	typeIndex uint32
}

type global struct {
	typ  Type
	mut  bool
	init uint64
}

type elem struct {
	offset uint32
	funcs  []uint32
}

// Import is a decoded function import: the host must provide one callable per
// "module.name" pair at instantiation.
type Import struct {
	Module  string
	Name    string
	Params  []Type
	Results []Type
}

func (m *Module) Imports() []Import {
	out := make([]Import, len(m.imports))
	for i, imp := range m.imports {
		sig := m.types[imp.typeIndex]
		out[i] = Import{
			Module:  imp.module,
			Name:    imp.name,
			Params:  append([]Type(nil), sig.params...),
			Results: append([]Type(nil), sig.results...),
		}
	}
	return out
}

// TotalFuncs is the size of the function index space: imports first, then
// defined functions.
func (m *Module) TotalFuncs() uint32 { return uint32(len(m.imports) + len(m.functions)) }

func (m *Module) funcSignature(index uint32) *signature {
	if uint64(index) < uint64(len(m.imports)) {
		return &m.types[m.imports[index].typeIndex]
	}
	return &m.types[m.functions[index-uint32(len(m.imports))].typeIndex]
}

// Module is immutable after Decode. Each Instance owns its memory independently.
type Module struct {
	types     []signature
	functions []function
	exports   map[string]export
	globals   []global
	imports   []importFunc
	table     bool
	tmin      uint32
	elems     []elem
	typeIDs   []uint32
	memory    bool
	min, max  uint32
	data      []segment
	hasStart  bool
	startFn   uint32
}

// ExportInfo describes one entry of the export section: kind 0 = function
// (Params/Results set), 1 = table, 2 = memory, 3 = global (GlobalType/GlobalMut).
type ExportInfo struct {
	Name       string
	Kind       byte
	Index      uint32
	Params     []Type
	Results    []Type
	GlobalType Type
	GlobalMut  bool
}

// FunctionType returns copies so callers cannot mutate validated signatures.
func (m *Module) FunctionType(name string) (params, results []Type, err error) {
	e, ok := m.exports[name]
	if !ok || e.kind != 0 {
		return nil, nil, fmt.Errorf("wasm: no exported function %q", name)
	}
	s := m.funcSignature(e.index)
	return append([]Type(nil), s.params...), append([]Type(nil), s.results...), nil
}

// ExportNames returns the sorted names of the module's exported functions.
func (m *Module) ExportNames() []string {
	names := make([]string, 0, len(m.exports))
	for name, e := range m.exports {
		if e.kind == 0 {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

type reader struct {
	data []byte
	pos  int
}

func (r *reader) byte() (byte, error) {
	if r.pos >= len(r.data) {
		return 0, fmt.Errorf("unexpected end of input")
	}
	b := r.data[r.pos]
	r.pos++
	return b, nil
}
func (r *reader) take(n uint32) ([]byte, error) {
	if uint64(n) > uint64(len(r.data)-r.pos) {
		return nil, fmt.Errorf("truncated payload")
	}
	b := r.data[r.pos : r.pos+int(n)]
	r.pos += int(n)
	return b, nil
}
func (r *reader) u32() (uint32, error) {
	var n uint32
	for i := 0; i < 5; i++ {
		b, e := r.byte()
		if e != nil {
			return 0, e
		}
		if i == 4 && b&0xf0 != 0 {
			return 0, fmt.Errorf("invalid u32 LEB128")
		}
		n |= uint32(b&0x7f) << uint(7*i)
		if b&0x80 == 0 {
			return n, nil
		}
	}
	return 0, fmt.Errorf("unterminated u32 LEB128")
}
func (r *reader) signed(width int) (uint64, error) {
	var n uint64
	for i := 0; i < (width+6)/7; i++ {
		b, e := r.byte()
		if e != nil {
			return 0, e
		}
		p := b & 0x7f
		remaining := width - 7*i
		if remaining < 7 {
			mask := byte(0x7f) &^ byte((1<<remaining)-1)
			upper := p & mask
			negative := p&(1<<(remaining-1)) != 0
			if (!negative && upper != 0) || (negative && upper != mask) {
				return 0, fmt.Errorf("invalid signed LEB128")
			}
		}
		n |= uint64(p) << uint(7*i)
		if b&0x80 == 0 {
			shift := uint(7 * (i + 1))
			if shift < 64 && b&0x40 != 0 {
				n |= ^uint64(0) << shift
			}
			if width == 32 {
				n = uint64(uint32(n))
			}
			return n, nil
		}
	}
	return 0, fmt.Errorf("unterminated signed LEB128")
}
func (r *reader) count(limit uint32) (uint32, error) {
	n, e := r.u32()
	if e == nil && n > limit {
		e = fmt.Errorf("count %d exceeds profile limit %d", n, limit)
	}
	return n, e
}
func (r *reader) name() (string, error) {
	n, e := r.u32()
	if e != nil {
		return "", e
	}
	b, e := r.take(n)
	if e != nil {
		return "", e
	}
	if !utf8.Valid(b) {
		return "", fmt.Errorf("invalid UTF-8 name")
	}
	return string(b), nil
}
func sameSignature(a, b signature) bool {
	if len(a.params) != len(b.params) || len(a.results) != len(b.results) {
		return false
	}
	for i := range a.params {
		if a.params[i] != b.params[i] {
			return false
		}
	}
	for i := range a.results {
		if a.results[i] != b.results[i] {
			return false
		}
	}
	return true
}

func (r *reader) singleType() (Type, error) {
	b, e := r.byte()
	if e != nil {
		return 0, e
	}
	if Type(b) != I32 && Type(b) != I64 && Type(b) != F32 && Type(b) != F64 {
		return 0, fmt.Errorf("unsupported value type 0x%x", b)
	}
	return Type(b), nil
}

func (r *reader) types(limit uint32) ([]Type, error) {
	n, e := r.count(limit)
	if e != nil {
		return nil, e
	}
	out := make([]Type, n)
	for i := range out {
		b, e := r.byte()
		if e != nil {
			return nil, e
		}
		if Type(b) != I32 && Type(b) != I64 && Type(b) != F32 && Type(b) != F64 {
			return nil, fmt.Errorf("unsupported value type 0x%x", b)
		}
		out[i] = Type(b)
	}
	return out, nil
}

// Decode validates the entire module before it can be instantiated. This first
// profile deliberately rejects imports, tables, globals, start functions,
// structured control flow, floats, WASI and all post-MVP proposals.
func Decode(data []byte) (*Module, error) {
	if len(data) > MaxModuleBytes {
		return nil, fmt.Errorf("wasm: module exceeds %d bytes", MaxModuleBytes)
	}
	if len(data) < 8 || binary.LittleEndian.Uint32(data) != 0x6d736100 || binary.LittleEndian.Uint32(data[4:]) != 1 {
		return nil, fmt.Errorf("wasm: expected WebAssembly binary version 1")
	}
	m := &Module{exports: map[string]export{}, max: maxPages}
	r := reader{data: data[8:]}
	last := byte(0)
	hasCode := false
	total := 0
	for r.pos < len(r.data) {
		id, e := r.byte()
		if e != nil {
			return nil, e
		}
		size, e := r.u32()
		if e != nil {
			return nil, fmt.Errorf("wasm: section size: %w", e)
		}
		payload, e := r.take(size)
		if e != nil {
			return nil, fmt.Errorf("wasm: section %d: %w", id, e)
		}
		if id == 0 {
			c := reader{data: payload}
			if _, e := c.name(); e != nil {
				return nil, fmt.Errorf("wasm: custom section: %w", e)
			}
			continue
		}
		if id > 11 || id <= last {
			return nil, fmt.Errorf("wasm: unknown, duplicate or unordered section %d", id)
		}
		last = id
		s := reader{data: payload}
		e = m.section(id, &s, &hasCode, &total)
		if e != nil {
			return nil, fmt.Errorf("wasm: section %d: %w", id, e)
		}
		if s.pos != len(s.data) {
			return nil, fmt.Errorf("wasm: trailing bytes in section %d", id)
		}
	}
	if !hasCode && len(m.functions) > 0 {
		return nil, fmt.Errorf("wasm: missing code section")
	}
	// Canonical type ids give indirect calls an equality check that survives
	// structural duplicates at different type indices.
	m.typeIDs = make([]uint32, len(m.types))
	next := uint32(0)
	for i := range m.types {
		id := uint32(0xffffffff)
		for j := 0; j < i; j++ {
			if sameSignature(m.types[i], m.types[j]) {
				id = m.typeIDs[j]
				break
			}
		}
		if id == 0xffffffff {
			id = next
			next++
		}
		m.typeIDs[i] = id
	}
	for name, e := range m.exports {
		if e.kind == 0 && uint64(e.index) >= uint64(len(m.imports)+len(m.functions)) {
			return nil, fmt.Errorf("wasm: export %q function index out of range", name)
		}
		if e.kind == 1 && (!m.table || e.index != 0) {
			return nil, fmt.Errorf("wasm: export %q table index out of range", name)
		}
		if e.kind == 2 && (!m.memory || e.index != 0) {
			return nil, fmt.Errorf("wasm: export %q memory index out of range", name)
		}
		if e.kind == 3 && uint64(e.index) >= uint64(len(m.globals)) {
			return nil, fmt.Errorf("wasm: export %q global index out of range", name)
		}
	}
	if m.hasStart {
		if uint64(m.startFn) >= uint64(len(m.imports)+len(m.functions)) {
			return nil, fmt.Errorf("wasm: start function index out of range")
		}
		if len(m.funcSignature(m.startFn).results) != 0 {
			return nil, fmt.Errorf("wasm: start function must have no results")
		}
	}
	return m, nil
}

// Exports returns every export entry sorted by name, with kind-specific
// signature/type details filled in.
func (m *Module) Exports() []ExportInfo {
	out := make([]ExportInfo, 0, len(m.exports))
	for name, e := range m.exports {
		info := ExportInfo{Name: name, Kind: e.kind, Index: e.index}
		switch e.kind {
		case 0:
			sig := m.funcSignature(e.index)
			info.Params = append([]Type(nil), sig.params...)
			info.Results = append([]Type(nil), sig.results...)
		case 3:
			g := m.globals[e.index]
			info.GlobalType = g.typ
			info.GlobalMut = g.mut
		}
		out = append(out, info)
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Name < out[j-1].Name; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}
func (m *Module) section(id byte, r *reader, hasCode *bool, total *int) error {
	switch id {
	case 1:
		n, e := r.count(maxItems)
		if e != nil {
			return e
		}
		for i := uint32(0); i < n; i++ {
			tag, e := r.byte()
			if e != nil {
				return e
			}
			if tag != 0x60 {
				return fmt.Errorf("expected function type")
			}
			p, e := r.types(16)
			if e != nil {
				return e
			}
			out, e := r.types(1)
			if e != nil {
				return e
			}
			m.types = append(m.types, signature{p, out})
		}
	case 2:
		n, e := r.count(maxItems)
		if e != nil {
			return e
		}
		for i := uint32(0); i < n; i++ {
			modName, e := r.name()
			if e != nil {
				return e
			}
			name, e := r.name()
			if e != nil {
				return e
			}
			kind, e := r.byte()
			if e != nil {
				return e
			}
			if kind != 0 {
				return fmt.Errorf("unsupported import kind %d", kind)
			}
			tidx, e := r.u32()
			if e != nil {
				return e
			}
			if uint64(tidx) >= uint64(len(m.types)) {
				return fmt.Errorf("import type index out of range")
			}
			m.imports = append(m.imports, importFunc{module: modName, name: name, typeIndex: tidx})
		}
	case 3:
		n, e := r.count(maxItems)
		if e != nil {
			return e
		}
		for i := uint32(0); i < n; i++ {
			idx, e := r.u32()
			if e != nil {
				return e
			}
			if uint64(idx) >= uint64(len(m.types)) {
				return fmt.Errorf("function type index out of range")
			}
			m.functions = append(m.functions, function{typeIndex: idx})
		}
	case 5:
		n, e := r.count(1)
		if e != nil {
			return e
		}
		if n == 0 {
			return nil
		}
		m.memory = true
		flags, e := r.byte()
		if e != nil {
			return e
		}
		if flags > 1 {
			return fmt.Errorf("unsupported memory limits")
		}
		m.min, e = r.count(maxPages)
		if e != nil {
			return e
		}
		if flags == 1 {
			m.max, e = r.count(maxPages)
			if e != nil {
				return e
			}
			if m.max < m.min {
				return fmt.Errorf("memory max smaller than min")
			}
		}
	case 6:
		n, e := r.count(maxItems)
		if e != nil {
			return e
		}
		for i := uint32(0); i < n; i++ {
			typ, e := r.singleType()
			if e != nil {
				return e
			}
			mut, e := r.byte()
			if e != nil {
				return e
			}
			if mut > 1 {
				return fmt.Errorf("unsupported global mutability %d", mut)
			}
			op, e := r.byte()
			if e != nil {
				return e
			}
			if op != 0x41 && op != 0x42 && op != 0x43 && op != 0x44 {
				return fmt.Errorf("unsupported global initializer")
			}
			if (op == 0x41 || op == 0x43) != (typ == I32 || typ == F32) {
				return fmt.Errorf("global initializer type mismatch")
			}
			var init uint64
			if op == 0x43 {
				raw, e := r.take(4)
				if e != nil {
					return e
				}
				init = uint64(binary.LittleEndian.Uint32(raw))
			} else if op == 0x44 {
				raw, e := r.take(8)
				if e != nil {
					return e
				}
				init = binary.LittleEndian.Uint64(raw)
			} else if op == 0x41 {
				v, e := r.signed(32)
				if e != nil {
					return e
				}
				init = uint64(uint32(v))
			} else {
				v, e := r.signed(64)
				if e != nil {
					return e
				}
				init = uint64(v)
			}
			end, e := r.byte()
			if e != nil {
				return e
			}
			if end != 0x0b {
				return fmt.Errorf("unsupported global initializer")
			}
			m.globals = append(m.globals, global{typ: typ, mut: mut == 1, init: init})
		}
	case 7:
		n, e := r.count(maxItems)
		if e != nil {
			return e
		}
		for i := uint32(0); i < n; i++ {
			name, e := r.name()
			if e != nil {
				return e
			}
			if _, ok := m.exports[name]; ok {
				return fmt.Errorf("duplicate export %q", name)
			}
			kind, e := r.byte()
			if e != nil {
				return e
			}
			if kind > 3 {
				return fmt.Errorf("unsupported export kind %d", kind)
			}
			idx, e := r.u32()
			if e != nil {
				return e
			}
			m.exports[name] = export{kind, idx}
		}
	case 8:
		idx, e := r.u32()
		if e != nil {
			return e
		}
		m.hasStart = true
		m.startFn = idx
	case 4:
		n, e := r.count(1)
		if e != nil {
			return e
		}
		if n == 0 {
			return nil
		}
		elemType, e := r.byte()
		if e != nil {
			return e
		}
		if elemType != 0x70 {
			return fmt.Errorf("unsupported table element type")
		}
		flags, e := r.byte()
		if e != nil {
			return e
		}
		if flags > 1 {
			return fmt.Errorf("unsupported table limits")
		}
		m.tmin, e = r.count(maxItems)
		if e != nil {
			return e
		}
		if flags == 1 {
			tmax, e := r.count(maxItems)
			if e != nil {
				return e
			}
			if tmax < m.tmin {
				return fmt.Errorf("table max smaller than min")
			}
		}
		m.table = true
	case 9:
		n, e := r.count(maxItems)
		if e != nil {
			return e
		}
		for i := uint32(0); i < n; i++ {
			flags, e := r.byte()
			if e != nil {
				return e
			}
			if flags != 0 {
				return fmt.Errorf("unsupported element segment kind")
			}
			op, e := r.byte()
			if e != nil {
				return e
			}
			if op != 0x41 {
				return fmt.Errorf("element offset must be i32.const")
			}
			off, e := r.signed(32)
			if e != nil {
				return e
			}
			end, e := r.byte()
			if e != nil {
				return e
			}
			if end != 0x0b {
				return fmt.Errorf("unterminated element offset")
			}
			fn, e := r.count(maxItems)
			if e != nil {
				return e
			}
			seg := elem{offset: uint32(off), funcs: make([]uint32, 0, fn)}
			for j := uint32(0); j < fn; j++ {
				fidx, e := r.u32()
				if e != nil {
					return e
				}
				if uint64(fidx) >= uint64(len(m.imports)+len(m.functions)) {
					return fmt.Errorf("element function index out of range")
				}
				seg.funcs = append(seg.funcs, fidx)
			}
			m.elems = append(m.elems, seg)
		}
	case 10:
		*hasCode = true
		n, e := r.count(maxItems)
		if e != nil {
			return e
		}
		if int(n) != len(m.functions) {
			return fmt.Errorf("function/code count mismatch")
		}
		for i := range m.functions {
			size, e := r.u32()
			if e != nil {
				return e
			}
			body, e := r.take(size)
			if e != nil {
				return e
			}
			if e = m.decodeFunction(i, body, total); e != nil {
				return fmt.Errorf("function %d: %w", i, e)
			}
		}
	case 11:
		n, e := r.count(maxItems)
		if e != nil {
			return e
		}
		for i := uint32(0); i < n; i++ {
			idx, e := r.u32()
			if e != nil {
				return e
			}
			if idx != 0 || !m.memory {
				return fmt.Errorf("active data requires memory zero")
			}
			op, e := r.byte()
			if e != nil {
				return e
			}
			if op != 0x41 {
				return fmt.Errorf("data offset must be i32.const")
			}
			off, e := r.signed(32)
			if e != nil {
				return e
			}
			end, e := r.byte()
			if e != nil {
				return e
			}
			if end != 0x0b {
				return fmt.Errorf("unterminated data offset")
			}
			size, e := r.u32()
			if e != nil {
				return e
			}
			b, e := r.take(size)
			if e != nil {
				return e
			}
			m.data = append(m.data, segment{uint32(off), append([]byte(nil), b...)})
		}
	default:
		return fmt.Errorf("section %d is unsupported by this profile", id)
	}
	return nil
}
