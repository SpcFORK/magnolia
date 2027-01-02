# Magnolia runtime/entity cost laboratory

This complements the end-to-end M5 and cross-language workload ledgers. It
answers **which runtime/entity costs to optimize**, not just “which program
finishes first?”. It does not certify language parity or automatically choose
compiler transformations.

## Run

With a Go toolchain capable of building this repository:

```sh
# Fresh binaries; five repetitions; frontend, runtime helpers, language batches,
# typed native-Go reference bodies, and generated-Go AOT batches.
python3 bench/cost/run.py --output /tmp/cost-baseline --aot-go

# Small profile: CPU and allocation pprof collected in a SEPARATE run.
python3 bench/cost/run.py --output /tmp/cost-interop --filter interop \
  --count 7 --benchtime 250ms --profiles

# Repeat under the same environment; produce descriptive regression alerts.
python3 bench/cost/run.py --output /tmp/cost-candidate --aot-go \
  --baseline /tmp/cost-baseline/report.json --fail-on-regression

# Explicit compiler ablation, kept distinct in provenance; no hidden MGO env.
python3 bench/cost/run.py --output /tmp/cost-no-fast --aot-go \
  --aot-env MGO_NO_FAST=1

PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s bench/cost
```

For the basic host/VM/tree suite without the Python reporting layer:

```sh
go test -run '^$' -bench '^BenchmarkEntity(Cost|Runtime|Frontend)$' \
  -benchmem -benchtime=200ms -count=5 -cpu=1 .
```

`--output` must be a **new** directory; existing evidence is never overwritten.
Use `/tmp` for scratch work or the repository's ignored `tmp/` directory for
artifacts that should survive a workspace snapshot. Keep executables, profiles,
large bundles and raw logs out of Git. Compact selected reports may be committed
with an explanation of the exact conditions. See `docs/sandbox-env.md` if Go is
not on PATH.

The runner builds ALL requested binaries before starting any measurement. It
runs one benchmark process at a time with `GOMAXPROCS=1` / `-test.cpu=1`; it does
not pin the machine, disable turbo, or prevent unrelated system load. Do not
run other build/test/benchmark sweeps concurrently. Tool failures, failed
oracles, missing/empty benchmark output and incompatible baselines return
nonzero. A policy regression returns 2; it is not a significance test.

## What is measured

Fixtures live in `entity_cost_test.go`, with independently specified answers.
Every language batch runs the same Oak body with a runtime `n=128` parameter:

- control-loop baseline;
- integer arithmetic;
- function calls and captured-variable mutation;
- two-field record creation, field reads and field writes;
- list append and indexed reads;
- integer-key object/cache lookup;
- builtin calls and string growth.

### Measurement boundaries

| Group | Timed boundary |
|---|---|
| `BenchmarkEntityCost/*/tree` | Evaluate preparsed/optimized batch, including outer function binding, invocation, local initialization, loop/control, target operation and cleanup/GC activity. Context and builtins initialized before timer. |
| `BenchmarkEntityCost/*/vm` | Run precompiled batch on acquired pooled VM, including outer closure binding, invocation, frame setup, loop/control and pool release. No parse/compile or Context initialization. |
| `BenchmarkEntityCost/*/aot_go` | Invoke exported `OakFn(n)` from a freshly generated/compiled Go bundle. Module registration/export discovery occur once outside timer; body includes initialization and loop/control. No process startup or transpilation/Go compilation. |
| `BenchmarkEntityCost/*/native_reference` | Invoke handwritten typed Go implementation of the task. Compiler may inline, fold constants, eliminate records or simplify loops. This is a reference implementation / optimization target, **not** isolated instruction latency, generated-Go code, or cross-language parity evidence. |
| `BenchmarkEntityRuntime/*` | Single runtime helper operation (boxing, object/list access/write, graph interop), with input construction outside timer. Sink forces results to escape where appropriate. |
| `BenchmarkEntityFrontend/*` | Parse+optimize or bytecode compile, separate from execution. |

Tree/VM outer binding overhead and AOT's preinitialized module boundary are
explicitly different fixed costs. Use the control fixture to understand the
floor; **do not subtract** it and relabel the difference as an exact field/call
cost. These small cases do not replace representative workloads, lru profiles,
conformance tests, or alias/mutation proof obligations.

`ns/entity`, `B/entity` and `allocs/entity` amortize the **whole batch** over the
128 logical target operations. They include overhead; the arithmetic entity is
an expression group, not one CPU instruction. Allocation figures are the Go
benchmark allocator counters, not RSS, peak memory or a census of live Oak
objects. Go's standard `allocs/op` is rounded; fractional allocations per batch
can be hidden. Profile allocation samples when precise attribution matters.

