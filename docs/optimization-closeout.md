# Optimization closeout backlog

This tracks the remaining work requested after C19. **The full request is not
complete.** “Complete” requires the evidence below; a conservative optimization
rejection is not a semantic fix. Performance goals are not implied by C-wave
completion or by correctness tests passing.

| Area | State | Completion gate / evidence |
|---|---|---|
| Local/builtin shadowing | Partially fixed | Nested function locals, captured/forward builtin bindings, parameters and pre-existing Context bindings have regression tests. Arbitrary lexical-block scoping is not certified. |
| Evaluation order and append | Partially fixed | RHS-before-target/key, base-before-computed-key and effectful local-add tests pass. Selected reentrant list pushes, aliases, expression and tail forms now execute against explicit tree/VM/Go oracles. Mutable string aliasing and broader append parity remain open. |
| Duplicate object keys | Fixed for tested forms | Last-write-wins in VM and optimizer; sequential Go stores; duplicate effects, mixed static key types and literal access compile and execute against explicit oracles. |
| Existing 13 transpile failures | Audited, partially reduced | Nine now transpile; two parser failures and two GUI timeouts remain. See stage audit. |
| Generated-Go stage coverage | Implemented; failures remain | Repeatable 66-file audit: 62 transpile successes, 2 failures, 2 timeouts; 17 native compile successes, 45 failures. No smoke-suite execution claim. |
| Broader differential testing | Expanded, not exhaustive | 25 targeted fixtures plus one seeded 32-case bundle execute on tree/VM/Go; C18/C19 exclusions reduced; cyclic interop tests added. |
| M5 verification | Hardened | Fixed independent oracles; every repetition checked; native exit statuses checked; backend failure cannot pass oracle or M5 gate; four Python regression tests. |
| Runtime/entity cost benchmarking | Foundation implemented (C21) | 59 groups: tree/VM/generated Go/typed references, helpers and frontend; repeated allocator metrics, per-entity amortization, separate dispatch/CPU/alloc profiles, source provenance, baseline alerts and alternating experiments. Hardware counters, retained memory and other language entity adapters remain open. |
| Lru typed fields/cache/mutable companions | Open | Profile-driven implementation; alias/mutation tests; controlled on/off timing. |
| Other Go gaps (particles, sieve, recursion, pipe) | Open | Per-workload profiles, safe improvements, matching checksums, controlled timing. |
| Cross-language benchmark refresh | Partially refreshed | Fresh ten-row C++ run with independent oracles and full-process wall times; Goose/Rust remain unmeasured (toolchains absent, Rust ports absent). See performance report. |
| VM M5 performance target | Open | Bytecode must beat the faster AOT backend on all ten workloads; correctness fixes do not establish this. |

## Correctness changes in this batch

- `:=` in VM assignment resolution now binds a function local rather than
  accidentally updating a same-named upvalue.
- Spelling-based builtin call specialization and constant folding are disabled
  where binding identity is unproven. Calls capture the actual lexical callee,
  including spread calls. Existing bytecode opcode execution remains supported;
  previously serialized chunks must be rebuilt to receive compiler fixes.
- Standard host scalar/inspection builtins carry explicit shallow-argument
  metadata, avoiding recursive callback preparation for operations such as
  `len`. User-registered host functions retain full interop by default.
- Interop traversals track container identity, terminating on object/list cycles
  while still discovering nested callbacks.
- VM writes preserve the RHS before resolving target/key. Delayed local-add
  fusion requires an effect-free RHS.
- Go rendering snapshots effectful writes and computed accesses in Oak order;
  package-scope companion constants are rejected when nested names shadow them.
- Duplicate object keys preserve all evaluations and use last-write-wins. The
  constant-access folder no longer discards sibling element/value effects.
- Numeric-member tokenization retains the dot in `rows.0.field`. Go rendering
  accepts exponent-form float literals, placeholder parameters, computed
  destructuring keys, bitwise-not and structural equality forms covered by tests.

## Generated-Go numeric error follow-up

Generated Go now stops with a nonzero exit and `Division by zero` when
numeric division or remainder has a zero divisor, including the typed integer
remainder path. Floating remainder uses Go's `math.Mod`, matching the
interpreter's operation on the tested inputs, including a large quotient that
previously overflowed an intermediate integer conversion. Operand effects
still occur before the error in the tested cases. `TestGoCodegenNumericErrors`
compares integer, float, mixed and negative-zero divisors across the native
interpreter, bytecode and generated Go, and checks that execution does not
continue. The generated program currently reports these errors with a Go panic
and stack trace rather than Magnolia's formatted source diagnostic. The test
does not establish numeric parity for all values, nonnumeric operands, other
backends, or all typed specializations.

