package main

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

	mod, _, rerr := c.getWasmModule(args[0], "___wasm_call")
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

	instance, err := mod.Instantiate()
	if err != nil {
		return errObj(err.Error()), nil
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
	c.eng.wasmLock.Unlock()

	return ObjectValue{"modules": IntValue(count)}, nil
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
