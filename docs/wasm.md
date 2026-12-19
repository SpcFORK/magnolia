# WebAssembly support

Magnolia has two distinct Wasm paths. They are not interchangeable:

1. **Native binary execution (new, restricted):** Magnolia's own Go decoder,
   validator and interpreter run a bounded, no-import integer Wasm profile.
2. **Oak-to-WAT generation:** the build pipeline emits WebAssembly text and can
   generate an embedded Oak-bytecode interpreter. That generated runtime needs
   features not yet implemented by the new native engine.

## Run binary Wasm with Magnolia's engine

```sh
magnolia wasm module.wasm [export-name [signed-integer-args...]]
magnolia module.wasm [export-name [signed-integer-args...]]
```

The selected export defaults to `main`. The first slice supports `i32`/`i64`
arithmetic, direct function calls, locals and bounded linear memory. It rejects
unsupported modules before executing them. It **does not** shell out to WABT,
Node or another engine. See [the exact engine profile, example and tests](wasm-engine.md).

It does not yet support structured control, floating point, host imports or
WASI, and cannot run the full generated Oak Wasm VM. Historical documentation
claimed a general-purpose `oak wasm` host supplying `oak.run`; that CLI host did
not exist. The new native command is real, but does not implement that import.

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

## Removing the remaining external-tool dependency

The next engine milestones are structured control, globals/tables/floats and
explicit host imports, followed by generated-VM differential tests. A separate
native WAT frontend or direct Wasm binary emitter is needed to replace
`wat2wasm`. Full Wasm/WASI support requires additional validation and conformance
work; the first integer profile is not completion of those milestones.
