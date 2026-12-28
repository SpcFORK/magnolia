package main

import (
	"strings"
	"testing"
)

func TestComprehendFoldExpansion(t *testing.T) {
	const src = `m := import('macro-runtime')
 bad := [
  'comprehend(:reduce, a, x, [], 0)'
  'comprehend(:scan, a, x, [], 0, a, missing())'
  'comprehend(:reduce, a, a, [], 0, a)'
  'comprehend(:scan, _, x, [], 0, x)'
  'comprehend(:reduce, a, 2, [], 0, a)'
 ]
 bad |> import('std').map(fn(s) m.expandSource(s, 'test', []).type = :error)`
	want := "[" + strings.TrimSuffix(strings.Repeat("true, ", 5), ", ") + "]"
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != want {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}
