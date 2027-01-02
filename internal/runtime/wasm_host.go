package runtime

// Magnolia-facing host surface for Magnolia's own Wasm engine. Compiled modules
// are engine-owned runtime state keyed by stable integer handles, mirroring the
// connection registries; nothing is global. The in-process engine decodes,
// validates and executes — no external toolchain, browser or runtime is used.

import (
	"fmt"
	"math"

	"github.com/spcfork/magnolia/internal/wasm"
)

func wasmModuleObj(id int64) ObjectValue {
	return ObjectValue{
		"type": AtomValue("wasm"),
		"id":   IntValue(id),
	}
}

// valueAsFloat extracts a float from a Magnolia number value.
func valueAsFloat(v Value) (float64, bool) {
	switch n := v.(type) {
	case IntValue:
		return float64(n), true
	case FloatValue:
		return float64(n), true
	}
	return 0, false
}

// valueAsInt extracts an integer from a Magnolia number value.
func valueAsInt(v Value) int64 {
	switch n := v.(type) {
	case IntValue:
		return int64(n)
	case FloatValue:
		return int64(n)
	}
	return 0
}

func wasmInstanceObj(id int64) ObjectValue {
	return ObjectValue{
		"type": AtomValue("wasm-instance"),
		"id":   IntValue(id),
	}
}

// getWasmHandle accepts either a compiled-module handle (fresh instance per
// call) or a persistent-instance handle created by ___wasm_instantiate.
func (c *Context) getWasmHandle(arg Value, fnName string) (*wasm.Module, *wasm.Instance, int64, bool, *runtimeError) {
	modObj, ok := arg.(ObjectValue)
	if !ok {
		return nil, nil, 0, false, &runtimeError{
			reason: fmt.Sprintf("First argument to %s must be a wasm module or instance, got %s", fnName, arg),
		}
	}

	typeVal, ok := modObj["type"].(AtomValue)
	if !ok {
		return nil, nil, 0, false, &runtimeError{
			reason: fmt.Sprintf("First argument to %s must be a wasm module or instance, got %s", fnName, arg),
		}
	}

	id, ok := modObj["id"].(IntValue)
	if !ok {
		return nil, nil, 0, false, &runtimeError{
			reason: fmt.Sprintf("Wasm handle %s is malformed", arg),
		}
	}

	c.eng.wasmLock.Lock()
	defer c.eng.wasmLock.Unlock()
	switch typeVal {
	case AtomValue("wasm"):
		mod, ok := c.eng.wasmMods[int64(id)]
		if !ok {
			return nil, nil, 0, false, &runtimeError{
				reason: fmt.Sprintf("Wasm module %s is not available", arg),
			}
		}
		return mod, nil, int64(id), false, nil
	case AtomValue("wasm-instance"):
		inst, ok := c.eng.wasmInsts[int64(id)]
		if !ok {
			return nil, nil, 0, false, &runtimeError{
				reason: fmt.Sprintf("Wasm instance %s is not available", arg),
			}
		}
		return inst.Module(), inst, int64(id), true, nil
	}
	return nil, nil, 0, false, &runtimeError{
		reason: fmt.Sprintf("First argument to %s must be a wasm module or instance, got %s", fnName, arg),
	}
}

