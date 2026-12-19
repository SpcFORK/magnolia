# Magnolia native Wasm engine — first executable slice

Magnolia now owns a small WebAssembly **binary decoder, validator and
interpreter**, implemented in Go under `internal/wasm`. It does not invoke WABT,
Node, a browser, a third-party Wasm runtime or native code generation to execute
modules. There are no new Go dependencies.

This is a deliberately restricted **experimental integer profile**, not full
WebAssembly 1.0 support, a production security sandbox, or a replacement for
all of WABT. In particular, it cannot yet execute Magnolia's generated Oak Wasm
VM: that runtime needs unsupported imports, globals, tables, floats and other
instructions. Unsupported features fail at module validation, before execution.

## Use

```sh
go build -o /tmp/magnolia .
/tmp/magnolia wasm module.wasm                 # calls exported main()
/tmp/magnolia wasm module.wasm add 20 22        # explicit function and arguments
/tmp/magnolia module.wasm add 20 22             # same native engine
/tmp/magnolia help wasm
```

Arguments are signed decimal integers checked against the exported function's
`i32`/`i64` signature. A result prints as a signed decimal integer; void results
print nothing. Missing exports, wrong arguments, malformed modules, unsupported
features and runtime traps exit nonzero. `wasm` without a path prints usage and
exits 2. The CLI uses the engine's default instruction budget.

A complete binary example, without needing a WAT assembler:

```sh
python3 - <<'PY'
from pathlib import Path
# (module (func (export "main") (result i32) i32.const 42))
Path('/tmp/answer.wasm').write_bytes(bytes.fromhex(
    '0061736d01000000 0105016000017f 03020100 '
    '070801046d61696e0000 0a06010400412a0b'))
PY
/tmp/magnolia wasm /tmp/answer.wasm
# 42
```

## Magnolia host API

Compiled modules are engine-owned runtime state, exposed to Magnolia source on
both the tree-walking and bytecode-VM engines (no package-level globals):

- `___wasm_compile(data)` decodes and validates a Wasm binary (given as a
  Magnolia byte string, e.g. via `bits([...])`) and returns a stable
  `{type: 'wasm', id}` handle.
- `___wasm_instantiate(module, imports)` binds Magnolia functions (an object
  keyed by `"module.name"`) to every function import and returns a persistent
  instance handle. Host calls run synchronously through the context; a
  Magnolia runtime error inside a host function becomes a Wasm trap. Persistent
  instances keep memory, globals and the table across calls; `___wasm_call`
  accepts either a module handle (fresh instance per call) or an instance
  handle. `___wasm_free_instance` drops the handle engine-wide, and
  `___wasm_mem_read`/`___wasm_mem_write` give Magnolia bounds-checked access to
  the instance's linear memory as byte strings.
- `___wasm_call(module, export, args)` instantiates a fresh instance and calls
  the export with signed integer arguments from a list; returns the results as
  a list of signed integers. Every call gets zeroed memory and the default
  1,000,000-instruction fuel budget; traps surface as runtime errors.
- `___wasm_exports(module)` lists exported function names, sorted.
- `___wasm_free(module)` drops the handle permanently for every context
  sharing the engine.

The standard-library wrapper `wasm` (`lib/wasm.oak`) exposes these as
`compile`, `call`, `call0`, `free`, `exports`, `instantiate`, `freeInstance`,
`memRead`, `memWrite` and a one-shot `run`. Compiled
module handles live in the same engine-owned registry pattern as network
connections (see `docs/archive/runtime-ownership.md`).

Example (42-byte binary module, no external assembler):

```oak
wasm := import('wasm')
bytes := bits([0,97,115,109,1,0,0,0,1,5,1,96,0,1,127,3,2,1,0,
               7,8,1,4,109,97,105,110,0,0,10,6,1,4,0,65,42,11])
results := wasm.run(bytes, 'main', [])
print(results.0) // 42
```

## Precisely accepted profile

