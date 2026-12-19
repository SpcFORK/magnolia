# Cross-language competitive snapshot (C27, 2026-11-26)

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

## Where the remaining gap lives

- arith/sieve/pipe: integer hot loops — the VM pays dispatch + boxing per op;
  closing this needs cheaper dispatch and unboxed int stacks, not more
  interpreter features.
- fib: deep recursion — call overhead dominates.
- lru/records: object/record field access — already improved by C21/C22;
  next gains need cheaper property dispatch.
- computefuse/particles: closer to parity; mostly bounded work.