// wasmHostFuncs binds a Magnolia object {"module.name": fn} to every function
// import the module declares. Host calls run synchronously through the
// context; a Magnolia runtime error inside the host function becomes a Wasm
// trap with the same message.
func (c *Context) wasmHostFuncs(mod *wasm.Module, importsValue Value) (map[string]wasm.HostFunc, *runtimeError) {
	declared := mod.Imports()
	hosts := map[string]wasm.HostFunc{}
	if len(declared) == 0 {
		if importsValue == nil || importsValue == null {
			return hosts, nil
		}
		if obj, ok := importsValue.(ObjectValue); !ok || len(obj) != 0 {
			return nil, &runtimeError{
				reason: "wasm module declares no imports; the imports argument must be omitted or an empty object",
			}
		}
		return hosts, nil
	}
	obj, ok := importsValue.(ObjectValue)
	if !ok {
		return nil, &runtimeError{
			reason: fmt.Sprintf("wasm module declares %d imports; the imports argument must be an object keyed by %q", len(declared), declared[0].Module+"."+declared[0].Name),
		}
	}
	for _, imp := range declared {
		key := imp.Module + "." + imp.Name
		fn, ok := obj[key]
		if !ok {
			return nil, &runtimeError{
				reason: fmt.Sprintf("wasm import %q has no host function in the imports object", key),
			}
		}
		if !c.isCallableValue(fn) {
			return nil, &runtimeError{
				reason: fmt.Sprintf("wasm import %q must map to a function, got %s", key, fn),
			}
		}
		params, results := imp.Params, imp.Results
		hosts[key] = func(args []uint64) ([]uint64, error) {
			callArgs := make([]Value, len(params))
			for i, t := range params {
				switch t {
				case wasm.F32:
					callArgs[i] = FloatValue(float64(math.Float32frombits(uint32(args[i]))))
				case wasm.F64:
					callArgs[i] = FloatValue(math.Float64frombits(args[i]))
				case wasm.I64:
					callArgs[i] = IntValue(int64(args[i]))
				default:
					callArgs[i] = IntValue(int64(int32(args[i])))
				}
			}
			result, rerr := c.EvalFnValue(fn, false, callArgs...)
			if rerr != nil {
				return nil, fmt.Errorf("%s", rerr.reason)
			}
			out := make([]uint64, len(results))
			if len(results) == 0 {
				return out, nil
			}
			switch result.(type) {
			case ObjectValue, *ListValue, NullValue:
				return nil, fmt.Errorf("host function must return a number, got %s", result)
			}
			f, isFloat := valueAsFloat(result)
			if !isFloat && results[0] == wasm.F32 || !isFloat && results[0] == wasm.F64 {
				return nil, fmt.Errorf("host function must return a float for %s result", results[0])
			}
			switch results[0] {
			case wasm.F32:
				out[0] = uint64(math.Float32bits(float32(f)))
			case wasm.F64:
				out[0] = math.Float64bits(f)
			case wasm.I64:
				out[0] = uint64(valueAsInt(result))
			default:
				out[0] = uint64(uint32(int32(valueAsInt(result))))
			}
			return out, nil
		}
	}
	return hosts, nil
}

// oakWasmInstantiate implements ___wasm_instantiate(module, imports): binds
// host functions and registers a persistent instance (memory, globals and
// table survive across ___wasm_call invocations).
func (c *Context) oakWasmInstantiate(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___wasm_instantiate", args, 2); err != nil {
		return nil, err
	}

	mod, _, rerr := c.getWasmModule(args[0], "___wasm_instantiate")
	if rerr != nil {
		return nil, rerr
	}

	hosts, rerr := c.wasmHostFuncs(mod, args[1])
	if rerr != nil {
		return errObj(rerr.reason), nil
	}

	instance, err := mod.InstantiateWithHost(hosts)
	if err != nil {
		return errObj(err.Error()), nil
	}

	c.eng.wasmLock.Lock()
	id := c.eng.nextWasmInstID
	c.eng.nextWasmInstID++
	c.eng.wasmInsts[id] = instance
	c.eng.wasmLock.Unlock()

	return wasmInstanceObj(id), nil
}

// oakWasmFreeInstance drops a persistent instance handle engine-wide.
func (c *Context) oakWasmFreeInstance(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___wasm_free_instance", args, 1); err != nil {
		return nil, err
	}

	_, _, id, persistent, rerr := c.getWasmHandle(args[0], "___wasm_free_instance")
	if rerr != nil {
		return nil, rerr
	}
	if !persistent {
		return errObj("___wasm_free_instance requires an instance handle, not a module handle"), nil
	}

	c.eng.wasmLock.Lock()
	delete(c.eng.wasmInsts, id)
	c.eng.wasmLock.Unlock()

	return null, nil
}

// oakWasmMemRead implements ___wasm_mem_read(inst, addr, len): a
// bounds-checked copy of guest memory as a Magnolia byte string.
func (c *Context) oakWasmMemRead(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___wasm_mem_read", args, 3); err != nil {
		return nil, err
	}
	_, inst, _, _, rerr := c.getWasmHandle(args[0], "___wasm_mem_read")
	if rerr != nil {
		return nil, rerr
	}
	addr, ok1 := args[1].(IntValue)
	n, ok2 := args[2].(IntValue)
	if !ok1 || !ok2 || addr < 0 || n < 0 {
		return errObj("wasm memory address and length must be non-negative integers"), nil
	}
	data, err := inst.MemRead(uint64(addr), uint64(n))
	if err != nil {
		return errObj(err.Error()), nil
	}
	return MakeString(string(data)), nil
}

