# Perf tier 2 — making the Go host optimal (the CGo inversion)

Doctrine: Magnolia stays Oak-inside-Go; we do NOT port Oak code into Go to
escape slowness. CGo is the proof of the inversion: C code runs at full
speed *inside* Go because the host is optimal around it. Our equivalent job
is to keep removing host-level taxes so the same Oak source gets faster on
every release — which benefits every user program, not just internal passes.

## Proven so far (2026-11-26, MAGALLOC/MAGSTAT evidence)

| Workload | Before | After | Fix |
|---|---|---|---|
| parse 112KB source | 17.2ms | **1.89ms** | intHiStore: in-place fill under RWMutex (was copy-and-swap → O(n²) whole-table copies; 92.18% of all allocation = 34GB per batch) |
| allocation, same | 38.9GB | **2.96GB** | + stringNode eval aliases payload (Oak strings immutable) |
| 291-file parse gate | >290s, wedged | **82.9s** | both fixes; remaining cost = 1.12B small object allocations |

Instruments (all zero-overhead when env unset): `MAGSTAT=1` (lifetime
MemStats), `MAGALLOC=path` (cumulative heap profile; read with
`go tool pprof -sample_index=alloc_space -top BIN PATH`), and `kill -QUIT`
goroutine dumps for spins inside a single statement. The Oak `profile` cmd
is statement-level and prints at exit — wrong tool for in-statement spins.

## Tier-2 targets (each with its evidence)

1. **74M small objects per gate run** in `evalExprWithOpt` dispatch —
   per-node Value boxing. Candidate: pointer-identity reuse for pure evals
   and a parse-once cache keyed by path+hash shared by imports, `hints
   --all`, and the selfupdate gate (today each consumer re-parses the same
   291 files up to 3×).
2. **Go-side tokenizer** — Oak tokens are boxed values + strings; a Go
   tokenizer feeding the Oak parser via accessors cuts ~90% of parse
   allocation (the parser is the biggest per-batch consumer).
3. **Batched GC envelope** for bulk passes — chunk ≈40 files keeps peak
   live-heap low; bulk passes should set GOGC/GOMEMLIMIT explicitly.
4. **Skip-hintFix-when-clean** — re-parse only files whose hint list is
   non-empty (most libs have zero hints yet are re-parsed anyway).
5. **Frozen `--bin` modules** — ship bytecode; never parse at load
   (renderBinBundle exists in build.oak; the Backolon frozen-AST analog).

## Non-negotiables

- Evidence before optimization: every change above lands with a MAGSTAT
  before/after row and does not regress the Oak test suite.
- No Oak→Go rewrites as a route-around; if something truly cannot stay in
  Oak, it becomes a *host primitive* (like `___runtime_selfexe`), keeping
  the user-visible language complete.
