# WebAssembly support

For a native-host Wasm integration exercised through a simulated web host and
compared with Node's WebAssembly engine, see [web-sim](web-sim.md). That
harness does not implement browser WebAssembly.

Magnolia has two distinct Wasm paths. They are not interchangeable:

1. **Native binary execution (restricted):** Magnolia's own Go decoder,
   validator and interpreter run a bounded subset of Wasm, with explicit
   function imports through the host API.
2. **Oak-to-WAT generation:** `build --wasm` embeds Oak source and imports
   `oak.run` from a host. A separate library generator can produce WAT with an
   experimental Oak-bytecode interpreter; it is not the CLI build path, and
   its execution and language parity have not been established.

## Run binary Wasm with Magnolia's engine

```sh
magnolia wasm module.wasm [export-name [signed-integer-args...]]
magnolia module.wasm [export-name [signed-integer-args...]]
```

The selected export defaults to `main`. The implementation supports integer and
floating-point operations, structured control and bounded linear memory, among
other features; it rejects unsupported modules. It **does not** shell out to
WABT, Node or another engine. The `wasm` library can bind explicit function
imports, but the CLI is not a general WASI host. See the implementation under
`internal/wasm` and its tests. [wasm-engine.md](wasm-engine.md) contains useful
examples but also contains stale, mutually contradictory profile statements;
do not treat it as an exact specification.

Historical documentation claimed a general-purpose `oak wasm` host supplying
`oak.run`; that CLI host did not exist. The native command does not implement
that import. Execution of the full generated Oak Wasm VM is not established.

## Generate WAT from Oak

```sh
magnolia build --entry main.oak --output program.wat --wasm
```

The current compiler emits **text**, not a binary `.wasm` module. External
assembly is still required, for example:

```sh
wat2wasm program.wat -o program.wasm
```

WABT is optional external build/test tooling, not a dependency of the new native
engine. `wasm-interp` takes binary Wasm, not the `.wat` text shown in older docs.
Assembling a generated module does not prove Magnolia's engine supports it or
that its required imports have been supplied. No arbitrary generated-program
execution claim is made here.

Related generator documentation:

- [Wasm VM architecture](wasm-vm.md)
- [Wasm VM runtime generator](wasm-vm-runtime.md)
- [Runtime code generation](runtime-codegen.md)

## Exact `i64.const` values

`wat.compile` parses decimal and `0x` hexadecimal `i64.const` literals using
shared exact 64-bit limbs, rather than host floating-point integers. Both flat
and folded forms accept WAT digit separators between digits. Negative values
must fit signed 64-bit; nonnegative values may represent the full unsigned
64-bit bit pattern. Malformed or out-of-range constants return a WAT error.
The emitter preserves its existing ten-byte sign-extended LEB encoding.
This avoids rounding `9007199254740993` to `9007199254740992` in JavaScript
and supports bit patterns through `18446744073709551615`. A host API that
converts Wasm results to JavaScript numbers may still lose precision; this
change guarantees the emitted instruction, not every host-value conversion.

## Exact IEEE special constants in WAT

`wat.compile` accepts `inf`, `nan`, and signed variants in both flat and
folded `f32.const`/`f64.const` expressions and global initializers. Explicit
`nan:0x` payloads use shared exact 64-bit limbs and the JVM-derived IEEE
representation, preserving payload bits and sign without a host-float
conversion. Payloads must be nonzero and fit 23 bits for f32 or 52 bits for
f64; hexadecimal digit separators must be between digits. Malformed or
out-of-range NaN payloads return a WAT error. Decimal negative-zero literals,
including forms such as `-0.0e+10`, retain their sign.

```wat
(module
  (func (export "bits") (result i32)
    (i32.reinterpret_f32 (f32.const -nan:0x1))))
```

This changes the handling of those special literals only. The existing finite
float parser and its limitations remain: this is not a complete WAT numeric
grammar or a general validator. Raw bit identity is observable through Wasm
reinterpret instructions; converting a NaN to a host float may canonicalize it.

## Remaining work

`wasm.compileWat` uses Magnolia's `wat` library for supported WAT, but this
alone does not establish that every generated Oak VM module can be assembled
or executed. Generated-VM differential tests, broader validation and explicit
host integration remain necessary. Full Wasm and WASI support are not claimed.