// oakWasmMemWrite implements ___wasm_mem_write(inst, addr, bytes).
func (c *Context) oakWasmMemWrite(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___wasm_mem_write", args, 3); err != nil {
		return nil, err
	}
	_, inst, _, _, rerr := c.getWasmHandle(args[0], "___wasm_mem_write")
	if rerr != nil {
		return nil, rerr
	}
	addr, ok1 := args[1].(IntValue)
	data, ok2 := args[2].(*StringValue)
	if !ok1 || !ok2 || addr < 0 {
		return errObj("wasm memory address must be a non-negative integer and data a byte string"), nil
	}
	if err := inst.MemWrite(uint64(addr), []byte(*data)); err != nil {
		return errObj(err.Error()), nil
	}
	return null, nil
}

// oakWasmExportsDetail implements ___wasm_exports_detail(module): every export
// entry as {name, kind, index, params, results, globalType, globalMut}.
func (c *Context) oakWasmExportsDetail(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___wasm_exports_detail", args, 1); err != nil {
		return nil, err
	}
	mod, _, rerr := c.getWasmModule(args[0], "___wasm_exports_detail")
	if rerr != nil {
		return nil, rerr
	}
	infos := mod.Exports()
	out := ListValue{}
	for _, info := range infos {
		params := ListValue{}
		for _, t := range info.Params {
			params = append(params, IntValue(int64(t)))
		}
		results := ListValue{}
		for _, t := range info.Results {
			results = append(results, IntValue(int64(t)))
		}
		entry := ObjectValue{
			"name":    MakeString(info.Name),
			"kind":    IntValue(int64(info.Kind)),
			"index":   IntValue(int64(info.Index)),
			"params":  &params,
			"results": &results,
		}
		if info.Kind == 3 {
			entry["globalType"] = IntValue(int64(info.GlobalType))
			entry["globalMut"] = BoolValue(info.GlobalMut)
		}
		out = append(out, entry)
	}
	return &out, nil
}

// oakWasmGlobalRead implements ___wasm_global_read(inst, name): the exported
// global's current value as an int (i32/i64) or float (f32/f64).
func (c *Context) oakWasmGlobalRead(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___wasm_global_read", args, 2); err != nil {
		return nil, err
	}
	_, inst, _, _, rerr := c.getWasmHandle(args[0], "___wasm_global_read")
	if rerr != nil {
		return nil, rerr
	}
	name, ok := args[1].(*StringValue)
	if !ok {
		return errObj("wasm global name must be a string"), nil
	}
	typ, _, bits, err := inst.GlobalRead(name.stringContent())
	if err != nil {
		return errObj(err.Error()), nil
	}
	switch typ {
	case wasm.F32:
		return FloatValue(float64(math.Float32frombits(uint32(bits)))), nil
	case wasm.F64:
		return FloatValue(math.Float64frombits(bits)), nil
	case wasm.I32:
		return IntValue(int64(int32(bits))), nil
	default:
		return IntValue(int64(bits)), nil
	}
}

// oakWasmGlobalWrite implements ___wasm_global_write(inst, name, value).
func (c *Context) oakWasmGlobalWrite(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___wasm_global_write", args, 3); err != nil {
		return nil, err
	}
	mod, inst, _, _, rerr := c.getWasmHandle(args[0], "___wasm_global_write")
	if rerr != nil {
		return nil, rerr
	}
	name, ok := args[1].(*StringValue)
	if !ok {
		return errObj("wasm global name must be a string"), nil
	}
	typ, _, _, err := inst.GlobalRead(name.stringContent())
	if err != nil {
		return errObj(err.Error()), nil
	}
	var bits uint64
	switch typ {
	case wasm.F32:
		f, ok := args[2].(FloatValue)
		if !ok {
			return errObj(fmt.Sprintf("Global %q is f32; pass a float", name.stringContent())), nil
		}
		bits = uint64(math.Float32bits(float32(f)))
	case wasm.F64:
		f, ok := args[2].(FloatValue)
		if !ok {
			return errObj(fmt.Sprintf("Global %q is f64; pass a float", name.stringContent())), nil
		}
		bits = math.Float64bits(float64(f))
	case wasm.I32:
		n, ok := args[2].(IntValue)
		if !ok {
			return errObj(fmt.Sprintf("Global %q is i32; pass an integer", name.stringContent())), nil
		}
		bits = uint64(uint32(n))
	default:
		n, ok := args[2].(IntValue)
		if !ok {
			return errObj(fmt.Sprintf("Global %q is i64; pass an integer", name.stringContent())), nil
		}
		bits = uint64(n)
	}
	_ = mod
	if err := inst.GlobalWrite(name.stringContent(), bits); err != nil {
		return errObj(err.Error()), nil
	}
	return null, nil
}

