package main

import "testing"

// MGB opts into the Go VM's int64 constant opcode; the existing WASM/Virtual
// bytecode target must continue emitting its original i32 instruction stream.
func TestMGBIntegerCompilerTargets(t *testing.T) {
	const src = `
w := import('wasm-vm')
node := { type: :int, val: 4294901760 }
wasm := w.compileProgram(node)
mgb := w.compileMGBProgram(node)
[string(wasm.bytecode) = '[6, 0, 0, 255, 255, 0]', len(wasm.constants) = 0,
 string(mgb.bytecode) = '[63, 0, 0, 0]', mgb.constants.0.type = :int64,
 mgb.constants.0.value = 4294901760]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}
