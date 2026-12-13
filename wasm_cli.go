package main

import (
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/spcfork/magnolia/internal/wasm"
)

// runWasmCLI runs only the validated native-engine profile; it never shells out
// to WABT, Node, a browser, or an external runtime.
func runWasmCLI(args []string, stdout, stderr io.Writer) int {
	fail := func(err error) int { fmt.Fprintln(stderr, err); return 1 }
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: magnolia wasm module.wasm [export-name [signed-integer-args...]]")
		return 2
	}
	f, err := os.Open(args[0])
	if err != nil {
		return fail(err)
	}
	data, err := io.ReadAll(io.LimitReader(f, wasm.MaxModuleBytes+1))
	f.Close()
	if err != nil {
		return fail(err)
	}
	m, err := wasm.Decode(data)
	if err != nil {
		return fail(err)
	}
	name := "main"
	if len(args) > 1 {
		name = args[1]
	}
	raw := []string{}
	if len(args) > 2 {
		raw = args[2:]
	}
	params, _, err := m.FunctionType(name)
	if err != nil {
		return fail(err)
	}
	if len(raw) != len(params) {
		return fail(fmt.Errorf("wasm: export %q expects %d arguments, got %d", name, len(params), len(raw)))
	}
	values := make([]wasm.Value, len(raw))
	for n, s := range raw {
		switch params[n] {
		case wasm.I32:
			v, e := strconv.ParseInt(s, 10, 32)
			if e != nil {
				return fail(fmt.Errorf("wasm: argument %d: %w", n, e))
			}
			values[n] = wasm.Int32(int32(v))
		case wasm.I64:
			v, e := strconv.ParseInt(s, 10, 64)
			if e != nil {
				return fail(fmt.Errorf("wasm: argument %d: %w", n, e))
			}
			values[n] = wasm.Int64(v)
		case wasm.F32:
			v, e := strconv.ParseFloat(s, 32)
			if e != nil {
				return fail(fmt.Errorf("wasm: argument %d: %w", n, e))
			}
			values[n] = wasm.Float32(float32(v))
		default:
			v, e := strconv.ParseFloat(s, 64)
			if e != nil {
				return fail(fmt.Errorf("wasm: argument %d: %w", n, e))
			}
			values[n] = wasm.Float64(v)
		}
	}
	instance, err := m.Instantiate()
	if err != nil {
		return fail(err)
	}
	results, err := instance.Call(name, values...)
	if err != nil {
		return fail(err)
	}
	for _, v := range results {
		if _, err := fmt.Fprintln(stdout, v.String()); err != nil {
			return fail(err)
		}
	}
	return 0
}