// oakWasmTableRead implements ___wasm_table_read(inst, idx): the function
// index in the slot, or null when the slot is empty.
func (c *Context) oakWasmTableRead(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___wasm_table_read", args, 2); err != nil {
		return nil, err
	}
	_, inst, _, _, rerr := c.getWasmHandle(args[0], "___wasm_table_read")
	if rerr != nil {
		return nil, rerr
	}
	idx, ok := args[1].(IntValue)
	if !ok || idx < 0 {
		return errObj("wasm table index must be a non-negative integer"), nil
	}
	fidx, err := inst.TableRead(uint32(idx))
	if err != nil {
		return errObj(err.Error()), nil
	}
	if fidx < 0 {
		return null, nil
	}
	return IntValue(fidx), nil
}

// oakWasmTableWrite implements ___wasm_table_write(inst, idx, funcIdx).
func (c *Context) oakWasmTableWrite(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___wasm_table_write", args, 3); err != nil {
		return nil, err
	}
	_, inst, _, _, rerr := c.getWasmHandle(args[0], "___wasm_table_write")
	if rerr != nil {
		return nil, rerr
	}
	idx, ok1 := args[1].(IntValue)
	fidx, ok2 := args[2].(IntValue)
	if !ok1 || !ok2 || idx < 0 || fidx < 0 {
		return errObj("wasm table indices must be non-negative integers"), nil
	}
	if err := inst.TableWrite(uint32(idx), uint32(fidx)); err != nil {
		return errObj(err.Error()), nil
	}
	return null, nil
}

func (c *Context) getWasmModule(arg Value, fnName string) (*wasm.Module, int64, *runtimeError) {
	modObj, ok := arg.(ObjectValue)
	if !ok {
		return nil, 0, &runtimeError{
			reason: fmt.Sprintf("First argument to %s must be a wasm module, got %s", fnName, arg),
		}
	}

	typeVal, ok := modObj["type"].(AtomValue)
	if !ok || typeVal != AtomValue("wasm") {
		return nil, 0, &runtimeError{
			reason: fmt.Sprintf("First argument to %s must be a wasm module, got %s", fnName, arg),
		}
	}

	id, ok := modObj["id"].(IntValue)
	if !ok {
		return nil, 0, &runtimeError{
			reason: fmt.Sprintf("Wasm module %s is malformed", arg),
		}
	}

	c.eng.wasmLock.Lock()
	mod, ok := c.eng.wasmMods[int64(id)]
	c.eng.wasmLock.Unlock()
	if !ok {
		return nil, 0, &runtimeError{
			reason: fmt.Sprintf("Wasm module %s is not available", arg),
		}
	}

	return mod, int64(id), nil
}

// oakWasmCompile implements ___wasm_compile(data): decode and validate a Wasm
// binary with the native engine and register it with the current engine.
func (c *Context) oakWasmCompile(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___wasm_compile", args, 1); err != nil {
		return nil, err
	}

	data, ok := args[0].(*StringValue)
	if !ok {
		return nil, &runtimeError{
			reason: fmt.Sprintf("First argument to ___wasm_compile must be a string of wasm bytes, got %s", args[0]),
		}
	}
	if uint64(len(*data)) > wasm.MaxModuleBytes {
		return errObj(fmt.Sprintf("Wasm binary exceeds the %d byte engine cap", wasm.MaxModuleBytes)), nil
	}

	mod, err := wasm.Decode([]byte(*data))
	if err != nil {
		return errObj(err.Error()), nil
	}

	c.eng.wasmLock.Lock()
	id := c.eng.nextWasmID
	c.eng.nextWasmID++
	c.eng.wasmMods[id] = mod
	c.eng.wasmLock.Unlock()

	return wasmModuleObj(id), nil
}

