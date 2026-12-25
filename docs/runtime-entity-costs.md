# C21 — runtime/entity costs and a measured runtime improvement

**Follow-up:** [C22 static-key VM objects](vm-static-object-keys.md) uses this
laboratory to remove key materialization: record-batch allocations 777 -> 265
and local AB/BA median 68.93 -> 50.92 µs. This is separate from the C21 baseline
and does not replace the application-level acceptance gates.

Magnolia now has a repeatable **cost laboratory**, not just whole-program
stopwatch comparisons. Entry point: [`bench/cost/README.md`](../bench/cost/README.md).

This is infrastructure and one targeted optimization. It does **not** complete
the performance plan or establish superiority over Go, C++, Rust or Goose.

## What landed

- Twelve independently checked Oak entity batches: control, arithmetic, calls,
  captures, record creation, field reads/writes, list growth/indexing, integer
  cache keys, builtins and string growth.
- Tree/VM/generated-Go execution plus typed native-Go reference implementations.
  Separate runtime-helper and parse/compile benchmarks: **59 groups**, five
  measured repetitions each (**295 samples**) in the saved run.
- Go allocator counters, whole-batch entity amortization, median/range/MAD,
  explicit source/fixture hashes, host/toolchain/concurrency provenance,
  readable and machine-readable reports.
- Independently collected bytecode-dispatch inventories and shallow layout
  sizes. CPU and allocation pprof runs are separate from timing and from each
  other; allocation profiling does not pollute the CPU attribution run.
- Baseline compatibility checks and configurable descriptive regression alerts,
  including new allocations from a zero-allocation baseline and missing groups.
  These are policy alerts, **not statistical significance tests**.
- An alternating AB/BA runner operating only on already-built binaries, with
  oracle checks before timing, binary hashes and raw samples.

Artifacts are versioned compactly in `bench/cost/results/c21.json` and
`c21-interop-ab.json`. Larger executables, generated bundles, profiles and logs
are deliberately not committed. The report's host timestamp is diagnostic;
revision/source hashes identify the measured code independently of host clocks.

## First evidence: where the cost goes

Go 1.27.4, linux/amd64, Xeon 2.60 GHz sandbox; GOMAXPROCS=1. Five repetitions,
200ms calibration target per benchmark. All requested builds completed before
timing. Every language/reference fixture validates its explicit oracle before
and after measurement. Dispatch accounting is a separate instrumented execution.

Selected **whole-batch amortized ns per logical entity** (median):

| Entity batch | Tree | VM | Generated Go |
|---|---:|---:|---:|
| Control iteration | 791.3 | 77.14 | 38.94 |
| Function call | 1337.0 | 170.4 | 84.81 |
| Two-field record creation | 2035.0 | 540.7 | 116.6 |
| Field read | 1076.0 | 140.5 | 61.83 |
| Field write | 970.2 | 150.6 | 59.43 |
| List append | 961.6 | 143.3 | 78.51 |
| Integer-key lookup | 1156.0 | 146.6 | 62.32 |

Each batch performs 128 target operations **plus** local initialization,
loop/control, calls and other bookkeeping. These are not isolated operation
latencies. No control-baseline subtraction is performed. Tree/VM also include
outer function binding; generated Go uses an already initialized module.
Cross-backend fixed overhead therefore differs explicitly.

Examples of useful allocation evidence:

- VM record-creation batch: **777 allocations, 56,449 bytes** for 128 logical
  records plus all control/setup. This is not “777 allocated records”.
- Generated-Go call batch: **596 allocations**; its control batch already has
  **235 allocations**. Both call lowering and recursive/control boxing deserve
  investigation; a subtraction would not prove an exact call cost.
- Uncached integer boxing in the host microbenchmark: **8 bytes, 1 allocation**;
  cached integer boxing: **0 bytes, 0 allocations**.
- A 32-child-map shared/cyclic interop graph still allocates while growing its visited
  set. In the focused post-change run: **7 allocations, 2,120 bytes per traversal**.
  This change does not make arbitrary graph traversal allocation-free.

The typed Go reference compiler can inline, fold, remove records and simplify
loops. Its tiny values are optimization targets, **not proof of per-instruction
latency or language parity**. Larger workloads and alias/mutation constraints
must still validate any proposed specialization.

## Cost-driven change: typed interop identity sets

C20 made callback preparation cycle-safe using an interface-keyed visited set.
The first helper measurements showed **one 8-byte allocation on every tiny
object traversal**. A focused allocation profile attributed 99.79% of allocated
objects in that experiment to `VM.interopWalk`; integer identity keys were being
boxed into interface values.

The visited set now uses `map[uintptr]bool`, consistently deriving both map and
list identities through the runtime's existing identity helper. The original
live object graph retains containers; integer identities are used only to detect
visits, not to dereference memory. Cycle detection and callback discovery remain
intact, including large shared graphs. The set still grows dynamically for
larger inputs; no hard-coded graph/workload dispatch or unsafe alias admission
was added.

### Matched-source controlled experiment

Both binaries use the same final fixture/test sources. A Go compiler overlay
restores only the old interface-keyed identity bookkeeping in the baseline;
the working branch is never switched or rewritten. Seven rounds alternate
before/after and after/before order, 250ms benchmark calibration, CPU=1. No
concurrent builds, profiles or test sweeps during the experiment.

| Shape | Before median ns | After median ns | Median reduction | Allocations | Bytes |
|---|---:|---:|---:|---:|---:|
| Tiny acyclic object | 88.25 | 48.86 | 44.6% | 1 → 0 | 8 → 0 |
| Object self-cycle | 99.23 | 50.77 | 48.8% | 1 → 0 | 8 → 0 |

Raw paired samples, ranges/MAD, order and binary hashes are preserved. This is a
**local runtime-helper improvement**, not a whole-application speedup claim.
No M5 ledger has been relabelled as passing on this evidence.

## Validation and limits

- `go test ./...`: PASS (51.260s); includes new independent entity oracles,
  small cyclic graph allocation budgets, existing cycle/callback conformance,
  and a 32-child-map shared graph whose discovered callback is actually invoked.
- Cost-report Python tests: **9/9 PASS**; M5 verifier tests: **4/4 PASS**.
- All twelve entity fixtures execute successfully on tree, VM, generated Go and
  typed reference in the cost run.
- Old precompiled-VM benchmarks now return acquired VMs to the pool instead of
  repeatedly acquiring and abandoning them. Historical allocation numbers from
  those old helpers are not directly comparable; this is a harness correction,
  not a runtime-performance claim.

Remaining benchmarking work: retained/peak memory and lifetimes, hardware
cache/bandwidth counters where supported, concurrency/I/O, broader container/key
sizes and distributions, statistical regression testing, and Rust/Goose/C entity
adapters with fresh toolchains. End-to-end M5 gaps, append alias semantics,
native compilation debt and typed mutable-storage optimizations remain on the
[closeout checklist](optimization-closeout.md).