The conformance driver fails on any nonzero builder, compiler or program
exit, even if output matches or the case is listed as a known output
difference. Successful build chatter is suppressed, but failed build diagnostics
are reported. Combined program stdout and stderr are compared byte-for-byte,
including trailing newlines.
Each `KNOWN` case/backend must have a `case.backend.expected` oracle: only that
exact successful output is accepted as a known difference, while the main
`case.expected` is still a pass. Missing known oracles, unknown backends and
missing fixtures are rejected. `--record` stages all selected native results
before replacing the main expectations; it does not update backend-specific
oracles. This is not an atomic multi-file transaction if a later copy itself
fails. `test/tooling/test_conformance_runner.py` tests these cases.

On one Linux/amd64 host the full 17-case corpus ran on native, bytecode,
Node.js, generated Go and generated C: 84 exact passes, one exact documented
JavaScript signed-zero difference, no skips or failures. This is not a
cross-platform or general parity claim.

## Known limits and newly exposed debt

- The reentrant-push fixture has an interpreter oracle (`1:2:8:4`),
  proving that a push targets the old list after an RHS rebind. It now also
  executes in generated Go. Generated list pushes capture the left operand
  before the RHS and do not write the old list back over a rebound variable.
  Selected statement, tail, nested expression, chain and property cases pass;
  this is not an exhaustive append proof. Go strings still use value-based
  representation and writeback, so mutable string aliasing and reentrant
  string pushes remain open.
- The previously noted `string(1e-9)` discrepancy was not reproduced: an
  explicit formatting fixture now passes in the native interpreter, bytecode
  and generated Go, with Go optimization both enabled and disabled. This is
  one case, not a general float-formatting parity guarantee.
- Signed-zero fixtures now preserve selected folded and dynamic values in the
  interpreter, bytecode and generated Go/C. Float folding uses direct negation,
  the bytecode pool distinguishes IEEE representations, and emitters preserve
  negative-zero float literals. The tested Go and C programs also pass with
  `--no-optimize`. JavaScript still prints negative zero as `0`; a separate
  integer-zero fixture shows why changing display alone is unsafe when its
  numbers lack distinct int/float tags. This remains a documented conformance
  difference, not a claim of full numeric parity.
- Host memory/threading/platform functions and classes remain native-compile
  blockers in many bundles. Transpiling them does not implement those features.
- Unsafe builtin folds were removed, not replaced with an equivalent
  binding-proven optimization. This batch can cost performance in affected code;
  no speedup is claimed for the correctness work.

## Validation rules

- The C19 baseline was 53 transpile successes and 13 failures; this never implied
  that 53 generated programs compiled or executed correctly.
- Stage counts and representative diagnostics are in
  [the generated-Go stage audit](go-codegen-stage-audit.md).
- Do not benchmark while compilation or a smoke sweep competes for CPU.
- Missing toolchains are unavailable evidence, not passed comparisons.
- Keep conservative fast-path guards until semantic and aliasing tests justify
  widening them.

## Fresh measurements

See [closeout-performance.md](closeout-performance.md) and the refreshed M5
ledger. All ten M5 correctness oracles pass; **all ten VM performance gates
remain open**. A fresh C++ comparison is recorded without claiming Goose/Rust
parity or attributing a speedup to this correctness batch.

C21 adds the cost laboratory in `bench/cost/` and uses it to remove small-graph
interop identity boxing (one allocation to zero in tested shapes). See
[runtime-entity-costs.md](runtime-entity-costs.md). This helper improvement does
not close the VM M5 performance target or certify general native-compile parity.


C22 applies the lab to static-key VM object construction: record-batch
allocations **777 -> 265**, seven-round AB/BA median **68.93 -> 50.92 µs**.
Computed mutable keys now snapshot before value effects in the Go VM, matching
tree semantics. Static duplicates, freshness, operand validation and legacy
chunk loading have regression coverage. See [C22 evidence and boundaries](vm-static-object-keys.md).
This does not optimize typed fields, certify the independent Oak/wasm compiler,
or close any application performance gate. M5 and generated-Go timings were
not refreshed in this wave.


C23 follows a user-directed priority change to a native Wasm engine. A bounded
no-import integer/linear-memory profile now decodes, validates and executes in
Go without WABT; 2,933 independent Node differential cases and the full Go suite
pass. See [the exact engine profile](wasm-engine.md). It does not yet run the
generated Oak Wasm VM, assemble WAT, implement WASI or establish performance
competitiveness. The decimal-key candidate was paused, and the existing
optimization/native compile/application-performance backlog remains open.