// oakWasmCall implements ___wasm_call(module, export, args): instantiate and
// invoke an exported function with signed integer arguments from an Oak list.
// Every call instantiates a fresh instance with its own zeroed memory, matching
// the CLI's behavior; results are signed integers in an Oak list.
func (c *Context) oakWasmCall(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___wasm_call", args, 3); err != nil {
		return nil, err
	}

	mod, inst, _, persistent, rerr := c.getWasmHandle(args[0], "___wasm_call")
	if rerr != nil {
		return nil, rerr
	}

	name, ok := args[1].(*StringValue)
	if !ok {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Second argument to ___wasm_call must be an export name string, got %s", args[1]),
		}
	}

	callArgs, ok := args[2].(*ListValue)
	if !ok {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Third argument to ___wasm_call must be a list of integer arguments, got %s", args[2]),
		}
	}

	params, _, err := mod.FunctionType(name.stringContent())
	if err != nil {
		return errObj(err.Error()), nil
	}
	if len(*callArgs) != len(params) {
		return errObj(fmt.Sprintf("Export %q expects %d arguments, got %d", name.stringContent(), len(params), len(*callArgs))), nil
	}

	values := make([]wasm.Value, len(params))
	for n, raw := range *callArgs {
		switch params[n] {
		case wasm.I32, wasm.I64:
			num, ok := raw.(IntValue)
			if !ok {
				return errObj(fmt.Sprintf("Wasm argument %d must be an integer, got %s", n, raw)), nil
			}
			if params[n] == wasm.I32 {
				values[n] = wasm.Int32(int32(num))
			} else {
				values[n] = wasm.Int64(int64(num))
			}
		default:
			num, ok := raw.(FloatValue)
			if !ok {
				return errObj(fmt.Sprintf("Wasm argument %d must be a float, got %s", n, raw)), nil
			}
			if params[n] == wasm.F32 {
				values[n] = wasm.Float32(float32(num))
			} else {
				values[n] = wasm.Float64(float64(num))
			}
		}
	}

	var instance *wasm.Instance
	if persistent {
		instance = inst
	} else {
		var err error
		instance, err = mod.Instantiate()
		if err != nil {
			return errObj(err.Error()), nil
		}
	}
	results, err := instance.Call(name.stringContent(), values...)
	if err != nil {
		return errObj(err.Error()), nil
	}

	out := ListValue{}
	for _, v := range results {
		switch v.Type {
		case wasm.I64:
			out = append(out, IntValue(int64(v.Bits)))
		case wasm.F32:
			out = append(out, FloatValue(float64(math.Float32frombits(uint32(v.Bits)))))
		case wasm.F64:
			out = append(out, FloatValue(math.Float64frombits(v.Bits)))
		default:
			out = append(out, IntValue(int64(int32(v.Bits))))
		}
	}
	return &out, nil
}

// oakWasmState implements ___wasm_state(): how many compiled Wasm modules the
// engine currently owns, so Magnolia code can observe registry size.
func (c *Context) oakWasmState(_ []Value) (Value, *runtimeError) {
	c.eng.wasmLock.Lock()
	count := len(c.eng.wasmMods)
	instances := len(c.eng.wasmInsts)
	c.eng.wasmLock.Unlock()

	return ObjectValue{"modules": IntValue(count), "instances": IntValue(instances)}, nil
}

// oakWasmFree implements ___wasm_free(module): drop a compiled module from the
// engine registry. The handle becomes permanently invalid for every context
// sharing this engine.
func (c *Context) oakWasmFree(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___wasm_free", args, 1); err != nil {
		return nil, err
	}

	_, id, rerr := c.getWasmModule(args[0], "___wasm_free")
	if rerr != nil {
		return nil, rerr
	}

	c.eng.wasmLock.Lock()
	delete(c.eng.wasmMods, id)
	c.eng.wasmLock.Unlock()

	return null, nil
}

// oakWasmExports implements ___wasm_exports(module): the sorted names of the
// module's exported functions, so Magnolia code can introspect modules it
// compiles without leaving the language.
func (c *Context) oakWasmExports(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___wasm_exports", args, 1); err != nil {
		return nil, err
	}

	mod, _, rerr := c.getWasmModule(args[0], "___wasm_exports")
	if rerr != nil {
		return nil, rerr
	}

	names := mod.ExportNames()
	out := ListValue{}
	for _, name := range names {
		out = append(out, MakeString(name))
	}
	return &out, nil
}
