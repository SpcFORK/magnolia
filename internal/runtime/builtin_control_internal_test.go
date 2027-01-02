package runtime

import (
	"strings"
	"testing"
)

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
