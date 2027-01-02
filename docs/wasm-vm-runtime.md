# WASM VM Runtime (wasm-vm-runtime)

## Overview

`wasm-vm-runtime` generates experimental WebAssembly Text (WAT) containing
an intended Oak bytecode interpreter, with bytecode, constants and function
templates in linear memory. It is incomplete: its `wait` handler is a no-op,
spread calls do not spread, imports push null, and structural equality is not
fully implemented.
Assembly, execution and parity of general generated programs remain unverified.

This is a companion to the `wasm-vm` bytecode compiler, but it is **not** the
current `--wasm` CLI path. The latter embeds Oak source and calls a host's
`oak.run` import. See [wasm.md](wasm.md).

## Import

```oak
rt := import('wasm-vm-runtime')
```

Typically used indirectly via `runtime-codegen.renderWasmVMBundle`.

## Host Imports

The generated WASM module requires only two host functions:

| Import | Signature | Description |
|--------|-----------|-------------|
| `env.print_string` | `(param i32 i32)` | Write bytes at (ptr, len) to stdout |
| `env.exit` | `(param i32)` | Terminate execution with exit code |

## Memory Layout

The generated module organizes linear memory as follows (offsets computed
per-program):

| Region | Size | Description |
|--------|------|-------------|
| Value stack | 16 KB (2048 slots) | 8 bytes per entry: type (i32) + payload (i32) |
| Call/frame stack | 16 KB | Call frames for function invocation |
| Bytecode | variable | Compiled Oak program bytecodes |
| Constant pool | variable | String/number literals |
| Function table | variable | Function templates (offset, arity, locals count) |
| Heap | 64 KB initial, growable | Bump-allocated, grows upward on demand |

## API

### `generateVMWat(bytecodeWAT, bytecodeLen, constpoolWAT, constpoolLen, fntableWAT, fntableLen)`

Produces WAT source for the experimental VM module. Parameters are
WAT-escaped data strings and their byte lengths for each of the three data
segments.

The generated module includes:
- Memory with computed page count
- Data segments for bytecode, constant pool, and function table
- Global registers: `$pc` (program counter), `$sp` (value stack pointer),
  `$csp` (call stack pointer), `$hp` (heap pointer)
- Bump allocator with automatic memory growth
- Value stack operations (`push_val`, `pop_type`, `pop_val`, `peek_type`, `peek_val`)
- Call stack operations for function frames
- `br_table`-based opcode dispatch loop (opcodes 0–53; not all implemented faithfully)
- Built-in function handlers (print, len, type, string conversion, arithmetic)
- Exported inspection globals: `vstack_base`, `cstack_base`, `bytecode_base`,
  `constpool_base`, `fntable_base`, `heap_start`

### `generateDispatchTable()`

Builds the WAT `br_table` dispatch block for opcodes 0–53. The presence of a
handler is not proof of correct behavior: `TAIL_CALL` currently uses a regular
call and `CALL_SPREAD` does not expand its final list. Other paths require
independent execution tests.

### `generateSetLocalAtHelper()`

Emits a WAT helper function that sets a local variable at a given index within
a function frame's locals region.
