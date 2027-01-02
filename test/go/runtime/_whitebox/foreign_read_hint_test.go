package runtime

import (
	"fmt"
	"strings"
	"testing"
)

// Drive the actual bounded reader with a fake file whose stat length can be
// stale and whose reads can be short. This verifies that the hint is never
// trusted as EOF or a size boundary.
func TestForeignReadSizeHint(t *testing.T) {
	source, ok := stdlibSource("foreign-files")
	if !ok {
		t.Fatal("foreign-files not embedded")
	}
	cases := []struct {
		name                string
		hint                Value
		content             string
		short               int
		wantType            AtomValue
		wantFirst, wantLast int
	}{
		{"small", IntValue(3), "abc", 0, "ok", 4, 1},
		{"empty", IntValue(0), "", 0, "ok", 1, 1},
		{"grew after stat", IntValue(0), strings.Repeat("x", 70000), 0, "ok", 1, 65536},
		{"stale overestimate", IntValue(200), "abc", 0, "ok", 201, 198},
		{"unknown hint and short reads", null, "abcdef", 2, "ok", 65536, 65536},
		{"exact limit", IntValue(1048576), strings.Repeat("x", 1048576), 0, "ok", 65536, 1},
		{"limit plus one", IntValue(1048576), strings.Repeat("x", 1048577), 0, "error", 65536, 1},
	}
	for _, bytecode := range []bool{false, true} {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%s/bytecode=%v", tc.name, bytecode), func(t *testing.T) {
				ctx := NewContextWithCwd()
				ctx.LoadBuiltins()
				var reads []int
				closed := 0
				ctx.LoadFunc("stat", func([]Value) (Value, *runtimeError) {
					return ObjectValue{"type": AtomValue("data"), "data": ObjectValue{"len": tc.hint, "dir": BoolValue(false)}}, nil
				})
				ctx.LoadFunc("open", func([]Value) (Value, *runtimeError) {
					return ObjectValue{"type": AtomValue("file"), "fd": IntValue(1)}, nil
				})
				ctx.LoadFunc("close", func([]Value) (Value, *runtimeError) { closed++; return ObjectValue{"type": AtomValue("end")}, nil })
				ctx.LoadFunc("read", func(args []Value) (Value, *runtimeError) {
					offset, count := int(args[1].(IntValue)), int(args[2].(IntValue))
					reads = append(reads, count)
					end := offset + count
					if tc.short > 0 && end > offset+tc.short {
						end = offset + tc.short
					}
					if end > len(tc.content) {
						end = len(tc.content)
					}
					if offset > len(tc.content) {
						offset = len(tc.content)
					}
					return ObjectValue{"type": AtomValue("data"), "data": MakeString(tc.content[offset:end])}, nil
				})
				eval := ctx.Eval
				if bytecode {
					eval = ctx.EvalBytecode
				}
				value, err := eval(strings.NewReader(source + "\nreadBounded('ignored')\n"))
				if err != nil {
					t.Fatal(err)
				}
				result := value.(ObjectValue)
				if result["type"] != tc.wantType {
					t.Fatalf("got %v", value)
				}
				if tc.wantType == "ok" && result["value"].(*StringValue).stringContent() != tc.content {
					t.Fatal("content changed")
				}
				if len(reads) == 0 || reads[0] != tc.wantFirst || reads[len(reads)-1] != tc.wantLast || closed != 1 {
					t.Fatalf("reads %v, closed %d; expected first %d, last %d, closed once", reads, closed, tc.wantFirst, tc.wantLast)
				}
			})
		}
	}
}
