# C22 — profile-guided VM static object keys

The C21 entity-cost laboratory identified mutable key-string materialization as
an allocation hotspot in VM record construction. C22 removes that work when
object keys are statically known, without changing object representation.

## Implementation and semantic boundary

- `MAKE_OBJECT_KEYS` (opcode 86) carries a u16 count followed by u16 indices into
  the string constant pool. Only values occupy the operand stack. The compiler
  admits nonempty objects whose keys are all identifiers or string literals;
  the admission pass emits nothing until every key has been checked.
- Values execute in source order, including every duplicate's side effects.
  Forward stores implement last-write-wins, including null/empty values. Each
  execution still allocates a fresh ordinary `ObjectValue` map. There is no
  typed-field, field-layout, object-identity or alias specialization here.
- Empty objects, numeric/atom keys and any computed-key object retain generic
  `MAKE_OBJECT`. Literal keys remain interleaved with their values there.
- Reviewing the fallback exposed delayed conversion of mutable computed string
  keys: a value or later key expression could mutate an earlier key before map
  construction. `CAPTURE_OBJECT_KEY` (87) validates and snapshots each computed
  key **before its value executes**, matching tree evaluation. Invalid key
  types reject before value side effects. Immutable scalar/string literal keys
  do not require this instruction. Generic computed keys may pay for this
  correctness fix; their performance is not measured in the static-key table.
- The runtime validates new instruction counts, operand availability, stack
  depth and constant types. Disassembly handles the variable-length key list,
  including truncation and invalid pool entries.

Legacy opcode numbers and `.mgb` v2 pool layout are unchanged. Synthetic loaded
chunks exercise both old and new object instructions on the current Go VM;
this is **backward loading**, not compatibility of new chunks with old VMs.
The independent Oak/wasm compiler still emits legacy opcode 36 and does not
receive the static-key optimization or computed-key snapshot fix in this wave.
Existing precompiled chunks must be rebuilt to receive compiler fixes.

## Controlled local experiment

Go 1.27.4, linux/amd64, Xeon sandbox, GOMAXPROCS=1. Seven rounds, alternating
AB/BA, 250ms calibration per benchmark, already-built binaries. Before is clean
C21 (`ca3585129a27d1931504bafa4f3784957efb9507`); after adds the bytecode changes
and regression tests. The entity benchmark and oracle source is byte-identical.
Both binaries passed all 12 tree/VM entity oracles before timing. Compilation,
full-suite tests, inventories and allocation profiles did not overlap timing.

Each row is the **whole 128-operation entity batch**, including control/setup;
not isolated field/record latency. Medians:

| VM batch | Before ns | After ns | Before -> after bytes | Before -> after allocations |
|---|---:|---:|---:|---:|
| Record creation | 68,933 | 50,916 | 56,449 -> 48,257 | 777 -> 265 |
| Field read | 17,397 | 17,201 | 5,648 -> 5,584 | 15 -> 11 |
| Field write | 18,465 | 18,549 | 5,648 -> 5,584 | 15 -> 11 |

The record batch median is **26.1% lower**, removing 512 allocations / 8,192
bytes (four allocations / 64 bytes per two-key record in this fixture). Runtime
maps and their backing storage remain allocated. Its before range was
66,134–76,901 ns (MAD 2,718); after 49,993–52,062 ns (MAD 381). This is descriptive
local evidence, not a statistical significance test or application speedup.
Field read/write remove only the single setup record's key allocations; timing
is roughly flat, and no field-access speedup is claimed.

Unchanged tree controls measured 257,688 -> 248,895 ns for record creation,
136,817 -> 135,631 for reads and 121,660 -> 124,617 for writes; allocations are
unchanged. Those movements illustrate ambient timing variation, not tree changes.

Separate instrumented inventories confirm record dispatches **2,325 -> 2,069**:
256 `CONST_STRING` dispatches disappear and 128 `MAKE_OBJECT` become 128
`MAKE_OBJECT_KEYS`. Field-read/write batches each remove two setup dispatches.
Separate full-rate allocation profiles attribute the removed key materialization
to `CONST_STRING`; candidate allocation pressure is now predominantly ordinary
object-map construction. Profile counts come from different calibrated iteration
counts and must not be compared as absolute totals or used as timing evidence.

Raw samples, summaries, binary/source/fixture hashes, ordering, host provenance
and selected dispatch inventories: [`c22-record-ab.json`](../bench/cost/results/c22-record-ab.json).
The host clock is diagnostic, not the session date; hashes identify the code.
Executables and large profile files remain outside Git.

## Validation and remaining work

- `go test ./...`: PASS (51.914s).
- 20 explicit-oracle tree/VM semantic cases; nine admission/rejection cases;
  both legacy/new serialized layouts; seven malformed instruction cases;
  invalid-key effect-order cases and relative allocation budget.
- Python cost-runner tests: 9/9; M5-verifier tests: 4/4.
- Both inventories pass all 12 entity oracles. Full C21 generated-Go lab and
  ten-workload M5 timings were **not rerun**. The generated-Go backend did not
  change; these microbenchmarks do not replace the M5 application suite.

This uses the new cost technology to guide a narrowly proven optimization.
Typed mutable fields, lru/cache/call specialization, AOT gaps, append alias
semantics and native compile debt remain open. The VM faster-than-best-AOT
acceptance gate is still unproven on every workload; this experiment does not
update or close any of the ten M5 gates. Computed-key correctness here is
certified for the Go VM/tree tests, not all independent compilers.
