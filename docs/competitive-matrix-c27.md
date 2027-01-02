# Cross-language competitive snapshot (C27, 2026-11-26)

> **Historical only — do not use the normalized ratios below as current
> comparisons.** The later [closeout](closeout-performance.md) found incorrect
> repetition metadata in multiple workloads. For a new, explicitly bounded
> cross-language speed/memory/size experiment, see
> [the language landscape](language-landscape.md).

Full TODO-04 matrix rerun with the current tree (`bench/todo04/run_bench.py
--runs 3`, minimum of 3 runs, all differential oracles OK, results in
`bench/todo04/results.csv`). Goose built from aardappel/goose @ HEAD with
gcc; C++ with g++ -O3 -march=native. Per-rep wall time in seconds (each
engine's REPS normalized out).

| workload | magnolia -n | magnolia -b | goose | c++ -O3 |
|---|---:|---:|---:|---:|
| fib | 2.2742 | 0.1009 | 0.0014 | 0.0020 |
| arith | 54.4837 | 4.4727 | 0.0009 | 0.0009 |
| sieve | 19.7776 | 1.7756 | 0.0002 | 0.0002 |
| lru | 13.2826 | 2.4081 | 0.0007 | 0.0017 |
| records | 1.6946 | 0.3128 | 0.0002 | 0.0003 |
| pipe | 23.3946 | 0.4687 | 0.0003 | 0.0000 |
| computefuse | 0.3240 | 0.3253 | 0.0000 | 0.0000 |
| particles_soa | 0.0834 | 0.0220 | 0.0002 | 0.0002 |
| stride_jit | 2.3292 | 1.2149 | 0.0001 | 0.0000 |

## Bytecode VM vs the previous recorded run

Against the last committed `results.csv`, `magnolia -b` improved on
arithmetic-heavy workloads: arith 5.2617 -> 4.4727 (-15%), fib
0.1207 -> 0.1009 (-16%), records 0.4940 -> 0.3128 (-37%), lru
2.7657 -> 2.4081 (-13%), pipe 0.5624 -> 0.4687 (-17%), sieve
1.8801 -> 1.7756 (-6%), stride_jit 1.3690 -> 1.2149 (-11%),
particles_soa 0.0211 -> 0.0220 (+4%, within run-to-run noise).
computefuse stayed flat (~0.325 both runs).

Caveats: 3-run minimums on a shared machine, and the two runs predate/postdate
several engine changes (C22 record dispatch, C24-C26 runtime work), so
per-change attribution is not claimed here — the snapshot documents the
cumulative tree. The persistent facts remain: goose/C++ (compiled) are
100-1000x ahead on arithmetic loops, the tree-walking engine (`-n`) is far
slower than `-b` everywhere except computefuse, and Magnolia is still **0/10**
against the best AOT oracle in the M5 ledger.

## Numeric correctness follow-up

Generated Go's previous zero-divisor behavior could silently return a value,
and floating remainder could produce an incorrect large result. The narrow
correction and cross-engine regression coverage are described in the
[optimization closeout](optimization-closeout.md#generated-go-numeric-error-follow-up).
This is a correctness improvement, not a claim of general backend parity.

For a targeted before/after check, build two Magnolia binaries and run
`python3 bench/bench-go-numeric-compare.py BEFORE AFTER --samples 11` with
Go and, optionally, `g++` on PATH. It builds each generated executable once,
alternates fresh processes and checks every output. On one Linux x86-64 host,
11 pairs for the existing 50-repetition arithmetic workload had generated-Go
before/after medians of 54.324/61.889 ms (ranges 50.679–68.556 and
52.920–74.898 ms). For a separate 20-million-iteration variable-divisor
remainder workload the medians were 74.481/74.782 ms (ranges 73.189–88.730
and 72.951–77.945 ms). These are whole-process wall times, not normalized
per iteration, and the ranges overlap: they show no reliable change in either
direction for these samples.

In a separate 11-pair run of the same arithmetic workload, generated Go's
median was 53.991 ms (50.848–64.844) and the independent C++ implementation
compiled with `g++ -O3 -std=c++20` was 42.566 ms (39.585–49.500). Both
produced the checked-in `arith=500000500042` oracle on every run. This is one
microbenchmark on one host, not a language-wide comparison, a new C27 matrix,
or evidence that Magnolia has met its broader performance gates. Compiler
optimizations and runtime work differ; process startup is included.

## Bytecode operand decoding follow-up

The native bytecode VM now reads little-endian 16-bit and signed 32-bit
operands through Go's `encoding/binary` helpers. The bytecode format is
unchanged. The operand tests compare the former decoder with the new one for
valid, negative, truncated and out-of-range inputs, including PC advancement;
invalid input still panics, though the precise Go bounds-panic text can differ.
This does not change the independent Oak/Wasm VM implementation.

`bench/cost/alternate.py` compared separately built test binaries in seven
alternating pairs, `GOMAXPROCS=1`, with the fixture oracle checked before
measurement and 250 ms per benchmark. On one Linux x86-64 host, median
128-operation batch times in nanoseconds were:

| Bytecode fixture | Before (range) | After (range) | Allocations before → after |
|---|---:|---:|---:|
| control | 15,276 (13,908–17,492) | 13,260 (11,947–14,342) | 9 → 9 |
| int arithmetic | 25,238 (23,354–26,464) | 20,573 (19,367–21,990) | 9 → 9 |
| function call | 32,558 (30,340–34,240) | 27,928 (26,913–32,786) | 10 → 10 |
| field read | 28,444 (25,616–30,721) | 23,653 (20,159–26,293) | 11 → 11 |

These include loop, call, dispatch and GC overhead, not isolated instruction
timings; several ranges overlap. Repeat with `--bench
'^BenchmarkEntityCost/(control|int_arithmetic|function_call|field_read)/vm$'`
and the method documented in [the cost laboratory](../bench/cost/README.md).

For whole-process measurements, `bench/bench-vm-dispatch-compare.py BEFORE
AFTER --cases arith,fib,records,pipe --samples 5` alternates binaries, checks
all results and fixes `GOMAXPROCS=1`. In one five-pair run, arith medians were
4,442.0/4,387.1 ms before/after (ranges 4,326.2–4,678.4/4,245.6–4,641.7);
fib 123.4/109.0 ms (108.2–153.2/107.4–183.2); records 486.0/485.0 ms
(448.8–520.5/421.6–523.2); and pipe 21,686.6/21,755.9 ms
(21,137.0–22,822.1/20,769.0–22,503.2). Ranges overlap for every workload;
the localized microbenchmark gains do **not** establish a reliable whole-program
speedup or change the stated cross-language gap.

## Where the remaining gap lives

- arith/sieve/pipe: integer hot loops — the VM pays dispatch + boxing per op;
  closing this needs cheaper dispatch and unboxed int stacks, not more
  interpreter features.
- fib: deep recursion — call overhead dominates.
- lru/records: object/record field access — already improved by C21/C22;
  next gains need cheaper property dispatch.
- computefuse/particles: closer to parity; mostly bounded work.
