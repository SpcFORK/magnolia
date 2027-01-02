package runtime

import (
	"fmt"
	"strings"
	"testing"
)

// minimalWasm assembles a tiny binary module from raw section bytes.
func minimalWasm(typeBody, funcBody, exportBody, codeBody []byte) string {
	var b []byte
	b = append(b, 0, 97, 115, 109, 1, 0, 0, 0)
	sec := func(id byte, body []byte) {
		b = append(b, id, byte(len(body)))
		b = append(b, body...)
	}
	sec(1, typeBody)
	sec(3, funcBody)
	sec(7, exportBody)
	sec(10, codeBody)
	return string(b)
}

var wasm42 = minimalWasm(
	[]byte{1, 0x60, 0, 1, 0x7f},            // () -> i32
	[]byte{1, 0},                           // one function
	[]byte{1, 4, 'm', 'a', 'i', 'n', 0, 0}, // export "main"
	[]byte{1, 4, 0, 0x41, 42, 0x0b},        // i32.const 42
)

var wasmAdd = minimalWasm(
	[]byte{1, 0x60, 2, 0x7f, 0x7f, 1, 0x7f}, // (i32, i32) -> i32
	[]byte{1, 0},
	[]byte{1, 3, 'a', 'd', 'd', 0, 0},             // export "add"
	[]byte{1, 7, 0, 0x20, 0, 0x20, 1, 0x6a, 0x0b}, // local.get 0, local.get 1, i32.add
)

var wasmI64 = minimalWasm(
	[]byte{1, 0x60, 1, 0x7e, 1, 0x7e}, // (i64) -> i64
	[]byte{1, 0},
	[]byte{1, 4, 'm', 'a', 'i', 'n', 0, 0},
	[]byte{1, 4, 0, 0x20, 0, 0x0b}, // identity
)

func errText(t *testing.T, v Value) string {
	t.Helper()
	obj, ok := v.(ObjectValue)
	if !ok {
		t.Fatalf("expected error object, got %s", v)
	}
	if obj["type"] != AtomValue("error") {
		t.Fatalf("expected error object, got %s", v)
	}
	msg, _ := obj["error"].(*StringValue)
	return msg.stringContent()
}

func callHost(t *testing.T, c *Context, name string, args ...Value) Value {
	t.Helper()
	fn, rerr := c.scope.get(name)
	if rerr != nil || fn == nil {
		t.Fatalf("builtin %s not registered: %v", name, rerr)
	}
	builtin, ok := fn.(BuiltinFnValue)
	if !ok {
		t.Fatalf("%s is not a builtin: %s", name, fn)
	}
	res, rerr := builtin.fn(args)
	if rerr != nil {
		t.Fatalf("%s: %v", name, rerr)
	}
	return res
}

