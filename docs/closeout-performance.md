# Closeout performance measurements

Minima of three fresh runs in the same sandbox, after the Go stage audit
finished and without concurrent test/build sweeps. These are ledger results,
not alternating controlled A/B measurements and not attribution of a C20
speedup. Compilation finishes before timed processes run.

## M5: VM versus C/Go backends

All ten workloads match their independent fixed oracle on every repetition
for all three backends. **All ten M5 performance gates still fail**: the VM
does not beat the faster AOT backend on any row. The current
`results_m5.csv` preserves the existing convention: complete process wall
time except particles, whose elapsed time is divided by ten sweeps.

## Fresh C++ comparison

`run_cpp_closeout.py` rebuilds all ten C++ programs into a new temporary
directory using g++ 12.2.0, `-O3 -march=native -std=c++20`. Every repetition
matches an independent oracle. Old committed native binaries are not used.
Go numbers below come from the fresh M5 run; particles is multiplied back by
ten so **both columns are complete-process wall times**.

These compare the committed language ports, not identical machine-level
work. Layout, allocation and fusion choices differ; no causal optimization
claim follows from this table.

| Workload | Generated Go (ms) | C++ (ms) | Oracle |
|---|---:|---:|---|
| fib | 6.400 | 2.089 | fib=503283 |
| fib35 | 55.800 | 17.886 | fib35=9227465 |
| arith | 56.600 | 45.185 | arith=500000500042 |
| sieve | 65.900 | 7.739 | sieve=9592 |
| records | 6.800 | 15.630 | records=30005 |
| pipe | 8.200 | 4.798 | pipe=133346667 |
| computefuse | 40.800 | 1.234 | computefuse=50 |
| particles_soa | 133.000 | 2.277 | particles=201088676 |
| lru | 1092.700 | 37.233 | lru=14968 |
| stride_jit | 12.300 | 1.362 | stride=125035100 |

Go values inherit the M5 CSV's four-decimal-second rounding. More precise
console measurements from that run are recorded in the plan entry.

## Unavailable comparisons and normalization debt

- The Goose compiler binary is not installed in this sandbox. Its committed
  native binaries, if any, are not fresh-build evidence and were not timed.
- `rustc` and `cargo` are not installed, and this suite has no Rust workload
  ports. There is **no measured Rust parity result**.
- Inspection found stale `REPS=200` comments in C++/Goose particles (actual
  loop count 10) and stride (actual loop count 50). Comments are corrected.
  Historical cross-language tables normalized using those comments can
  understate particles time by 20x and stride time by 4x. Do not reuse them
  as current parity evidence. Oak metadata also does not uniformly describe
  its internal repetitions; the fresh C++ runner avoids header normalization.
- `run_bench.py` remains a legacy cached-binary runner, not the evidence
  source for this fresh native comparison.
