package runtime

import "testing"

func TestBytecodeBuiltinTypeManagedValues(t *testing.T) {
	vm := &VM{}
	for _, tc := range []struct {
		value Value
		want  AtomValue
	}{
		{BufValue{Data: []byte{1}}, "buf"},
		{PointerValue(123), "pointer"},
		{ClassValue{}, "function"},
	} {
		got, err := vm.callBuiltin(2, []Value{tc.value})
		if err != nil || got != tc.want {
			t.Fatalf("type(%T): got %v, err %v, want %v", tc.value, got, err, tc.want)
		}
	}
}
