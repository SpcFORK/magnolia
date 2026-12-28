package main

import (
	"strings"
	"testing"
)

func TestBuiltinControlMacros(t *testing.T) {
	const source = `
std := import('std')
seen := []
fn event(x) { seen << x, x }
selected := match(event(:b), [[:a, event(1)], [:b, event(2)], [:b, event(3)]], event(4))
absent := match(:missing, [[:x, event(5)]], event(6))
validated := validate({ name: 'Ada', health: 5, extra: true }, { name: [:string, :required], health: [:int, :required, [:min, 0]], level: [:int, [:default, 1]] })
passed := guard(validated, p, p.health + p.level)
failed := guard({ type: :error, error: 'bad' }, p, event(99))
invalid := guard(3, p, event(100))
resource := with_resource({ type: :ok, value: 8 }, h, { seen << h, { type: :error, error: 'body' } }, seen << (h + 1))
acquireError := with_resource({ type: :error, error: 'no' }, h, event(101), event(102))
m := state_machine('closed', ['closed', 'open'], [['closed', 'open', 'open'], ['open', 'close', 'closed']])
layout := binary_layout([['version', :u8], ['length', :u16, :little_endian], ['count', :u32, :big_endian]])
packed := layout.encode({ version: 7, length: 4660, count: 305419896 })
unpacked := layout.decode(packed.value)
[
 selected = 2, absent = 6, seen == [:b, 2, 6, 8, 9],
 validated.type = :ok, validated.value.name = 'Ada', validated.value.level = 1, validated.value.extra,
 passed = 6, failed.error = 'bad', invalid.type = :error, resource.error = 'body', acquireError.error = 'no',
 m.initial = 'closed', m.step('closed', 'open') = 'open', m.step('open', 'other') = 'open',
 layout.size = 7, bits(packed.value) == [7, 52, 18, 18, 52, 86, 120], unpacked.value.length = 4660, unpacked.value.count = 305419896,
 layout.decode(bits([1])).type = :error, layout.encode({version: 256}).type = :error,
 validate({ health: -1 }, { health: [:int, [:min, 0]] }).type = :error,
 validate({}, { health: [:int, :required] }).type = :error,
 validate({ health: '5' }, { health: [:int] }).type = :error,
 validate({}, { health: [:int, :required, [:default, 2]] }).type = :error,
 validate({}, { health: [:string, [:min, 1]] }).type = :error,
 validate({}, { health: [:int, [:min, 10], [:max, 1]] }).type = :error
]`
	want := "[" + strings.TrimSuffix(strings.Repeat("true, ", 27), ", ") + "]"
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, source, bc).String(); got != want {
			t.Fatalf("bytecode=%v got %s want %s", bc, got, want)
		}
	}
}

func TestBuiltinControlRejectsMalformedForms(t *testing.T) {
	bad := []string{
		`match(1, [[thing, 4]], 5)`, `match(1, [[1]], 5)`, `guard({type: :ok}, 1, 2)`,
		`with_resource(1, _, 2, 3)`, `validate(1)`,
		`state_machine('a', ['a', 'a'], [])`, `state_machine('a', ['a'], [['a', 'x', 'missing']])`,
		`state_machine('a', ['a'], [['a', 'x', 'a'], ['a', 'x', 'a']])`,
		`state_machine('a', states, [])`, `binary_layout([['n', :u32]])`,
		`binary_layout([['x', :u8], ['x', :u8]])`, `binary_layout([['__proto__', :u8]])`,
		`binary_layout(fields)`,
	}
	for _, bc := range []bool{false, true} {
		for _, src := range bad {
			ctx := NewContext(t.TempDir())
			ctx.LoadBuiltins()
			eval := ctx.Eval
			if bc {
				eval = ctx.EvalBytecode
			}
			if _, err := eval(strings.NewReader(src)); err == nil {
				t.Fatalf("bytecode=%v accepted %s", bc, src)
			}
		}
	}
}

func TestBuiltinControlPropertyAndOverride(t *testing.T) {
	for _, bc := range []bool{false, true} {
		ctx := NewContext(t.TempDir())
		ctx.LoadBuiltins()
		eval := ctx.Eval
		if bc {
			eval = ctx.EvalBytecode
		}
		if got, err := eval(strings.NewReader(`o := { match: fn(x) x + 1, validate: fn(x) x + 2 }
[o.match(2), o.validate(2)]`)); err != nil || got.String() != "[3, 4]" {
			t.Fatalf("bc=%v: %v %v", bc, got, err)
		}
		if _, err := eval(strings.NewReader(`mc match(_) '42'`)); err != nil {
			t.Fatal(err)
		}
		if got, err := eval(strings.NewReader(`match(1)`)); err != nil || !got.Eq(IntValue(42)) {
			t.Fatalf("bc=%v: %v %v", bc, got, err)
		}
	}
}

func TestBuiltinControlVirtualAndBytecode(t *testing.T) {
	source := `a := match(2, [[1, 'one'], [2, 'two']], 'none')
b := guard({type: :ok, value: 5}, x, x + 1)
c := binary_layout([['n', :u8]])
d := c.encode({n: 7})
m := state_machine('x', ['x', 'y'], [['x', 'go', 'y']])
v := validate({n: 4}, {n: [:int, [:min, 1]]})
r := with_resource({type: :ok, value: 8}, handle, handle + 2, handle)
[a, b, d.type, m.step('x', 'go'), v.value.n, r]`
	script := `v := import('Virtual').createVM()
s := ` + oakQuote(source) + `
[v.run(s), v.runBytecode(s, { sync: true })]`
	for _, bc := range []bool{false, true} {
		got := evalInstaller(t, script, bc).String()
		if got != "[['two', 6, :ok, 'y', 4, 10], ['two', 6, :ok, 'y', 4, 10]]" {
			t.Fatalf("host bytecode=%v: %s", bc, got)
		}
	}
}

func TestBuiltinControlBinaryBoundariesAndValidationCopy(t *testing.T) {
	const src = `
input := { name: 'A', extra: { value: 1 } }
valid := validate(input, { name: [:string, :required], level: [:int, [:default, 3]] })
format := binary_layout([['a', :u8], ['b', :u16, :big_endian], ['c', :u32, :little_endian]])
encoded := format.encode({ a: 255, b: 65535, c: 4294967295 })
decoded := format.decode(encoded.value)
[
 valid.type = :ok, valid.value.level = 3, input.level = ?, valid.value.extra = input.extra,
 format.size = 7, bits(encoded.value) == [255,255,255,255,255,255,255],
 decoded.value.a = 255, decoded.value.b = 65535, decoded.value.c = 4294967295,
 format.encode({ a: -1, b: 0, c: 0 }).type = :error,
 format.encode({ a: 0, b: 65536, c: 0 }).type = :error,
 format.encode({ a: 0, b: 0, c: 4294967296 }).type = :error,
 format.decode(bits([0,0,0,0,0,0,0,0])).type = :error,
 validate({}, { '__proto__': [:int] }).type = :error,
 match(?, [[?, 'null']], 'bad') = 'null'
]`
	want := "[" + strings.TrimSuffix(strings.Repeat("true, ", 15), ", ") + "]"
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != want {
			t.Fatalf("bytecode=%v got %s want %s", bc, got, want)
		}
	}
}
