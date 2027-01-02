package runtime

import (
	"net"
	"testing"
)

func TestSocketListenerCloseReleasesAddressBeforeReturning(t *testing.T) {
	ctx := NewContext(t.TempDir())
	address := freeTCPAddress(t)
	callback := BuiltinFnValue{name: "test callback", fn: func([]Value) (Value, *runtimeError) { return null, nil }}
	listener, err := ctx.oakSocketListen([]Value{MakeString(address), callback})
	if err != nil {
		t.Fatal(err)
	}
	closeFn, ok := listener.(BuiltinFnValue)
	if !ok {
		t.Fatalf("listen returned %v", listener)
	}
	if _, err := closeFn.fn(nil); err != nil {
		t.Fatal(err)
	}
	next, err2 := net.Listen("tcp", address)
	if err2 != nil {
		t.Fatalf("address still in use after close returned: %v", err2)
	}
	next.Close()
	ctx.Wait()
}
