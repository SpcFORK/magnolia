# Oak Performance Plan — faster than Goose, Go, C++, Rust

Proof protocol: `bench/todo04/run_m5.py` (differential oracle — every engine must
print the **same checksum**; wall-clock = min of N runs ÷ REPS marker). Baseline
`results_m5.csv` + the M1 cross-language `results.csv` (goose, cpp columns).

## Where we stand (min wall seconds)

| workload | VM (magnolia-b) | AOT-C (magnolia-c) | goose→C99 | C++ -O3 | AOT-C vs C++ |
|---|---|---|---|---|---|
| fib | 0.1195 | 0.0023 | 0.0082 | 0.0024 | **1.0× — matched** |
| pipe | 0.737 | 0.0057 | 0.0003 | 0.0048 | **1.2× — matched** |
| arith | 6.57 | 0.0814 | 0.0009 | 0.0452 | 1.8× |
| fib35 | 2.22 | 0.0281 | — | 0.0179 | 1.6× |
| sieve | 1.757 | 0.0297 | 0.0002 | 0.0077 | 3.9× |
| records | 0.507 | 0.3171 | 0.0001 | 0.0156 | **20×** |
| computefuse | 0.548 | gcc: `__mg_v_fuse` undeclared | 0.0000 | 0.0012 | broken |

## Track A — AOT-C codegen (primary: this is where parity lives)

A1. **computefuse / `__mg_v_fuse` fix** (repro: `build --entry
    bench/todo04/oak/computefuse.oak --c`). Two emitter sites drop to the
    `__mg_v_` fn-body-local fallback for a module-level fn: identifier-value
    chain `lib/codegen-c.oak:2924` and object-entry chain `:3380` (which only
    checks `st.globals`, not `st.fns`). Fix: when the identifier resolves to a
    module fn, emit `mg_mkclo(&__mgfnvclo_<name>)`; fallback only for true
    locals. After fix, rerun M5 — expect computefuse oracle_ok=True.

A2. **records: 20× gap** — boxed Value churn per record field access in C.
    Options in order: (a) C struct lowering for closed-shape records (codegen
    already has Go records tests — mirror for C); (b) field-access inline
    caching (hash → fixed slot); (c) SoA transform where a loop's record ops
    are homogeneous (particles_soa already exists as a workload).

A3. **sieve: 3.9×** — list-of-bool mutation via boxed ListValue.
    **mem*/pointer layer**: lower hot typed-list ops to `memread`/`memwrite`
    u8 buffers (the engine ships `addr`, `pointer`, `memread`, `memwrite` —
    barely used). A `bytes`-backed bool list + codegen intrinsics turns sieve
    into raw C array ops → expect ~cpp parity.

A4. **arith/fib35: 1.6–1.8×** — closure-call overhead (`mg_mkclo` indirection)
    + temp churn. Direct-call inlining of leaf fns; keep `__mg_v` temps out of
    loops (fuse consecutive assignments).

## Track B — VM superinstructions (TODO-28) — closes the 50–8000× VM gaps

B1. Fused `idx+get` / `propget+call` opcodes (arith/sieve/records hot paths).
B2. Inline caches for property access + call sites (shape/stable-offset).
B3. Register-ize the hottest block locals (avoid map get/put per var).

## Track C — mem*/pointer stdlib layer

C1. `bytes` lib over raw pointers for bulk string/list ops (join, split, slice
    stay Value-level; bulk paths use memcpy-style builtins).
C2. gui-draw blits + audio-raw through memwrite batches (81 existing call
    sites prove the pattern; extend to std list bulk ops).

## Track D — proof harness

D1. Rerun `run_m5.py` after every fix; keep `results_m5.csv` appended with
    date-stamped columns (the CSV **is** the proof artifact).
D2. Add Go variants of fib/arith/sieve (`go` toolchain in sandbox) so the
    table covers Goose, Go, C++; Rust has no toolchain in this sandbox —
    tracked as a caveat, numbers from literature only.
D3. `magnolia profile <file> --vm --pprof` (pprof top) guides B-track opcode
    selection — only add superinstructions the profiles prove hot.

## Order of attack

1. A1 computefuse (correctness gate for the whole table) — NOW.
2. D1 rerun M5 → record proof numbers.
3. A3 sieve via mem* typed buffers (provable big multiple, exercises C-track).
4. A2 records (biggest remaining multiple).
5. A4 + B1/B2 (VM closers, profile-guided).
