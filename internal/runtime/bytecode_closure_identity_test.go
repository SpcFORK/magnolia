package runtime

import (
	"strings"
	"testing"
)

func TestBytecodeClosureEqualityUsesInstanceIdentity(t *testing.T) {
	first := &closureVal{fnIdx: 3, parentScope: &vmScope{}}
	alias := first
	sameTemplate := &closureVal{fnIdx: 3, parentScope: first.parentScope}
	differentTemplate := &closureVal{fnIdx: 4, parentScope: first.parentScope}

	for _, tc := range []struct {
		name  string
		other Value
		want  bool
	}{
		{"same closure", first, true},
		{"alias", alias, true},
		{"same template and scope, different instance", sameTemplate, false},
		{"different template", differentTemplate, false},
		{"wildcard", empty, true},
		{"different type", null, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := first.Eq(tc.other); got != tc.want {
				t.Fatalf("first.Eq(%s) = %v, want %v", tc.name, got, tc.want)
			}
		})
	}
}

// std.map crosses the VM/tree-walker builtin boundary; returned closures must
// retain their identities when stored and compared back in either engine.
func TestBytecodeBridgedClosureIdentity(t *testing.T) {
	const src = `std := import('std')
fn make(n) fn() n
fns := std.map([7, 7], make)
first := fns.0
second := fns.1
alias := first
[first = alias, first = second, [first] == [alias], [first] == [second], first(), second()]`
	for _, bytecode := range []bool{false, true} {
		ctx := NewContext(t.TempDir())
		ctx.LoadBuiltins()
		var result Value
		var err error
		if bytecode {
			result, err = ctx.EvalBytecode(strings.NewReader(src))
		} else {
			result, err = ctx.Eval(strings.NewReader(src))
		}
		if err != nil {
			t.Fatalf("bytecode=%v: %v", bytecode, err)
		}
		if got, want := result.String(), "[true, false, true, false, 7, 7]"; got != want {
			t.Fatalf("bytecode=%v: got %s, want %s", bytecode, got, want)
		}
	}
}
