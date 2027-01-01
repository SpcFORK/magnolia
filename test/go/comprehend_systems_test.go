package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestComprehendSystemsErrors(t *testing.T) {
	many := "[" + strings.Repeat("[1,1],", 129) + "]"
	src := `m := import('macro-runtime')
 bad := [
  'comprehend(:buffer, x, [], true)'
  'comprehend(:buffer_indexed, x, x, buf(2), true, x)'
  'comprehend(:buffer_indexed, _, x, buf(2), true, x)'
  'comprehend(:repeat, _, 3, 1)'
  'comprehend(:repeat, i, 3)'
  'comprehend(:buffer_get, buf(1))'
  'comprehend(:buffer_set, buf(1), 0)'
  'comprehend(:block, items)'
  'comprehend(:case, 1, x, 2)'
  'comprehend(:case, 1, [[1]], 2)'
  'comprehend(:case, 1, [[_, 3]], 2)'
  ` + oakQuote(fmt.Sprintf("comprehend(:case, 1, %s, 2)", many)) + `
 ]
 errors := bad |> import('std').map(fn(s) m.expandSource(s, 'test', []).type = :error)
 errors`
	want := "[" + strings.TrimSuffix(strings.Repeat("true, ", 12), ", ") + "]"
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != want {
			t.Fatalf("bytecode=%v: got %s", bc, got)
		}
	}
}
