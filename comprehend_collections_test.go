package main

import (
	"strings"
	"testing"
)

func TestComprehendCollectionExpansion(t *testing.T) {
	const src = `m := import('macro-runtime')
 bad := [
  'comprehend(:array_indexed, x, x, [], true, x)'
  'comprehend(:array_indexed, _, x, [], true, x)'
  'comprehend(:array_indexed, i, x, [], true)'
  'comprehend(:zip, x, x, [], [], true, x)'
  'comprehend(:zip, x, 1, [], [], true, x)'
  'comprehend(:zip, x, y, [], [], true)'
  'comprehend(:flat_map, _, [], true, [])'
  'comprehend(:flat_map, x, [], true)'
 ]
 bad |> import('std').map(fn(s) m.expandSource(s, 'test', []).type = :error)`
	want := "[" + strings.TrimSuffix(strings.Repeat("true, ", 8), ", ") + "]"
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != want {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestComprehendCollectionValues(t *testing.T) {
	const src = `
a := comprehend(:flat_map, x, [1], true, [_, ?, [3]])
b := comprehend(:array_indexed, i, x, [1, 2], false, missing())
c := comprehend(:zip, x, y, [1], [2], false, missing())
[type(a.0), type(a.1), a.(2).(0), len(b), len(c)]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[:empty, :null, 3, 0, 0]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}