All language/reference benchmarks validate their fixed answer before and after
timing. The exporter independently executes each VM fixture and collects dynamic
opcode counts in a separate, instrumented run. Native execution uses the exact
same exported Oak body, not a workload-name shortcut. AOT is optional because it
requires compilation of each fixture.

## Artifacts and provenance

- `report.json`: raw host wall-clock timestamp (not independently validated), samples, iterations, median/min/max/MAD per metric, per-entity
  allocation ratios, fixture hash, revision/dirty status, hash of actual compiler/runtime sources, toolchain, CPU,
  architecture, affinity and selected environment settings.
- `report.md`: readable cost table (medians, no misleading “best” sample only).
- `fixtures/inventory.json`: fixture definitions, bytecode code sizes and
  **separately measured** per-opcode dynamic dispatch counts. Also reports shallow
  Go representation sizes for `Value`, `FnValue`, list/map handles, VM and frame.
  These sizes exclude backing storage, captured scopes and reachable objects;
  they are **not total entity heap sizes**.
- `timing.log`, oracle/build logs, AOT bundles and drivers: auditable raw evidence.
- `cpu.pprof`, `allocs.pprof`, `*-top.txt` when `--profiles` is set. Profiles cover
  selected **host test binary** benchmarks (tree/VM/runtime/frontend), NOT AOT.
  CPU and allocation profiles use separate processes. Allocation profiling uses
  sampling rate one and substantially perturbs runtime;
  profile-run timings are never mixed into the report.

For interactive analysis:

```sh
go tool pprof -top /tmp/cost-interop/host.test /tmp/cost-interop/cpu.pprof
go tool pprof -top -sample_index=alloc_objects \
  /tmp/cost-interop/host.test /tmp/cost-interop/allocs.pprof
```

Baseline comparison rejects changed fixtures, Go versions, CPU/architecture,
concurrency or AOT-ablation configuration. Alerts compare medians for ns, bytes
and allocations per batch, including zero-to-positive allocation regressions.
MAD above 5% is flagged as noisy. **No p-values or confidence claims** are made;
repeat longer or use a dedicated statistical tool before enforcing timing gates.
Missing/added groups remain visible, not silently treated as passes. Comparing
an ablation to default is a deliberate experiment requiring separate reports,
not an interchangeable baseline. CPU scheduler/system differences can remain
uncontrolled even when provenance matches.

## Optimization workflow

1. Preserve the exact fixture contract and independent answer.
2. Collect entity costs plus CPU/alloc profiles without concurrent work.
3. Find a high-frequency, attributable cost (e.g. per-call key boxing).
4. Change only the relevant runtime/compiler path, retaining fallback semantics.
5. Run conformance and allocation regression tests.
6. Alternate baseline/candidate binaries on the same machine; report all samples.
7. Rerun representative end-to-end workloads before claiming application gains.

Next planned coverage: C/Rust/Goose entity adapters when ports/toolchains exist,
peak/retained-memory measurement, concurrency/I/O costs, per-entity lifetimes,
cache/memory-bandwidth counters where hardware access is available, and richer
statistical regression analysis. These are **not** implied by the current Go
allocator/pprof support.

## Controlled before/after helper experiments

Save binaries **before** modifying the runtime (do not switch branches):

```sh
go run ./test/go/runtime/cmd -c -o /tmp/cost-before.test
# Make the optimization; run correctness tests; compile a second binary.
go run ./test/go/runtime/cmd -c -o /tmp/cost-after.test
python3 bench/cost/alternate.py \
  --before /tmp/cost-before.test --after /tmp/cost-after.test \
  --output /tmp/cost-ab --count 7 --benchtime 250ms
```

`alternate.py` executes oracle tests on both binaries before measurement,
reverses AB/BA order each round, checks matching benchmark groups and preserves
raw samples, binary hashes and ordering. No compilation happens inside the
experiment. The default selects tiny acyclic/cyclic interop traversals. Supply
`--bench` for another matching group. An oracle-test expression matching nothing
is rejected. The caller remains responsible for equivalent benchmark source,
meaningful oracles and an otherwise idle machine. This is a controlled local
helper experiment, not an automatic end-to-end improvement claim.


## C22 application of the laboratory

[`docs/vm-static-object-keys.md`](../../docs/vm-static-object-keys.md) records a
profile-guided static-key object optimization and a computed-key ordering fix.
Seven oracle-checked AB/BA rounds (six benchmark groups, 84 samples) are saved
in `results/c22-record-ab.json`, together with separate dispatch inventories.
For reproduction, use the before/after procedure above with:

```sh
--bench '^BenchmarkEntityCost$/(record_create|field_read|field_write)$/(tree|vm)$'
```

The benchmark source must match in both binaries. This is VM entity-batch
evidence, not a rerun of generated Go or the ten-workload M5 suite.
