package main

import (
	"strings"
	"testing"
)

func TestComprehendQueryExpansion(t *testing.T) {
	const src = `m := import('macro-runtime')
 bad := [
  'comprehend(:some, x, [])'
  'comprehend(:some, _, [], true)'
  'comprehend(:every, 9, [], true)'
  'comprehend(:find_index, x, x, [], true)'
  'comprehend(:find_index, i, _, [], true)'
  'comprehend(:buffer_some, x, [], true, missing())'
  'comprehend(:buffer_every, _, [], true)'
  'comprehend(:buffer_find_index, i, i, [], true)'
  'comprehend(:buffer_find_index, 5, x, [], true)'
 ]
 bad |> import('std').map(fn(s) m.expandSource(s, 'test', []).type = :error)`
	want := "[" + strings.TrimSuffix(strings.Repeat("true, ", 9), ", ") + "]"
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != want {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}