func TestWasmHostBuiltins(t *testing.T) {
	c := NewContext(".")
	c.LoadBuiltins()

	mod := callHost(t, &c, "___wasm_compile", MakeString(wasm42))
	results := callHost(t, &c, "___wasm_call", mod, MakeString("main"), MakeList())
	list, ok := results.(*ListValue)
	if !ok || len(*list) != 1 || (*list)[0] != IntValue(42) {
		t.Fatalf("expected [42], got %s", results)
	}

	exports := callHost(t, &c, "___wasm_exports", mod)
	el, ok := exports.(*ListValue)
	if !ok || len(*el) != 1 {
		t.Fatalf("expected one export, got %s", exports)
	}
	if name, ok := (*el)[0].(*StringValue); !ok || name.stringContent() != "main" {
		t.Fatalf("expected [main], got %s", exports)
	}

	add := callHost(t, &c, "___wasm_compile", MakeString(wasmAdd))
	results = callHost(t, &c, "___wasm_call", add, MakeString("add"), MakeList(IntValue(20), IntValue(22)))
	if list, ok = results.(*ListValue); !ok || len(*list) != 1 || (*list)[0] != IntValue(42) {
		t.Fatalf("expected [42], got %s", results)
	}
	results = callHost(t, &c, "___wasm_call", add, MakeString("add"), MakeList(IntValue(-20), IntValue(-22)))
	if list, ok = results.(*ListValue); !ok || (*list)[0] != IntValue(-42) {
		t.Fatalf("expected [-42], got %s", results)
	}

	i64mod := callHost(t, &c, "___wasm_compile", MakeString(wasmI64))
	big := IntValue(1) << 40
	results = callHost(t, &c, "___wasm_call", i64mod, MakeString("main"), MakeList(big))
	if list, ok = results.(*ListValue); !ok || (*list)[0] != big {
		t.Fatalf("expected i64 passthrough, got %s", results)
	}
	results = callHost(t, &c, "___wasm_call", i64mod, MakeString("main"), MakeList(IntValue(-5)))
	if list, ok = results.(*ListValue); !ok || (*list)[0] != IntValue(-5) {
		t.Fatalf("expected -5, got %s", results)
	}

	// Engine-owned handles: child contexts share the registry.
	child := c.ChildContext(".")
	child.LoadBuiltins()
	results = callHost(t, &child, "___wasm_call", add, MakeString("add"), MakeList(IntValue(1), IntValue(2)))
	if list, ok = results.(*ListValue); !ok || (*list)[0] != IntValue(3) {
		t.Fatalf("child context lost engine module: %s", results)
	}

	// Free is permanent for every context sharing the engine.
	if freed := callHost(t, &c, "___wasm_free", add); freed != null {
		t.Fatalf("expected null from free, got %s", freed)
	}
	// Freed handles are runtime errors for every context sharing the engine.
	fnv, _ := child.scope.get("___wasm_call")
	_, rerr := fnv.(BuiltinFnValue).fn([]Value{add, MakeString("add"), MakeList()})
	if rerr == nil || !strings.Contains(rerr.reason, "not available") {
		t.Fatalf("expected freed module to be unavailable from child, got %v", rerr)
	}
}

func TestWasmHostErrors(t *testing.T) {
	c := NewContext(".")
	c.LoadBuiltins()

	res := callHost(t, &c, "___wasm_compile", MakeString("not wasm"))
	if !strings.Contains(errText(t, res), "WebAssembly binary") {
		t.Fatalf("expected binary rejection, got %s", res)
	}

	res = callHost(t, &c, "___wasm_compile", MakeString(wasm42[:20]))
	if !strings.Contains(errText(t, res), "wasm") {
		t.Fatalf("expected truncated rejection, got %s", res)
	}

	mod := callHost(t, &c, "___wasm_compile", MakeString(wasmAdd))

	res = callHost(t, &c, "___wasm_call", mod, MakeString("add"), MakeList(IntValue(1)))
	if !strings.Contains(errText(t, res), "expects 2") {
		t.Fatalf("expected arity error, got %s", res)
	}

	res = callHost(t, &c, "___wasm_call", mod, MakeString("add"), MakeList(IntValue(1), MakeString("x")))
	if !strings.Contains(errText(t, res), "must be an integer") {
		t.Fatalf("expected argument type error, got %s", res)
	}

	res = callHost(t, &c, "___wasm_call", mod, MakeString("nope"), MakeList())
	if !strings.Contains(errText(t, res), "no exported function") {
		t.Fatalf("expected missing export error, got %s", res)
	}

	// Handle lookups fail as runtime errors, consistent with the ws_* builtins.
	fnv, _ := c.scope.get("___wasm_call")
	wasmCall := fnv.(BuiltinFnValue).fn
	_, rerr := wasmCall([]Value{ObjectValue{"type": AtomValue("wasm"), "id": IntValue(99)}, MakeString("main"), MakeList()})
	if rerr == nil || !strings.Contains(rerr.reason, "not available") {
		t.Fatalf("expected unknown handle runtime error, got %s / %v", res, rerr)
	}
	_, rerr = wasmCall([]Value{ObjectValue{"type": MakeString("wasm"), "id": IntValue(0)}, MakeString("main"), MakeList()})
	if rerr == nil || !strings.Contains(rerr.reason, "must be a wasm module") {
		t.Fatalf("expected atom type runtime error, got %v", rerr)
	}

	if _, _, rerr := c.getWasmModule(mod, "___wasm_call"); rerr != nil {
		t.Fatalf("valid handle rejected: %v", rerr)
	}
}