Semantics target the integer/binary portions of the
[2019 WebAssembly 1.0 recommendation](https://www.w3.org/TR/2019/REC-wasm-core-1-20191205/).
This is a declared implementation subset, **not a conformance certification**.
A valid Wasm module outside it is rejected as unsupported or over-limit.

- Binary magic/version 1; ordered, unique standard sections; custom sections
  with valid UTF-8 names; strict section/body consumption and LEB128 bounds.
  Legal padded signed/unsigned integer encodings are accepted within width.
- Function types: `i32`/`i64` parameters and zero or one result. Defined
  functions, function exports, optional memory exports, direct calls including
  recursion, parameters and zero-initialized integer locals.
- `unreachable`, `nop`, `return`, `drop`, untyped integer `select`, local
  get/set/tee and integer constants. Stack validation includes polymorphic
  unreachable code and validates every function, not only the selected export.
- Structured control: nested `block`/`loop`/`if`/`else` with typed block
  parameters (empty or single `i32`/`i64` result), `br`, `br_if` and `br_table`
  with label-type agreement, `if` without `else` only when input and output
  types match, function-level labels, correct stack preservation across
  branches and loop restarts.
- **Floats**: full f32/f64 MVP support — constants (raw IEEE-754 bytes),
  arithmetic (add/sub/mul/div/min/max with NaN propagation and ±0 rules,
  abs/neg/ceil/floor/trunc/nearest/sqrt/copysign), comparisons, all
  trunc/convert/demote/promote conversions with NaN/overflow traps, f32/f64
  loads/stores and reinterprets. Float values are IEEE-754 bits; results
  surface as floats. NaN payload propagation is implementation-defined, as in
  the spec. Typed block results, locals, globals and f32/f64 function
  signatures are accepted; the CLI and Magnolia host accept float arguments.
- Globals: `i32`/`i64`/`f32`/`f64` mutable and immutable globals with constant
  initializers, `global.get`/`global.set` with index/mutability/type
  validation. Instances start from initializers and own
  independent global storage; exported-global handles remain rejected.
- One funcref table (element type `0x70`, ≤1024 entries, no growth), active
  element segments with `i32.const` offsets, and `call_indirect` with the
  reserved byte, canonical-signature equality checks across duplicate type
  indices, undefined-element and type-mismatch traps. Out-of-bounds element
  segments trap at instantiation, matching data-segment behavior.
- All MVP integer comparisons, bit counts, arithmetic, signed/unsigned
  division/remainder, bitwise operators, shifts and rotations. `i32.wrap_i64`
  and signed/unsigned `i64.extend_i32`. Wrapping, signed overflow traps,
  divide-by-zero traps and masked shift counts have independent differential
  coverage.
- Function imports: the import section accepts `func` imports (module name,
  import name, type index); other kinds are rejected. Every function import
  must be bound to a host callable at instantiation. Imports occupy the first
  function-index space, participate in direct/indirect calls, element segments
  and may themselves be exported. Host calls surface host errors as traps.
- At most one ordinary 32-bit linear memory, bounded limits, memory.size/grow,
  all MVP integer loads/stores including narrow/sign-extending forms, and
  active data segments using `i32.const` offsets into memory zero.
  Unaligned accesses are allowed, alignment hints are validated, effective
  addresses do not wrap, and out-of-bounds accesses trap. Growth returns -1
  on profile/declared-limit failure, preserves old bytes and zeroes new bytes.
- Empty import sections are accepted; any actual import is rejected.

**Not implemented:** WAT parsing/assembly; start functions; memory/global/
table imports; WASI; reference types; passive/declarative elements; table growth; multiple
tables; typed select; bulk memory; SIMD; threads; memory64; exception
handling; multi-value or components/WIT.
Table/global/start/element sections are rejected even if a particular empty
section could otherwise be harmless. Newer section IDs are rejected.

### Resource and ownership boundaries

| Resource | Current profile cap |
|---|---:|
| Binary module | 4 MiB |
| Types, functions, exports, data segments (each) | 1,024 |
| Parameters per function | 16 |
| Locals including parameters per function | 4,096 |
| Validated operand stack per function | 4,096 |
| Instructions across all function bodies | 65,536 |
| Linear memory | 256 pages / 16 MiB |
| Active call depth | 128 |
| Default instructions per exported call | 1,000,000 |

All frames share one fuel counter. The Go API can select a smaller/larger
budget via `CallWithFuel`; the depth bound still applies. A module is immutable
and owns copies of decoded state. Instances have independent mutable memory
and are **not** safe for concurrent calls; instantiate separately per caller.
Traps do not roll back prior memory writes, matching Wasm execution behavior.
No host imports means this slice has no guest filesystem/network/process API.
These implementation bounds are not proof of a hardened isolation boundary.

## Tests and current evidence

```sh
make test-wasm-engine
# Independent runtime comparison runs when Node is installed; otherwise SKIP
# is explicit. Node is a development oracle only, never a runtime dependency.
go test -v ./internal/wasm -run TestDifferentialNodeIntegerProfile

go test ./internal/wasm -run '^$' -fuzz '^FuzzDecode$' \
  -fuzztime 15s -parallel 2
go test -race ./internal/wasm
go test ./...
```

Recorded implementation-turn evidence:

- **5,868 independent Node v22.22.3 differential cases passed**: numeric edge
  cases across every admitted numeric opcode plus selected memory/data/growth,
  trap, structured-control (blocks, loops, if/else, br_table), call_indirect
  and float-op cases (compared bit-exactly through reinterprets;
  NaN-propagation rows are excluded as implementation-defined and covered by
  Go-side tests). Fixtures are binary-encoded directly; no WABT is used.
- Final decoder fuzz run: **811,725 executions**, two workers, 15 seconds, PASS
  over a 186-entry corpus that now includes structured-control shapes.
  Accepted fuzz inputs are also invoked with a small fuel budget where bounded
  initial memory permits. This is finite testing, not exhaustive validation.
- Positive tests: direct calls, recursion limits/fuel, argument typing, integer
  extremes, locals/select/drop, data ownership, independent instances, memory
  growth, every admitted load/store form, unaligned/bounds/offset behavior.
- A separate Node comparison confirms valid-but-out-of-bounds data is rejected
  at instantiation, not validation.
- Negative tests: malformed encodings/sections, duplicate/order/name/index
  errors, invalid stacks/types, unsupported features and resource caps.
- CLI success/error tests; **full `go test ./...` PASS** (root 70.165s).
- `go test -race ./internal/wasm` and `go vet ./internal/wasm`: PASS.
- `make test-wasm`: PASS without WABT. Both actual CLI entry forms return 42
  for the binary example; `help wasm` prints the native profile.
- `make test-wasm-wabt` is now explicitly optional assembly/validation only,
  correcting the old command that handed WAT to `wasm-interp`. It was not run
  here; it is not counted as a generated-VM execution pass.

There is no engine performance claim, official spec-tests pass count, arbitrary
Oak-to-Wasm execution claim or full-WABT replacement claim in this milestone.

## Next milestones toward replacing external tooling

1. Exported globals/memory/table handles, memory/global/table imports and
   start functions;
   run and compare Magnolia's generated VM with deterministic I/O oracles.
2. Native WAT frontend or direct binary emission from Magnolia's Wasm backend,
   plus persistent instances (memory/imports across calls) behind explicit
   lifecycle builtins.
   This is what removes the separate `wat2wasm` assembly dependency; a binary
   execution engine alone does not do so.
3. Pin and run the applicable official spec-test corpus alongside an independent
   runtime; publish supported-profile counts, rejections and failures separately.
4. Wasm-specific decode/validate/instantiate/execute/allocation benchmarks now
   exist (`internal/wasm/bench_test.go`); recorded runs and lab integration
   come before any optimization or competitiveness claim. WASI and newer
   proposals need separate compatibility/security profiles.