func TestWasmHostFuel(t *testing.T) {
	c := NewContext(".")
	c.LoadBuiltins()
	// (func loop (br 0)) — runs until the shared fuel budget is exhausted.
	endless := minimalWasm(
		[]byte{1, 0x60, 0, 0},
		[]byte{1, 0},
		[]byte{1, 4, 'm', 'a', 'i', 'n', 0, 0},
		[]byte{1, 7, 0, 0x03, 0x40, 0x0c, 0, 0x0b, 0x0b},
	)
	mod := callHost(t, &c, "___wasm_compile", MakeString(endless))
	res := callHost(t, &c, "___wasm_call", mod, MakeString("main"), MakeList())
	if !strings.Contains(errText(t, res), "budget") {
		t.Fatalf("expected fuel exhaustion, got %s", res)
	}
}

func TestWasmHostFloatArgs(t *testing.T) {
	c := NewContext(".")
	c.LoadBuiltins()

	// (func (param f32 f32) (result f64) promote both, add)
	add := minimalWasm(
		[]byte{1, 0x60, 2, 0x7d, 0x7d, 1, 0x7c},
		[]byte{1, 0},
		[]byte{1, 3, 'a', 'd', 'd', 0, 0},
		[]byte{1, 9, 0, 0x20, 0, 0xbb, 0x20, 1, 0xbb, 0xa0, 0x0b},
	)
	mod := callHost(t, &c, "___wasm_compile", MakeString(add))
	results := callHost(t, &c, "___wasm_call", mod, MakeString("add"), MakeList(FloatValue(1.5), FloatValue(2.5)))
	list, ok := results.(*ListValue)
	if !ok || len(*list) != 1 {
		t.Fatalf("expected one result, got %s", results)
	}
	if f, ok := (*list)[0].(FloatValue); !ok || f != 4.0 {
		t.Fatalf("expected 4.0, got %s", results)
	}

	// Integer args for a float param must be rejected.
	res := callHost(t, &c, "___wasm_call", mod, MakeString("add"), MakeList(IntValue(1), IntValue(2)))
	if !strings.Contains(errText(t, res), "must be a float") {
		t.Fatalf("expected float arg error, got %s", res)
	}
}

func TestWasmHostImportsAndInstances(t *testing.T) {
	c := NewContext(".")
	c.LoadBuiltins()

	// (import "host" "add" (func (param i32 i32) (result i32)))
	// (func (export "main") (param i32) (result i32)
	//   local.get 0; i32.const 40; call 0)
	var importBin string
	{
		var b []byte
		b = append(b, 0, 97, 115, 109, 1, 0, 0, 0)
		sec := func(id byte, body []byte) {
			b = append(b, id, byte(len(body)))
			b = append(b, body...)
		}
		sec(1, []byte{2, 0x60, 2, 0x7f, 0x7f, 1, 0x7f, 0x60, 1, 0x7f, 1, 0x7f})
		sec(2, []byte{1, 4, 'h', 'o', 's', 't', 3, 'a', 'd', 'd', 0, 0})
		sec(3, []byte{1, 1})
		sec(5, []byte{1, 0, 1})
		sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 1})
		body := []byte{0, 0x20, 0, 0x41, 40, 0x10, 0, 0x0b}
		sec(10, append(append([]byte{1}, byte(len(body))), body...))
		importBin = string(b)
	}

	mod := callHost(t, &c, "___wasm_compile", MakeString(importBin))

	// Missing host function is a runtime error object.
	res := callHost(t, &c, "___wasm_instantiate", mod, ObjectValue{})
	if !strings.Contains(errText(t, res), "no host function") {
		t.Fatalf("expected missing-host error, got %s", res)
	}

	// Magnolia function as the host implementation: called synchronously.
	addFn := BuiltinFnValue{name: "magAdd", fn: func(args []Value) (Value, *runtimeError) {
		a, _ := args[0].(IntValue)
		bv, _ := args[1].(IntValue)
		return IntValue(a + bv), nil
	}}
	c.scope.put("magAdd", addFn)

	inst := callHost(t, &c, "___wasm_instantiate", mod, ObjectValue{"host.add": addFn})
	if instObj, ok := inst.(ObjectValue); !ok || instObj["type"] != AtomValue("wasm-instance") {
		t.Fatalf("expected instance handle, got %s", inst)
	}

	results := callHost(t, &c, "___wasm_call", inst, MakeString("main"), MakeList(IntValue(2)))
	list, ok := results.(*ListValue)
	if !ok || len(*list) != 1 || (*list)[0] != IntValue(42) {
		t.Fatalf("persistent instance via Magnolia host fn: %s", results)
	}

	// Memory survives across calls on a persistent instance.
	callHost(t, &c, "___wasm_mem_write", inst, IntValue(16), MakeString("hello"))
	mem := callHost(t, &c, "___wasm_mem_read", inst, IntValue(16), IntValue(5))
	if s, ok := mem.(*StringValue); !ok || s.stringContent() != "hello" {
		t.Fatalf("mem roundtrip: %s", mem)
	}

	// Out-of-bounds read is an error object.
	res = callHost(t, &c, "___wasm_mem_read", inst, IntValue(1<<30), IntValue(8))
	if !strings.Contains(errText(t, res), "out of bounds") {
		t.Fatalf("expected OOB read error, got %s", res)
	}

	// State reports both modules and instances.
	state := callHost(t, &c, "___wasm_state")
	stateObj := state.(ObjectValue)
	if stateObj["instances"] != IntValue(1) {
		t.Fatalf("unexpected state: %s", state)
	}

	// Free invalidates the instance handle engine-wide.
	if res := callHost(t, &c, "___wasm_free_instance", inst); res != null {
		t.Fatalf("expected null from free instance, got %s", res)
	}
	fnv, _ := c.scope.get("___wasm_call")
	_, rerr := fnv.(BuiltinFnValue).fn([]Value{inst, MakeString("main"), MakeList()})
	if rerr == nil || !strings.Contains(rerr.reason, "not available") {
		t.Fatalf("expected freed instance runtime error, got %v", rerr)
	}

	// Host functions that return floats and take i64s round-trip correctly.
	var fbin string
	{
		var b []byte
		b = append(b, 0, 97, 115, 109, 1, 0, 0, 0)
		sec := func(id byte, body []byte) {
			b = append(b, id, byte(len(body)))
			b = append(b, body...)
		}
		// (import "host" "scale" (func (param i64 f64) (result f64)))
		sec(1, []byte{2, 0x60, 2, 0x7e, 0x7c, 1, 0x7c, 0x60, 0, 1, 0x7c})
		sec(2, []byte{1, 4, 'h', 'o', 's', 't', 5, 's', 'c', 'a', 'l', 'e', 0, 0})
		sec(3, []byte{1, 1})
		sec(5, []byte{1, 0, 1})
		sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 1})
		body := []byte{0, 0x42, 10, 0x44, 0, 0, 0, 0, 0, 0, 0, 0x40, 0x10, 0, 0x0b}
		sec(10, append(append([]byte{1}, byte(len(body))), body...))
		fbin = string(b)
	}
	scaleMod := callHost(t, &c, "___wasm_compile", MakeString(fbin))
	scaleFn := BuiltinFnValue{name: "magScale", fn: func(args []Value) (Value, *runtimeError) {
		i, _ := args[0].(IntValue)
		f, _ := args[1].(FloatValue)
		return FloatValue(float64(f) * float64(i)), nil
	}}
	res = callHost(t, &c, "___wasm_instantiate", scaleMod, ObjectValue{"host.scale": scaleFn})
	if strings.Contains(fmt.Sprint(res), "error") {
		t.Fatalf("float/i64 host instantiation failed: %s", res)
	}
	// (main) i64.const 10; f64.const 2.0; call 0 -> scale(10, 2.0) = 20
	results = callHost(t, &c, "___wasm_call", res, MakeString("main"), MakeList())
	if list, ok = results.(*ListValue); !ok || len(*list) != 1 || (*list)[0] != FloatValue(20) {
		t.Fatalf("i64/f64 host conversion: %s", results)
	}
}
