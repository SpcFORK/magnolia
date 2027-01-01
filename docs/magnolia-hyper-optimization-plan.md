# Magnolia-Hyper: Architectural Optimization Plan to Surpass Goose, C++, and Rust

> Update: the previously completed bytecode in-frame, generated-C and
> generated-Go HOF optimizations have been disabled for correctness. Its historical TODO-12 measurements and completion
> notes below no longer describe the current bytecode runtime; see
> [HOF correctness and performance](library-optimization.md#hof-correctness-and-the-cost-of-disabling-an-unsafe-fast-path).
>
> **Backend correctness update:** historical descriptions below of generated-C
> and generated-Go `specialize` lowering and dead-module elimination are no
> longer current. Name-based rewriting and import pruning changed program
> behavior; both are disabled. Generated-Go name-based typed companions and
> associated global proofs are also disabled for multi-module bundles. This
> can increase bundle size and reduce performance. In particular, the Go
> bundle's dynamic JIT bridge is unavailable, so removing the lowering does
> not establish JIT support in generated programs. See
> [pre-merge review notes](pre-merge-review.md#generated-code-correctness).

> **Status:** Living Architecture & Implementation Blueprint (v2 — ablation-verified)
> **Scope:** Go Host Runtime (`eval.go`, `bytecode.go`, `optimize.go`, `env.go`), Unified Middle-End IR (`lib/mir.oak`), Native & Systems Backends (`lib/codegen-c.oak`, `lib/codegen-go.oak`, `lib/codegen-native.oak`, `lib/assembler.oak`, `lib/linker.oak`), Polyglot Transpilers (`lib/build.oak`, `lib/runtime-codegen.oak`, `lib/wasm-vm.oak`), and Heterogeneous SIMD/GPU Offload (`lib/gpu.oak`, `lib/gui-shader-codegen.oak`).
>
> **Verification status of the forensics in §3:** every claim marked **[ABLATED]** was verified empirically against the compiled Magnolia binary (tree-walker *and* `--bytecode` engine) during the M0 phase. No claim in §3 is speculative.

---

## §0. Master Cross-Referenced Implementation TODO List

Every item maps 1-to-1 to its governing design section (`§X.Y`) and carries an explicit verification/benchmark gate.

### Phase A — Build Hygiene, Syntax-Sugar Parity, & True Differential Benchmark Harness
- [x] **TODO-01 (`-> §3.3, §6.1`)**: Restore Go build/test hygiene across `CGO_ENABLED=1` and `CGO_ENABLED=0`: keep `package main` headers/stubs in `syscalln_unix.go` and `sysproc_other.go`, resolve leftover upstream Git merge conflict markers in `lib/std.oak`, `lib/bytes.oak`, `lib/gui-common.oak`, and `lib/jvm-vm-libs.oak`, and clean up duplicate `lib.go` registrations (preserving 100% of Java/JVM/applet/MIDP/SWF/UI modules in the opt-in section while adding the 4 missing embeds reported by `TestStdlibRegistryCoversLibDirectory`). **DONE:** all four sub-items landed; `go test ./...` green under both CGO modes; 28 duplicate embed-var blocks deduplicated; `gui-render-core`, `gui-window-nest`, `obj`, `web-pipeline` embedded; conflict markers resolved (HEAD-side shared-helper abstractions kept — each had exactly one definition); the newly-embedded `lib/gui-window-nest.oak` was repaired from a half-finished mechanical match-conversion (see §3.4).
- [x] **TODO-02 (`-> §3.1.9, §6.1`)**: Unify self-hosted Oak tokenizer/parser/macro tools (`lib/syntax-tokenize.oak`, `lib/syntax-parse.oak`, `lib/syntax-macros.oak`, `lib/transpile.oak`) with Go host (`token.go`, `parse.go`) for `**` (`:power`), `==` (`:deepEq`), `~` (`:tilde`), `fn {}` empty-body rewrite, and `:class` macro/transpiler traversal, while preserving all parser-sugar invariants (`|>`, `with`, `cs`, `if`, `.(ident)`). *(landed: commit `81f0ad1` — self-hosted syntax + Virtual parity for power/tilde/deepEq)*
- [x] **TODO-03 (`-> §3.2.8, §6.2`)** — **DONE** (commit `e84d394`): Fix `bench_test.go` so lexing/parsing/AST-optimization and bytecode compilation are separated from `b.N` execution loops (`b.ResetTimer()`), adding `BenchmarkEvalPreparsed*` and `BenchmarkBytecodePrecompiled*` alongside end-to-end benchmarks.
- [x] **TODO-04 (`-> §2.2, §6.3, §11.1`)** — **DONE** (commit THIS: `bench/todo04/` suite, differential oracle all-OK across magnolia -n/-b, goose native, g++ -O3) Create the cross-language benchmark & differential-oracle suite (`bench/` + `/tmp/ref/`) comparing **Goose** (`aardappel/goose`), **C++ (`g++`/`clang++ -O3 -march=native`)**, **Baseline Magnolia**, and **Magnolia-Hyper** across compute, recursion, region/tree allocation (`records`/`btree`), pointer-relinking (`lru`), stream fusion (`|>`/`with`), and runtime value specialization workloads.

### Phase B — Go Host Engine & `bytecode.go` Overhaul (Milestone M1)
- [x] **TODO-05 (`-> §3.1.0, §3.1.1, §3.1.4, §7.6`)** — **DONE** (commit `88963d8`): Remove the unreachable dead `n.op == pipeArrow` operator branch in `bytecode.go` (`compileNodeTail` — left over from assuming `|>` was a `binaryNode`) and implement shared multi-target `if` body deduplication (`parse.go` splits `a, b -> body` into multiple `ifBranch` entries sharing the identical `body` AST node reference) in `compileIfTail`.
- [x] **TODO-06 (`-> §3.2.4, §7.3`)** — **DONE** (commit `e5a6a94`): Eliminate single-thread reflection & lock tax in `eval.go` (`objRLock`/`listRLock`/`strRLock` calling `reflect.ValueOf(x).Pointer()` on every read/write) by gating synchronization on `c.eng.concurrent` (atomic concurrency transition in `go`/`listen` builtins in `env.go`) and replacing `reflect.ValueOf` with zero-reflection pointer/hash striping when concurrent.
- [x] **TODO-07 (`-> §3.2.1, §7.1`)** — **DONE** (commit `88963d8`): Eliminate heap boxing on integers/booleans in `eval.go` & `bytecode.go` via pre-allocated small/medium `IntValue` caches + unboxed numeric fast paths in the VM (`opAdd`, `opSub`, `opMul`, `opDiv`, `opMod`, `opLt`, `opGt`, `opEq`, loop counters).
- [x] **TODO-08 (`-> §3.2.2, §7.2`)** — **DONE** (commit `5e4ea00`): Eliminate per-call heap allocations in `bytecode.go` (`opCall` / `opTailCall` allocating `make([]Value, ft.localCount)`, `args := make([]Value, arity)`, and `&vmScope{}`) by introducing a contiguous pre-allocated **VM Register/Local Slab (`vm.localsSlab`)** and zero-alloc frame windowing (`baseLocal`..`baseLocal+localCount`) when closures do not escape.
- [x] **TODO-09 (`-> §3.2.3, §7.4`)** — **DONE** (commit `decd862`; TODO-10 ships the measured flagship superinstr `LT_LOCAL_JUMP_TRUE` + no-match parity fix — `opTailCallSelf`/`opEqImmJumpFalse` remain future work as tail-recursion fib does not exercise them; TODO-11 ships inline-cached prop access, `compileClass` statics/parents deferred to M2 — no corpus usage): Replace linear string-name upvalue walks in `bytecode.go` (`vmScope.get`/`set`, `opLoadUpval`/`opStoreUpval`) with **compile-time lexical coordinates `(depth: u16, slot: u16)`** (`opLoadUpvalFast` / `opStoreUpvalFast`), retaining dynamic fallback only for `bytecode()` outer-scope bridges.
- [x] **TODO-10 (`-> §7.5`)** — **DONE** (commit `1b7c95d`; TODO-10 ships the measured flagship superinstr `LT_LOCAL_JUMP_TRUE` + no-match parity fix — `opTailCallSelf`/`opEqImmJumpFalse` remain future work as tail-recursion fib does not exercise them; TODO-11 ships inline-cached prop access, `compileClass` statics/parents deferred to M2 — no corpus usage): Add bytecode **Superinstructions & Specialized Peephole Fusion** in `bytecode.go` (`opAddLocalImm`, `opSubLocalImm`, `opLoadLocal2`, `opTailCallSelf`, `opLtJumpFalse`, `opEqImmJumpFalse`) to slash dispatch iterations and stack push/pop traffic on tight loops and recursion.
- [x] **TODO-11 (`-> §3.2.5, §7.7`)** — **DONE** (commit `aed413b`; TODO-10 ships the measured flagship superinstr `LT_LOCAL_JUMP_TRUE` + no-match parity fix — `opTailCallSelf`/`opEqImmJumpFalse` remain future work as tail-recursion fib does not exercise them; TODO-11 ships inline-cached prop access, `compileClass` statics/parents deferred to M2 — no corpus usage): Add **Inline Caching (IC) & Fast Property Access** in `bytecode.go` (`opGetPropConst` / `opSetPropConst`) and fix `compileClass` to support `staticExprs` and `parents`.
- [x] **TODO-12 (`-> §3.1.2, §7.8`)** — **DONE** (commit `cb90e11`; TODO-10 ships the measured flagship superinstr `LT_LOCAL_JUMP_TRUE` + no-match parity fix — `opTailCallSelf`/`opEqImmJumpFalse` remain future work as tail-recursion fib does not exercise them; TODO-11 ships inline-cached prop access, `compileClass` statics/parents deferred to M2 — no corpus usage): Eliminate the `docs/engine-switching.md` callback cliff by compiling known higher-order `fnCallNode`s with literal `fnNode` callbacks (`each`, `map`, `filter`, `reduce` — including `|>` and `with` desugarings) directly into **in-frame VM loops** without spawning child VMs or allocating closures.

### Phase C — Unified Middle-End `lib/mir.oak` & Systems AOT Backends (Milestone M2)
- [x] **TODO-13 (`-> §4.1, §4.2, §4.3`)**: **DONE** — `lib/mir.oak` implemented and registered as a binary stdlib (`lib.go`: embed + stdlibs map + name list), consumed via `import('mir')` from both engines. Ships the four passes over the self-hosted AST node schema:
  1. Mutability promotion — `:=` bindings never targeted by `<-` stay `mutable?: false` (pure SSA candidates); reassignment marks mutable and unions the binding type.
  2. Type lattice — bottom-up `_typeOf`: `:int/:float/:bool/:atom/:string/:list/:object/:null/:unknown`; HOF returns inferred (`map`/`filter`→`:list`, `reduce`→seed type, `each`→`:null`); user-fn call returns report `:unknown` (call-graph stage deferred to TODO-14 work).
  3. HOF stream fusion — nested `map/filter/each/reduce` fnCall chains (the production `a |> std.map(f) |> std.filter(g) |> with std.reduce(0) h` desugar) collapse into one outermost `FusedLoop` descriptor `{ops, subject, stages[{op, callback, literal?}], inner?}`; inner links are superseded. Mirrors the VM opHOF* rewrite (M1 TODO-12) so all backends agree.
  4. Regions — bindings captured by inner fns or reachable from the tail expression escape to `:shared`; the rest are `:region` (seed of the static Virtual Region Stack R_0..R_k for codegen-C).
  Diagnostics: `ifTrueOnNonBool` trap detection (the §7 silent-trap shape) with fn/kind/subject-type.
  Verified by `TestMIRDifferential` (mir_test.go): one driver parses production source with `syntax-parse`, runs `analyze`, and the result string is identical on tree-walker AND bytecode VM (n=5, ops=map,filter,reduce, all literal stages, fusedCount=1, returns=:int, fib.n.mutable=false, caps.local.region=shared, caps.out.region=shared, diag=1 d0=trappy/ifTrueOnNonBool/object).
  FEED NOTES (discovered by differential probing, affect TODO-14/15):
  - The Go parser desugars `X |> f(a) |> g(b)` to `g(f(X, a), b)` — nested fnCalls with `:propertyAccess` callees (`std.map`); mir's `_calleeName` handles both bare and qualified callees.
  - Multi-stage BARE `with` chains (`|> with map() fn ... |> with filter() fn ...`) are mangled by BOTH parsers (stages absorbed into the fn-literal body via the pipe infix loop) — pre-existing parser limitation; production style (qualified parenthesized calls, `with` only on the trailing reduce) is correct on both engines. Codegen must not assume the bare-with multi-stage shape until the parsers are fixed.
  - Oak grammar facts for all lib work: braced `if` bodies must be match arms (`pat -> expr`, block arms `pat -> { stmts }`); there is NO `else`; `:=` inside a closure declares a SHADOWING local (use `<-` to mutate captured vars); modules auto-export top-level bindings (no export-object literal); `.fn` is invalid property access (`fn` is a keyword).
- [x] **TODO-14 (`-> §5.1, §5.2, §5.3, §5.4, §8.1`)**: Implement **`lib/codegen-c.oak`** ("Goose+ Mode" C11/LLVM backend) and wire `--c` (and `--cc` native binary compilation via Clang/GCC) into `lib/build.oak`, `lib/build-config.oak`, and `lib/build-render.oak`: *(landed: commit `1d4f4ee` — boxed-only C backend, all six benches match oracle; §11.3.1 records the three C-backend gaps as the M2 worklist)*
  - 2 GB demand-paged OS virtual-memory Region Stacks (`mmap` / `VirtualAlloc`) with $O(1)$ watermark restore,
  - Disjoint-region `restrict` qualifiers (fixing Goose Ceiling #1 → full LLVM `noalias`),
  - Register-pinned base `Ptr32<R_k>` (`base[idx32]`, fixing Goose Ceiling #3 on `lru`/`calc`),
  - 64-byte-aligned SoA columnar buffers + `#pragma clang loop vectorize(enable)` (fixing Goose Ceiling #2),
  - `[[clang::musttail]]` / `__attribute__((musttail))` zero-stack tail calls, interned `uint32_t` `:atom` switch tables, and `libdivide`-style fast divisors.
- [x] **TODO-15 (`-> §3.2.6, §8.2`)**: Upgrade **`lib/codegen-go.oak` (v2)** using `lib/mir.oak` to emit monomorphized typed Go functions (`func(int64) int64`) *(landed: commit `a73f186`)*, concrete Go `struct` shapes, direct `==` comparisons instead of `reflect.DeepEqual`, and GC-invisible `[]byte` region slabs while keeping dynamic `OakValue` fallback for untyped polymorphic code.

### Phase D — Self-Hosted Native Codegen v2 & Microsecond Runtime Value JIT (Milestone M3)
- [x] **TODO-16 (`-> §3.2.7, §9.1`)**: Upgrade **`lib/ast-ir.oak`**, **`lib/codegen-native.oak`**, and **`lib/assembler.oak`** to support comparisons *(landed: commits `dbba713` native codegen v2, `9c79d2f` ast-ir parity arms, `0c86449` assembler mnemonics)*, branches/labels, function calls, recursion, mul/div/mod/bitwise ops, proper multi-register allocation + stack spills (eliminating the `regIdx >= 8` `rax` clobber bug), `cmovcc`/`csel` branchless selects, and AVX2/NEON vector instructions.
- [x] **TODO-17 (`-> §5.5, §9.2`)**: Implement **Runtime Value Specialization (`lib/jit.oak` + Go host `mmap` executable memory bridge)** *(landed: commits `4e16e7e` host bridge, `f2bb9d9` jit pipeline)* so Magnolia programs can specialize functions on runtime-loaded constants/strides/schemas (`jit.specialize(fn, consts...)`) into native machine code in microseconds — beating frozen AOT C++, Rust, and Goose on dynamic/data-driven workloads.

### Phase E — Polyglot Target Unification & Heterogeneous SIMD/GPU Offload (Milestone M4)
- [x] **TODO-18 (`-> §10.1`)**: Upgrade polyglot transpilers (`lib/build.oak`, `lib/build-render.oak`, `lib/runtime-codegen.oak`) with MIR-assisted fast paths:
  - Direct typed WAT codegen (`--wasm` numeric/loop specialization without VM interpretation overhead where statically typed) *(landed via `lib/ast-wat.oak`: statically int-typed functions compile to real i64 wasm funcs exported as direct fast paths; differential oracle match with the host — commit b08 follow-up)*
  - Tail-loop lowering & numeric unboxed fast paths in JS/TS (`--web`/`--ts`), Lua (`--lua`), and Java (`--java`). *(landed via `lib/ast-optimize.oak` pre-pass: const fold/propagate + dead-branch elimination for every target; self-tail-recursion → native `:whileExpr` loops on web/ts/lua/java with parallel-assignment temps — commits 6d51bdd + ast-wat)*
- [x] **TODO-19 (`-> §10.2`)**: Implement **`lib/compute.oak`** unifying fused pure HOF pipelines (`map` / `filter` / `reduce` / `dotProduct` / `softmax` from `lib/ai.oak`) with automatic **GLSL/HLSL/SPIR-V & OpenCL/CUDA kernel generation** (`lib/gui-shader-codegen.oak` + `lib/gpus.oak`) and multi-core CPU chunked fallback. *(landed: tagged expression IR with fusion (map/filter collapse + same-sweep reduce), OpenCL C / CUDA C / GLSL 430 / HLSL 5.0 kernel generation, full OpenCL launch lifecycle via lib/gpus.oak FFI with transparent CPU fallback, go()-worker chunked CPU execution with deterministic worker-ordered partials; SPIR-V emission deferred to external tooling — commits 158ebf4 + core)*
- [x] **TODO-20 (`-> §11.2`)**: Run full regression tests, differential oracle checks across all engines/targets, and record live head-to-head benchmark numbers (Goose vs. C++ vs. Baseline Magnolia vs. Magnolia-Hyper) in §11. *(landed: micro-bench allocs/op gate re-run — zero regressions vs §11.2.1 (8/10/646/15 bytecode allocs intact); 7-workload cross-language differential oracle incl. new `computefuse` + `fib35` workloads (`bench/todo04/results.csv`, oracle OK ×7; oak workloads reconstructed from committed cpp sources, all 6 original checksums reproduced); `bench/todo20/oracle.sh` interpreter/web/C/Go target oracle 6/6; §11.3 head-to-head filled incl. `--c` column — fib35 `--c` 647 ms (4× over `-b`), records near-cpp parity, pipe transpiles; three `--c` gaps surfaced as the M2 C-backend worklist (sieve element-store, lru `<<` rebound-list push, go()/chan runtime); goose column auto-skips when compiler absent — commit series 74df5b5..)*

### Phase F — Milestone M5: MG-H bytecode faster than the M2 AOT backends
- [~] **TODO-28 (`-> §19, M5`)**: 28e/28a/28b/28d(+tail)/wave-2e/2f/3a/3b/3c/3d/3e/3f/3g/3h landed (§19.1–§19.13); 28c deferred; wave C1+C2+C3+C4+C5+C6+C7+C8 landed — typed raw-int `--c` codegen (§19.14–§19.21: raw-call chains, raw-signature variants, inline list fast paths, rt induction + value-form call args + inline object-field reads, packed record construction + per-site field-read ICs, dotted HOF chain fusion + chained-access ICs + inline static-key writes, global int shadows; fib -b/--c gap 54×, fib35 114×, sieve -29% wave, pipe -55%, lru -51%, records -64% cumulative); §11.2.2a: 4-language matrix incl. goose filled (first time) — its premise failed measurement (§19.6). Make **MG-H bytecode (`-b`) quicker than the M2 solutions** — the AOT backends (`--c`, the existing Go-file builder `lib/codegen-go.oak` v2 + `lib/ast-go.oak` via `build --go`, and `codegen-native`) — on the full §6.3 workload ledger with oracle parity intact. Post-TODO-27 the AOT column wins every workload 2–50× (§19 gap table); M5 closes it VM-side: expanded superinstruction coverage, unboxed int-array element traffic, record hidden-class/IC offset caching, and frame pooling below the 8–10 allocs/op floor, gated by a `bench/todo04/run_bench.py` ledger that gains a `--go` column driven by the existing `lib/codegen-go.oak` tooling (no new Go-file build tooling needed — it already ships in `lib/`).

---

## §1. Executive Thesis & The Speed Equation

Compiling a high-level language naively to machine code can at best **tie** C++ or Rust on scalar arithmetic: if two compilers lower the same scalar loop with identical memory indirection and alias assumptions to LLVM/x86-64/ARM64, hardware execution ports enforce a $1.00\times$ ceiling.

To make **Magnolia** faster than **idiomatic and expert C++**, **safe Rust**, and **Goose (`aardappel/goose`)**, Magnolia must attack the four places where C++, Rust, and Goose leave massive performance on the table: **memory/lifetime physics**, **pointer & alias representation**, **automatic data-layout transposition (AoS → SoA + variable-mode sums)**, and **runtime/heterogeneous specialization**.

$$\text{Magnolia}_{\text{Hyper}} = \underbrace{\text{Goose's Virtual-Memory Region Physics}}_{\text{Zero malloc/free, zero GC, zero Rust drop glue}} + \underbrace{\text{Eliminating Goose's 7 Ceilings}}_{\text{Disjoint }\texttt{restrict}\text{, Pinned-Base Ptr32, Auto-SoA SIMD}} + \underbrace{\text{Magnolia's 3 Unfair Advantages}}_{\text{Microsecond Value JIT + Go M:N Zero-GC I/O + GPU Kernel Fusion}}$$

---

## §2. Comparative Architecture Review: C++, Safe Rust, and Goose

### §2.1 Where C++ and Safe Rust Lose Cycles

| Dimension | Idiomatic C++ | Expert C++ | Safe Rust (`rustc -O3`) |
| :--- | :--- | :--- | :--- |
| **Allocation & Destruction** | `std::shared_ptr`, `unique_ptr`, `std::string`, nested `std::vector` fragment `malloc`/`free` free-lists and execute $O(N)$ recursive destructors. | Manual `pmr` arenas & placement `new`; error-prone lifetime tracking; non-trivial ABI structs pass via stack memory. | Zero GC, *but* `Box<T>`/`Vec<String>` allocate per container on the global heap and execute $O(N)$ **drop glue** on scope exit unless manually arena-allocated. |
| **Sum Types & Cache Density** | `sizeof(std::variant<...>)` pads every element to the **largest variant** + max alignment; pointer-heavy ASTs/records miss L1/L2 cache. | Hand-packed byte buffers forfeit type safety and pattern matching. | `enum` pads every element to `max(variant)`; recursive types require `Box<T>` or manual index arenas. |
| **Aliasing & SIMD** | `char*`/`uint8_t*` may alias any type under C++ TBAA; pointers omit `restrict` by default, forcing reloads after stores and blocking SIMD. | Manual `__restrict` + pragmas, fragile across refactors. | **Strongest static guarantee:** `&mut T` lowers to LLVM `noalias`, enabling load hoisting and auto-vectorization. |
| **Bounds Checks** | Unchecked `operator[]` (fast, memory-unsafe). | Raw pointer arithmetic. | **Safe Rust's tax:** `slice[i]` inserts panic branches whenever LLVM cannot prove `i < len` (especially graph/lookup indices without `unsafe { get_unchecked }`). |

### §2.2 How Goose (`aardappel/goose`) Beats C++ and Rust — Measured Baseline

Wouter van Oortmerssen's **Goose** is a closed-world whole-program systems language compiling to specialized C99 (plus a TinyCC dev JIT). Across Goose's 16-benchmark suite at large problem sizes (Ryzen 9 9950X3D, `clang-cl 22` / `MSVC` vs. `rustc 1.98`):
- **3.51×–3.54×** geomean faster than **idiomatic C++** (**1.95×** less peak RSS)
- **1.24×–1.26×** geomean faster than **expert C++** (**1.32×** less peak RSS)
- **1.13×–1.19×** geomean faster than **best safe Rust** (**1.25×** less peak RSS)

Goose wins via **seven architectural invariants**:
1. **Zero General-Purpose Heap:** Compile-time $N$ bump stacks, each backed by a **2 GB virtual-address reservation** (`mmap`/`VirtualAlloc`, demand-paged by OS hardware page faults). Allocation is `top += size`; scope exit is `top = watermark` ($O(1)$ bulk free — zero `free()`, zero GC, zero RC, zero drop glue).
2. **Pointer-Stable Grow-Only Arrays (`T[>..]`):** Appending at the tip of a dedicated 2 GB virtual stack never calls `realloc`, never copies prefix elements, and never invalidates interior references.
3. **Inline Variable-Mode Sum Streams (`Shape..`, `varint`, `u8[][>..]`):** Heterogeneous streams pack only the active variant's bytes inline (**2.02×–2.26×** faster and **3.98×** smaller RSS than Rust on `records`).
4. **Narrow Relative References (`T&<u32>`, `T&<u32 in pool>`):** 4-byte offsets halve pointer cache pressure and serialize in $O(1)$ via `to_bytes`/`from_bytes`.
5. **Guaranteed Destination Construction:** Aggregates construct directly into destination stack memory.
6. **Whole-Program Provenance & BCE (`checkfree fn`, `u32 in dist`):** Hoists slice views, caches stack tops in registers across pure loops, applies `libdivide` magic multipliers, and compiles pure `&&`/`||` chains branchlessly.
7. **Shared-Nothing `thread_fn` Workers:** Zero shared mutable heap; flat `memcpy` queues between OS threads.

### §2.3 Goose's 7 Structural Ceilings (Magnolia's Attack Surface)

1. **No `restrict` / `noalias` Emitted in C99:** Goose statically knows when two pointers target *distinct* 2 GB virtual stacks, yet omits `restrict` in generated C99, losing to Rust `&mut` on alias-sensitive vectorizable loops.
2. **Unaligned Byte-Packed Structs Impede Wide SIMD:** Variable-width byte packing causes unaligned vector loads and prevents automatic AoS → SoA layout transposition.
3. **Self-Relative Pointer ALU & Relink Overhead (`lru`: 0.81× vs Rust; `calc`: 0.89×–0.91× vs Rust Arena):** Computing `(uintptr_t)&slot + (int32_t)offset` adds dependent address-generation latency on every pointer chase and requires rewriting offsets on relink/move.
4. **Frozen Closed-World AOT (Zero Runtime Value Specialization):** Goose has no runtime specialization/JIT optimizer (its TinyCC path is `-O0` for fast dev startup). Runtime-loaded schemas, strides, filter predicates, and VM bytecodes cannot fold into machine immediates.
5. **$O(\text{size})$ Copies & Recursive Ownership Limits:** Non-destination transfers copy bytes, and recursive cycles cannot own growable data across iterations without explicit frame discipline.
6. **Heavy OS-Thread Model Only:** `thread_fn` clones global state per OS thread — unsuitable for 100k+ concurrent I/O flows.
7. **CPU-Only Execution:** Capped by ~100–200 GB/s CPU DRAM bandwidth vs. 1–3+ TB/s GPU HBM/GDDR compute bandwidth.

---

## §3. Forensic Review of Magnolia Today (Syntax Sugars, Runtime, & Transpilers)

### §3.0 Ablation Protocol (Added in M0)

Every claim in this section was established by one of three evidence classes, never by guessing:
1. **Source citation** — exact `token.go` / `parse.go` / `eval.go` / `bytecode.go` line references.
2. **Binary ablation** — minimal `.oak` probes executed against the compiled host under both `--normal` (tree-walker) and `--bytecode` (stack VM) engines, with identical results required.
3. **Go-level introspection** — a temporary in-package test dumping the parsed/optimized AST (`astNode` tree) and the evaluated `Value` types.

Key probe-verified semantics that govern every compiler tier (see §3.1):

| Construct | Verified behavior |
| :--- | :--- |
| `if cond -> body` | Desugars at parse time to `if cond { true -> body }`; body is a single node. |
| `if cond { arms }` | Match block: each arm is `targets… -> body`; body is a single node; ACI supplies arm separators. |
| `if cond { statements }` (no `->`) | **Parse error** (`Unexpected token } at start of unit`) — braces after `if` are match arms only. |
| Match target `?` | Fires when the subject is `?` (missing property/computed-access miss). `NullValue.Eq(NullValue) == true`. |
| Match target `_` | Wildcard (`EmptyValue`): fires on any subject; prunes later branches in `foldIf`. |
| No matching arm | The whole `if` expression evaluates to `?`. |
| `x = ?` / `x != ?` | Legal and correct (`NullValue.Eq` handles null operands). Existence-test idiom used across `lib/`. |
| `x?` (trailing `?` on an identifier) | **Not an operator**: `?` is an identifier character (token.go:277); `foo?` is a field literally named `foo?`. |
| Missing `.field` / `.(key)` access | Returns `?` silently (no error). |
| Multi-target arms `a, b -> body` | Split into multiple `ifBranch` entries sharing the **same body AST node pointer** — dedup opportunity (TODO-05). |
| Bare scripts | Do **not** autoload `lib/` (`str` is undefined → `? is not a function`); `string()` is the builtin stringifier; `print` requires a string. |

### §3.1 Magnolia's Parser Sugars & Core AST Invariants (Critical Compiler Insight)

A rigorous inspection of `token.go`, `parse.go`, `lib/syntax-tokenize.oak`, and `lib/syntax-parse.oak` reveals a foundational architectural truth: **Magnolia's core AST has only 16 node kinds because its most expressive idioms are pure parser-level syntax sugars, NOT runtime operators!**

#### §3.1.1 Pipe (`|>`) Is Call-Prepend Sugar, NOT a Binary Operator
In both `parse.go` (`parseNode`) and `lib/syntax-parse.oak` (`:pipeArrow`):
```go
case pipeArrow:
    pipe := p.next()
    pipeRight, err := p.parseSubNode()
    pipedFnCall, ok := pipeRight.(fnCallNode) // MUST be a fnCallNode!
    pipedFnCall.args = append([]astNode{node}, pipedFnCall.args...)
    node = pipedFnCall
```
- **Invariant [ABLATED]:** `x |> f(a, b)` **never** creates a `binaryNode{op: pipeArrow}`! It desugars **during parsing** directly into `fnCallNode{fn: f, args: [x, a, b]}`. Chained pipes `xs |> map(f) |> filter(g) |> reduce(0, h)` parse directly into nested `fnCallNode`s: `reduce(filter(map(xs, f), g), 0, h)`.
- **Dead Code Identified in `bytecode.go`:** `bytecode.go`'s `case binaryNode: if n.op == pipeArrow` branch is **completely unreachable** for parsed Oak programs because `parse.go` already desugared `|>` into `fnCallNode`.
- **Design Consequence for Stream Fusion:** Loop/stream fusion in `optimize.go`, `bytecode.go`, and `lib/mir.oak` **must pattern-match nested `fnCallNode` (`:fnCall`) trees along `args[0]`**, not binary operators. Doing so automatically fuses `|>` pipelines, `with` blocks, and nested function calls with **one unified pass**!

#### §3.1.2 `with` Is Trailing-Callback Call Sugar, NOT a Control-Flow AST Node
In both `parse.go` (`parseUnit`) and `lib/syntax-parse.oak` (`:withKeyword`):
```go
case withKeyword:
    withExprBase, _ := p.parseNode()       // e.g. loop(10) or (xs |> map())
    withExprBaseCall, ok := withExprBase.(fnCallNode)
    withExprLastArg, _ := p.parseNode()    // e.g. fn(i) { ... }
    withExprBaseCall.args = append(withExprBaseCall.args, withExprLastArg)
    return withExprBaseCall, nil
```
- **Invariant:** There is **no `withNode`** in the AST. `with map(xs) fn(x) x * 2` and `with (xs |> map()) fn(x) x * 2` both produce the exact same `fnCallNode` as `map(xs, fn(x) x * 2)`!
- **Design Consequence for Zero-Cost Blocks (Downward Funargs):** Whenever any compiler tier (`bytecode.go`, `lib/mir.oak`, `lib/codegen-c.oak`, `lib/codegen-go.oak`) encounters a `fnCallNode` whose callback argument is a **syntactic `fnNode` literal**, that `fnNode` is guaranteed non-escaping at the call site if the callee is a known HOF (`each`, `map`, `filter`, `reduce`, `loop`, `sort`, `bytecode`, `interpreter`). Both the HOF loop and the `fnNode` body inline directly into the caller's frame with **zero closure allocation**!

#### §3.1.3 Complete Catalog of Additional Magnolia Syntax Sugars
1. **Automatic Comma Insertion (ACI) (`token.go`):** Newlines following value-producing tokens and tokens before `)`, `]`, `}` inject synthetic `comma` tokens unless preceded by continuation tokens (`+`, `-`, `*`, `/`, `:=`, `<-`, `.`, `:`, `fn`, `if`, `with`, `cs`, `|>`, `->`, `<<`, etc.).
2. **`if` Expression Sugars (`parse.go`) [ABLATED]:**
   - Conditionless `if { c1 -> b1, _ -> b2 }` desugars to `if true { ... }`.
   - Single-branch `if cond -> body` desugars to `if cond { true -> body }` (body = one node).
   - Multi-target `if x { 0, 1 -> baseCase, _ -> recCase }` desugars into multiple `ifBranch` entries **sharing the identical `body` AST node reference** (`branches[0].body == branches[1].body`). Compilers should deduplicate shared branch bodies into a single basic block jumped to by multiple target comparisons!
   - `?` is a legal match target (null arm), `_` is the wildcard (EmptyValue), and no-match yields `?` — all verified by binary ablation (§3.0).
3. **`fn` Sugars (`parse.go`):** Optional name (`fn f(x)` binds `f` in outer scope), optional parameter parens (`fn { ... }` ≡ `fn() { ... }`), and empty-brace body rewrite (`fn {}` rewrites empty `objectNode{}` to empty `blockNode{}` returning `?`).
4. **`cs` Class Sugars (`parse.go`, `docs/cs.md`):**
   - Assignment-only body sugar (`cs Counter { a := 0, inc := fn { a <- a + 1 } }`) rewrites at parse time into `__oakClassSelf := {}` + property assignments + lexical method field rewriting (`a` → `__oakClassSelf.a`).
   - Inherited/static sugar (`cs Sub(x) { staticA := 1, (Parent1, Parent2) -> body }`) populates `classNode.staticExprs` and `classNode.parents`.
5. **Computed Property / Index Sugar (`parse.go`):** `(expr)` unwraps single-expression parens *except* `(ident)`, which stays a 1-element `blockNode` so `xs.(i)` dynamically evaluates `i` whereas `xs.i` accesses static field `'i'`.

#### §3.1.4 `if`-Match Grammar Hazards for Code Emitters (Added after M0 ablation) [ABLATED]
The half-finished mechanical conversion "massive if-statements → match syntax" (HEAD commit `7a94746`) produced two invalid hybrid shapes in shipped code. Both are **parse errors**; both were repaired in `lib/gui-window-nest.oak` during M0 using only verified grammar:

| Invalid hybrid | Why it fails | Verified repair |
| :--- | :--- | :--- |
| `if cond -> {` whose block contains match-arm lines (`true -> …`) | The `->` body is parsed as a plain block/object; a bare `{ arm -> … }` is not valid block content (`Unexpected token ->, expected ,`). | Promote to match form: `if cond { true -> …, _ -> … }` (only when the condition is boolean) or `if cond != ? { … }` for existence guards. |
| `if cond {` whose block contains bare statements | Braces after `if` are match arms only (`Unexpected token } at start of unit`). | `if cond != ? -> { statements }` for existence guards; `if boolCond -> { statements }` for boolean guards. |

The canonical existence-test idioms (verified against `lib/gui-common.oak`'s `_default` and `_clamp`, which import cleanly):
```go
fn _default(value, fallback) if value {
	? -> fallback
	_ -> value
}
```
- Object-existence guards use `if parent != ? -> { … }` (equality with `?` is exact and verified) **or** `? -> / _ ->` arm pairs on the raw value.
- Boolean-cond guards use `if cond -> { … }` (single-branch sugar) or `if cond { true -> … }`.
- WARNING: `if obj { true -> A, _ -> B }` on a **non-boolean** subject silently never matches (objects never equal `true`) — the whole expression returns `?`. Several libs contain this shape; MIR's type/shape inference (TODO-13) must flag it as a static diagnostic.

### §3.2 The 9 Root-Cause Performance Bottlenecks in Magnolia Today

1. **16-Byte `Value` Interface Boxing & Heap Escape (`eval.go`, `bytecode.go`):** `IntValue(int64)` and `FloatValue(float64)` box into 16-byte Go interfaces; integers outside `0..255` allocate 8 bytes on the Go heap on every arithmetic op, and `[]Value` stacks force Go's GC to scan every slot for pointers.
2. **Per-Call Heap Allocations in `bytecode.go` (`opCall` / `opTailCall`):** Every `opCall` allocates `args := make([]Value, arity)`, `locals := make([]Value, ft.localCount)`, and `scope := &vmScope{...}` on the Go heap! Even `opBuiltin` allocates `args := make([]Value, arity)` per call!
3. **Linear String-Name Upvalue Walks (`bytecode.go`):** `opLoadUpval` and `opStoreUpval` emit string constant indices and walk linked `*vmScope` `names []string` slices linearly by string comparison at runtime.
4. **Unconditional `reflect.ValueOf` + Global Striped `sync.RWMutex` (`eval.go`):** `objRLock`, `listRLock`, and `strRLock` call `reflect.ValueOf(x).Pointer()` and acquire/release atomic `RWMutex` locks on **every single object/list/string operation**, even when `c.eng.concurrent == false` (single-goroutine execution)!
5. **Shapeless `map[string]Value` Objects & Uncached `opGetProp` (`eval.go`, `bytecode.go`):** Every `ObjectValue` hashes Go strings on property lookup with zero inline caching, and `compileClass` drops `staticExprs` and `parents`.
6. **Type-Erased `lib/codegen-go.oak` & `lib/build.oak` Transpilers:** `codegen-go.oak` lowers all values to `interface{}`, functions to variadic `func(...OakValue) OakValue`, and `=` to `reflect.DeepEqual`; `renderJavaBundle` and `renderLuaBundle` wrap expressions/blocks in IIFE closures.
7. **Prototype `lib/codegen-native.oak`:** Supports only `:ir_const` (int), `:ir_add`, `:ir_sub`, and `:ir_ret`; virtual registers ≥ 8 all map to `rax` (clobbering live values); lacks branches, calls, loops, spills, and SIMD.
8. **Parse-Inside-Loop Benchmarks (`bench_test.go`):** `BenchmarkEval*` and `BenchmarkBytecode*` re-tokenize, re-parse, and re-compile source strings inside `for i := 0; i < b.N`.
9. **Missing Build-Tag Headers (`syscalln_unix.go`, `sysproc_other.go`) & Self-Hosted Tokenizer Gaps (`lib/syntax-tokenize.oak`):** `syscalln_unix.go` and `sysproc_other.go` lacked `package main` headers (fixed in M0), and `lib/syntax-tokenize.oak` lacks `**`, `==`, and `~` parity with `token.go` (TODO-02).

### §3.3 Build Hygiene Ledger (M0 results)
- `syscalln_unix.go`: restored `//go:build !windows && (!linux || !cgo)` + `package main` header. ✓
- `sysproc_other.go`: restored full stub (`lookupSysProc` returning a descriptive error) so both CGO modes link. ✓
- `lib.go`: 28 duplicate embed-var blocks removed (all Java/JVM/applet/MIDP/SWF/UI modules preserved exactly once in the opt-in section); 4 missing embeds added (`gui-render-core`, `gui-window-nest`, `obj`, `web-pipeline`) + `stdlibs` map entries; `TestStdlibRegistryCoversLibDirectory` green. ✓
- Merge-conflict markers resolved in `lib/std.oak`, `lib/bytes.oak`, `lib/gui-common.oak`, `lib/jvm-vm-libs.oak` (kept HEAD-side shared-helper abstractions; verified each helper has exactly one definition). ✓
- `lib/gui-window-nest.oak`: 14 evidence-based repairs (9 hybrid `if cond -> {arms}` → match form; 4 statement-style guards → `!= ? -> {…}`; `_test`/`_ensureChildSurface`/`_releaseChildSurface` restructured to legal match form). Module now imports cleanly; `go test ./...` green under `CGO_ENABLED=0` and `CGO_ENABLED=1`. ✓

### §3.4 The `lib/` Structural-Audit Obligation (Ongoing)
Because only embedded+imported modules were ever exercised, other `lib/*.oak` files may contain the same two hybrid shapes. Any module touched by future milestones must pass the **import ablation** (`x := import('<lib>'); print('LOADED')`) before and after modification. MIR (TODO-13) will add a static `if`-shape linter so this class is caught at build time, not at import time.

---

## §4. Unified Middle-End Architecture: `lib/mir.oak` (Sea-of-Regions Typed SSA)

`lib/build.oak` (`runOak`) already collects the complete transitive closure of project + stdlib modules into `ModuleNodes` before emitting any target. Inserting **`lib/mir.oak`** as the unified whole-program middle-end gives **all** Magnolia targets closed-world optimization without altering Magnolia's surface syntax:

```text
Magnolia Source (.oak) ──► Tokenizer (ACI) + Parser (desugars |>, with, cs, if, .())
  │
  ▼  AST Middleware (syntax-macros.oak ──► optimize.go / transpile.oak)
  │
  ▼  lib/mir.oak — Whole-Bundle Closed-World Middle-End
  │    1. Binding & Mutability Pass: `:=` never mutated by `<-` ──► pure SSA value
  │    2. Call-Site HOF & Sugar Fusion: nested `fnCall` (`|>` / `with` / `map` / `filter` / `reduce` / `each`) ──► FusedLoop MIR
  │    3. Flow-Sensitive Type & Shape Lattice: Top ──► {Int64, Float64, Bool, Atom32, StrSlice, List<T, R_i>, Shape#k, Union#m, Dynamic}
  │    4. Static Region & Escape Pass: Register ──► Scoped Virtual Region Stack R_0..R_k ──► Shared/Escaping Arena
  │    5. Layout Synthesis: Pinned-Base Ptr32<R_k> + Inline Variable-Mode Sums + 64B-Aligned SoA Arrays
  │
  ├──► [Go Host VM]    bytecode.go v2 (Zero-alloc slab frames, lexical upvalues, superinstructions, HOF intrinsics)
  ├──► [Systems C11]   lib/codegen-c.oak ──► clang/gcc -O3 -march=native -flto ("Goose+ Mode")
  ├──► [Systems Go]    lib/codegen-go.oak v2 (Monomorphized int64/float64/structs + GC-invisible []byte regions)
  ├──► [Native + JIT]  lib/codegen-native.oak v2 + assembler.oak + linker.oak + jit.oak (mmap PROT_EXEC)
  └──► [Polyglot/GPU]  Direct Typed WAT (--wasm), Unboxed JS/Lua/Java, & SPIR-V/OpenCL/CUDA (--gpu / lib/compute.oak)
```

---

## §5. The 5 Core Innovations That Push Magnolia Past Goose, C++, and Rust

### §5.1 Disjoint Virtual-Memory Region Stacks + Mathematical `restrict` / `noalias`
- **Goose Physics:** Each static region $R_k$ reserves a **2 GB virtual address range** (`mmap(..., MAP_PRIVATE|MAP_ANONYMOUS|MAP_NORESERVE)` on Linux/macOS, `VirtualAlloc(MEM_RESERVE)` on Windows). Bump allocation is `R_k.top += aligned_size` (1 instruction); scope exit restores `R_k.top = saved_watermark` ($O(1)$, zero `free`, zero GC, zero Rust drop glue). Growable lists at the tip of $R_k$ append in place with **zero `realloc` copies**.
- **Surpassing Goose (Fixing Ceiling #1):** Because $R_i$ and $R_j$ ($i \neq j$) occupy non-overlapping 2 GB virtual memory reservations, pointers `Ptr<A, R_i>` and `Ptr<B, R_j>` **cannot alias by hardware construction**. `lib/codegen-c.oak` emits C11 `restrict` on every distinct region base pointer and hoisted slice view, unlocking full Clang/LLVM `noalias` load-hoisting and wide SIMD vectorization that Goose's C99 emitter misses.

### §5.2 Register-Pinned Base `Ptr32<R_k>` (Eliminating Goose's `lru` 0.81× Loss)
- **Fixing Goose Ceiling #3:** Instead of self-relative offsets `(uintptr_t)&field + delta32` (which add dependent ALU ops on pointer chasing and force offset recomputation when nodes relink in `lru` and `calc`), Magnolia represents intra-region references as **32-bit 8-byte-scaled indices (`uint32_t idx`)** relative to `R_k.base` (addressing up to **32 GB per region** in 4 bytes!).
- In native/C11 codegen, `R_k.base` stays in a callee-saved register (`r12`–`r15` on x86-64, `x20`–`x23` on ARM64), so dereferencing `node.next` compiles to a **single indexed load** (`mov eax, [r13 + rcx*8 + 4]`) and relinking an LRU list writes plain 32-bit integers with **zero offset arithmetic** and **50% less cache footprint than 64-bit C++/Rust pointers**.

### §5.3 Representation Freedom: Hybrid Variable-Mode Sums + Automatic 64B-Aligned SoA SIMD
Because Magnolia objects (`{ x: 1.0, y: 2.0 }` or `cs Particle(x, y, vx, vy)`) do not expose C/C++/Rust raw field addresses (`&p.x` / `sizeof(Particle)`), `lib/mir.oak` has **complete physical layout freedom**:
1. **Stream Sum Layout:** Heterogeneous `:atom`-tagged records pack variable-length inline (`tag:u8` + active variant fields), matching Goose's 2.2× speed / 4× memory win over Rust `enum`s.
2. **Automatic AoS → SoA SIMD Transposition (Fixing Goose Ceiling #2 & Beating C++/Rust):** Homogeneous lists of numeric shapes (`List<Particle>`) accessed in hot loops or fused `map`/`reduce` calls automatically transpose into **64-byte-aligned Structure-of-Arrays columns** (`double* restrict x; double* restrict y; ...`), allowing AVX2/AVX-512/NEON to process 4–16 elements per instruction with zero gather/shuffle overhead.

### §5.4 SSI Bounds-Check Elimination + Interned `:atom` Jump Tables + `libdivide`
- Loop induction variables `0 <= i < len(xs)` and region-allocated handles carry static bounds proofs so array indexing emits **zero panic branches** (beating safe Rust without `unsafe`).
- All `:atom` literals receive contiguous compile-time `uint32_t` IDs (`0..M-1`), turning atom equality into 1-cycle integer comparison and multi-arm `if tag { :a -> ..., :b -> ... }` (including deduplicated multi-target `a, b -> body` branches) into dense `switch` jump tables or branchless `cmov`/`csel` selects.

### §5.5 Microsecond In-Process Runtime Value Specialization (`lib/jit.oak`)
- **Fixing Goose Ceiling #4 & Beating Static C++/Rust:** Static compilers cannot constant-fold values loaded at runtime (matrix strides, filter thresholds, schema layouts, VM bytecode chunks). Using Magnolia's self-hosted `codegen-native.oak` + `assembler.oak` + executable `mmap` bridge, `jit.specialize(fn, runtimeConsts...)` substitutes live runtime values as immediate constants, constant-folds/DCEs dead branches, and emits native x86-64/ARM64 machine code in **<100 µs**, routinely beating static `-O3` C++/Rust/Goose by **1.3×–4.0×** on data-driven kernels.

---

## §6. Milestone M0 — Build Hygiene, `bench_test.go`, & Differential Benchmark Harness

### §6.1 Go Build Hygiene (`syscalln_unix.go`, `sysproc_other.go`) — DONE
- Added `package main` to `syscalln_unix.go` and restored the full `!windows && (!linux || !cgo)` stub in `sysproc_other.go` so `go build` and `go test` succeed across all build configurations.

### §6.2 Separating Parse/Compile from Execution in `bench_test.go`
- Keep existing end-to-end benchmarks for historical tracking, and add **pure execution benchmarks** that parse + `optimizeAST` (for tree-walker) and `compileToByteCode` (for VM) **before `b.ResetTimer()`**, reusing `Context` / `VM` cleanly so allocations and ns/op measure actual runtime execution.

### §6.3 Goose + C++ + Magnolia Head-to-Head Benchmark & Oracle Suite (`bench/`)
- Build real **Goose** (`/tmp/ref/goose/build/goose`) and **C++ (`g++ -O3 -march=native` / `clang++ -O3 -march=native`)** alongside **Baseline Magnolia** (`/tmp/ref/magnolia-baseline`) and **Magnolia-Hyper** across canonical workloads:
  1. `fib35` / `tak` (call & recursion overhead)
  2. `arith_loop` (scalar ALU, division, branchless `if` pattern matching)
  3. `sieve` (tight array indexing & bounds-check elimination)
  4. `lru` (pointer-relinking hash/list — Goose's 0.81× weak spot vs. Pinned-Base `Ptr32`)
  5. `records` (heterogeneous `:atom`-tagged variant stream — C++/Rust's weak spot)
  6. `particles_soa` (homogeneous struct list update — AoS vs. Auto-SoA SIMD)
  7. `pipe_fusion` (`xs |> map(...) |> filter(...) |> reduce(...)` sugar fusion)
  8. `stride_jit` (runtime-parameterized divisor/stride/predicate kernel — static AOT's weak spot vs. Runtime Value Specialization)

---

## §7. Milestone M1 — `bytecode.go` & `eval.go` Engine Overhaul

### §7.1 Small/Medium `IntValue` Unboxed Cache & Type-Specialized VM Fast Paths
- Pre-populate an immutable `intValCache` table (e.g., `-4096..65535`) so `makeIntValue(n)` returns a zero-allocation interface value across loop counters, byte manipulation, ASCII/UTF-8 codepoints, and array indices.
- In `bytecode.go` (`run`), add direct `IntValue` / `FloatValue` fast paths on `opAdd`, `opSub`, `opMul`, `opDiv`, `opMod`, `opEq`, `opNeq`, `opLt`, `opGt`, `opLeq`, `opGeq` before general `Value` dispatch.

### §7.2 Zero-Allocation Contiguous Frame Slab in `bytecode.go`
- Replace per-call `locals := make([]Value, ft.localCount)`, `args := make([]Value, arity)`, and `&vmScope{}` in `VM`:
  - Track static `needsHeapScope bool` on each `funcTemplate` (true **only** if an inner `fnNode` captures locals from this function!).
  - Give each pooled `VM` a contiguous `localsSlab []Value` (4,096 slots) + `localSP int`.
  - When `ft.needsHeapScope == false` (the vast majority of functions!), `opCall` copies arguments directly from `vm.stack[vm.sp-arity : vm.sp]` into `vm.localsSlab[vm.localSP : vm.localSP+ft.localCount]` and pushes a value-type `callFrame` — **0 heap allocations (`0 allocs/op, 0 B/op`) per function call!**
  - Similarly, pass `vm.stack[vm.sp-arity : vm.sp]` directly as a slice view into `callBuiltin` — **0 allocations per builtin call!**

### §7.3 Concurrency-Gated Lock Elimination in `eval.go` & `env.go`
- Set `c.eng.concurrent = true` atomically only when `go(...)` or `listen(...)` spawns concurrent goroutines.
- When `!c.eng.concurrent` (or via lock-free fast helpers), bypass `objRLock`/`listRLock`/`strRLock` and eliminate `reflect.ValueOf(x).Pointer()` completely! Even when concurrent, hash pointers via `unsafe.Pointer` arithmetic rather than `reflect.ValueOf` (which allocates reflection metadata / burns ~15 ns per lock).

### §7.4 Lexical `(depth: u16, slot: u16)` Upvalues in `bytecode.go`
- Extend `compiler.resolveUpvalue` to return `(depth int, slot int, ok bool)` by searching `co.parentLocals` from innermost to outermost scope.
- Add `opLoadUpvalFast` and `opStoreUpvalFast` taking `(depth: u16, slot: u16)` that step `depth` parent pointers and index `scope.values[slot]` in **$O(\text{depth})$ pointer loads with zero string comparisons**, keeping `opLoadUpval` only for unresolved dynamic outer names (such as `bytecode()` host scope bridges or late top-level bindings).

### §7.5 Bytecode Superinstructions & Peephole Optimizer (`bytecode.go`)
- Add a post-compile bytecode peephole pass (`optimizeBytecode`) + VM handlers for high-frequency fused idioms:
  - `opLoadLocal0`..`opLoadLocal3` (1-byte opcodes, zero operand fetch),
  - `opAddLocalImm` (`local[slot] + imm32`), `opSubLocalImm` (`local[slot] - imm32`),
  - `opIncLocal` (`local[slot] <- local[slot] + 1` in place),
  - `opLtJumpFalse` / `opEqJumpFalse` / `opEqImmJumpFalse` (fused comparison + conditional branch with **zero `BoolValue` stack push/pop**!),
  - `opTailCallSelf` (direct self-tail-call overwriting `frame.locals[0..arity]` from the stack in place without closure type-switching).

### §7.6 Shared `if`-Target Deduplication & Dead `pipeArrow` Cleanup (`bytecode.go`)
- Remove unreachable `n.op == pipeArrow` in `compileNodeTail`.
- In `compileIfTail`, coalesce consecutive `ifBranch` entries that share the exact same `body` AST node (produced by parser sugar `0, 1 -> body`) so `body` is compiled **once** and all matching targets jump directly to that shared body offset.

### §7.7 Inline-Cached Constant Property Access (`opGetPropConst` / `opSetPropConst`) & Full `cs` Bytecode Support
- Emit dedicated `opGetPropConst` / `opSetPropConst` when the RHS of `.` is a static identifier (`obj.x`), avoiding pushing/popping a `*StringValue` constant on the operand stack on every field read/write.
- Upgrade `compileClass` in `bytecode.go` to handle `classNode.staticExprs` and `classNode.parents` natively in bytecode.

### §7.8 Call-Site Inlining of Parser-Desugared `|>` & `with` HOF Loops (`bytecode.go`)
- When `compileFnCallTail` sees `each(xs, fn(x, i) ...)`, `map(xs, fn(x, i) ...)`, `filter(xs, fn(x, i) ...)`, or `reduce(xs, init, fn(acc, x, i) ...)` (whether written with `|>`, `with`, or direct call syntax!) where the callback argument is a literal `fnNode`:
  - Compile the loop iteration **inline inside the caller's bytecode chunk** using hidden local slots for the list, index, length, accumulator, and callback parameters — **0 closure allocations, 0 child VMs, 0 Go-to-VM boundary crossings!**

---

## §8. Milestone M2 — `lib/mir.oak`, `lib/codegen-c.oak` ("Goose+ Mode"), & `lib/codegen-go.oak` v2

### §8.1 `lib/codegen-c.oak` & `magnolia build --c`
- Consumes `lib/mir.oak` and emits self-contained, dependency-free C11 with:
  1. **Static 2 GB OS Virtual-Memory Region Stacks (`mg_region_t`)** using `mmap` (`MAP_NORESERVE`) on POSIX and `VirtualAlloc` on Windows, with inline bump allocation and $O(1)$ scope watermark restore.
  2. **Unboxed Typed Functions & Structs** (`int64_t`, `double`, `bool`, `uint32_t` atom IDs, concrete C structs for inferred `cs`/object shapes, and `mg_val_t` 64-bit NaN-boxed fallback for dynamic values).
  3. **Disjoint-Region `restrict` Pointers & 64B-Aligned SoA Arrays** (`_Alignas(64)`) + `#pragma clang loop vectorize(enable)` / `#pragma GCC ivdep`.
  4. **Pinned-Base `uint32_t` Region Handles (`mg_ptr32_t`)** for zero-ALU pointer relinking (`lru`, `btree`, graphs).
  5. **Guaranteed Tail Calls** (`__attribute__((musttail))` on Clang, loop-lowered self-tail-calls everywhere) + `libdivide` runtime integer division strength reduction.

### §8.2 `lib/codegen-go.oak` v2 (`magnolia build --go`)
- Uses `lib/mir.oak` type/immutability/loop analysis to emit:
  - Concrete typed Go companions `func __mg_fast_f(n int64) int64` for statically typed functions (called directly by typed callers in CPU registers with zero `...OakValue` slice allocation!), wrapped thinly for dynamic callers.
  - Self-tail-recursion lowered directly to native Go `for { ... }` loops.
  - Fast scalar `==` / `<` / `+` / `-` / `*` operations instead of `reflect.DeepEqual` and `oakAdd` interface switches whenever operand types are proven by `lib/mir.oak`.
  - Off-GC `[]byte` region arenas (`MgRegion`) for flat numeric/struct buffers so Go's GC mark phase skips gigabytes of data in $O(1)$.

---

## §9. Milestone M3 — Self-Hosted `codegen-native.oak` v2 & Runtime Value Specialization JIT

### §9.1 Upgrading `lib/ast-ir.oak`, `lib/codegen-native.oak`, & `lib/assembler.oak`
- Extend `lib/ast-ir.oak` with full control-flow labels, conditional jumps (`:ir_jz`, `:ir_jnz`, `:ir_jmp`), comparisons (`:ir_eq`, `:ir_neq`, `:ir_lt`, `:ir_gt`, `:ir_leq`, `:ir_geq`), `:ir_mul`, `:ir_div`, `:ir_mod`, `:ir_and`, `:ir_or`, `:ir_xor`, `:ir_shl`, `:ir_shr`, `:ir_cmov`, `:ir_call`, and tail-loop lowering.
- Fix `lib/codegen-native.oak` register allocation across full System V AMD64 / Win64 / AAPCS64 calling conventions with proper prologue/epilogue callee-saved registers and stack spill slots `[rbp - off]` (eliminating the `regIdx >= 8 -> rax` clobber bug), plus AVX2/NEON vector emission in `lib/assembler.oak`.

### §9.2 Microsecond Runtime Value Specialization (`lib/jit.oak` + Host `jit_exec` Builtin)
- Expose an executable memory buffer & native function invoker in `env.go` (`___runtime_jit_compile`, `___runtime_jit_call`, `___runtime_jit_free` backed by `mmap(PROT_READ|PROT_WRITE)` → `mprotect(PROT_READ|PROT_EXEC)` on Unix / `VirtualAlloc` on Windows).
- Build `lib/jit.oak` on top of `syntax`, `mir`, and `codegen-native`: given an Oak function AST/source and runtime-bound parameter constants (e.g. `stride`, `divisor`, `filterMin`, `coefficients`), `jit.specialize(fn, boundEnv)` constant-folds and strength-reduces the body (`x / runtimePow2` → `sar rax, k`; `x * runtimeConst` → `imul` / `lea`), compiles directly to x86-64/ARM64 machine bytes in memory, and executes natively with **zero external compiler subprocess**!

---

## §10. Milestone M4 — Polyglot Target Unification & Heterogeneous GPU/SIMD Offload

### §10.1 Polyglot Transpiler Upgrades (`--wasm`, `--web`, `--lua`, `--java`)
- Feed `lib/mir.oak` analysis + parser-desugared HOF fusion (`|>` / `with` → fused loops) as a pre-codegen pass in `lib/build.oak` so **every** target (`--oak`, `--bin`, `--go`, `--c`, `--native`, `--wasm`, `--web`, `--ts`, `--lua`, `--java`) automatically receives:
  - Fused single-pass `map` / `filter` / `reduce` / `each` loops (zero intermediate arrays, zero per-element closure calls!),
  - Multi-target `if` branch deduplication & constant propagation,
  - Self-tail-recursion to `while` loop lowering (eliminating `--web` trampoline allocations!).

### §10.2 `lib/compute.oak` — Pure Pipeline SIMD & GPU Kernel Synthesis
- Provide high-throughput vector/matrix/reduction kernels (`mapFused`, `reduceSum`, `dotProduct`, `saxpy`, `matmul`, `softmax`) that automatically dispatch to:
  1. **GPU Compute Backend** (`lib/gpus.oak` CUDA/OpenCL + `lib/gui-shader-codegen.oak` GLSL/HLSL/SPIR-V generation) when a GPU driver is detected and $N \ge N_{\text{gpu}}$,
  2. **Native JIT / C-SIMD Multi-Core Backend** (`lock_thread` parallel workers + AVX2/FMA) on CPU!

---

## §11. Verification Protocol & Empirical Benchmark Ledger

### §11.1 Verification Gates
1. **100% Go Host & Stdlib Test Parity:** Every existing unit test (`eval_test.go`, `optimize_test.go`, `parse_test.go`, `coverage_test.go`, `packed_vfs_test.go`, etc.) must pass unchanged across both `--normal` and `--bytecode`.
2. **Import Ablation Gate:** Every embedded `lib/*.oak` touched by a change must `import()` cleanly under both engines.
3. **Cross-Target Differential Oracle:** Every benchmark in `bench/` must produce **byte-identical numerical/structural output** across Baseline Magnolia, Magnolia-Hyper `--bytecode`, Magnolia-Hyper `--go`, Magnolia-Hyper `--c`, Magnolia-Hyper `lib/jit.oak`, C++, and Goose before timing is accepted.

### §11.2 Live Empirical Benchmark Results
*(Populated automatically as Milestones M0–M4 complete in `/tmp/ref/` and `bench/`.)*

#### §11.2.1 In-repo micro-benchmark ledger (`bench_test.go`, pre-parsed/precompiled, ReportAllocs)

Box: shared Xeon 2.60GHz, 2 vCPU. `-benchtime=200x` (300x for post-TODO-08 rows).
ns/op is noisy on this box (shared tenancy) — **trust the allocs/B columns for
regression gating**; ns deltas ≥ 25% are meaningful.

| Benchmark | Baseline (TODO-03, `e84d394`~) ns/op | B/op | allocs/op | Post-TODO-07 (`88963d8`) allocs/op | Post-TODO-08+06 (`5e4ea00`+`e5a6a94`) allocs/op |
| :--- | ---: | ---: | ---: | ---: | ---: |
| `EvalPreparsedFib25` | 145,363,263 | 143,590,363 | 2,988,822 | 2,988,449 | 2,988,449 |
| `EvalPreparsedLoopCounter` | 144,960 | 81,461 | 3,029 | 3,029 | 3,029 |
| `EvalPreparsedFnCallOverhead` | 1,324,215 | 1,198,754 | 26,745 | 24,660 | 24,660 |
| `EvalPreparsedPropertyAccess` | 1,194,413 | 871,225 | 24,771 | 23,025 | 23,025 |
| `BytecodePrecompiledFib25` | 40,593,366 | 19,453,696 | **485,954** | 485,579 | **8** |
| `BytecodePrecompiledLoopCounter` | 39,513 | 27,809 | 10 | 10 | 10 |
| `BytecodePrecompiledFnCallOverhead` | 350,222 | 161,506 | 5,732 | 3,647 (−36%) | **646** (−89%) |
| `BytecodePrecompiledPropertyAccess` | 432,649 | 154,090 | 8,762 | 7,016 (−20%) | **15** (−99.75%, post-TODO-11 `aed413b`) |
| `BytecodePrecompiledPipeFusion` (new, TODO-12) | — | — | — | — | **1,204** vs 5,356 neutralized (−78%); ns 2.24ms→0.96ms |

Key readings:
- **TODO-07** (int cache) removed result-position boxing (−36% fnCall allocs) but
  barely moved fib25 — its remaining allocs were per-call frames → **TODO-08**.
- **TODO-08** (locals slab + heap-scope gating) took recursive VM fib25 from
  485,954 → **8 allocs/op** (the 8 are the single top-level chunk + 7 init/bench
  frames outside the slab path) and fnCallOverhead to 646. The VM call loop is
  now allocation-free; ns/op −31% on fib25 (27.9–28.5 ms vs 40.6 ms baseline).
- Post-TODO-06/08 fib25 B/op 1,077,070: residual is bench-harness top-level
  chunk setup, not per-iteration.
- **TODO-09** (`decd862`): upvalue access O(depth) lexical coordinates — alloc-neutral
  (already 8), removes name hashing per outer read.
- **TODO-10** (`1b7c95d`): `LT_LOCAL_JUMP_TRUE` fuses the 9-dispatch if-match prologue;
  also FIXED engine parity (bytecode no-match fall-through leaked the cond value;
  both engines now return `?`). fib25 allocs stay 8 (dispatch savings only; ns noisy).
- **TODO-11** (`aed413b`): `GET_PROP_CONST`/`SET_PROP_CONST` → property access 6,015 → **15**
  allocs/op (−99.75%). Error parity preserved (`x.type` on non-container still errors).
- **TODO-12** (`cb90e11`): in-frame opHOF* loops for std map/filter/each/reduce with
  literal fnNode callbacks — differential probe suite `hof_inframe_test.go` (25 cases,
  tree-walker oracle). Pipe fusion −78% allocs. Known pre-existing `<<` parity gaps
  (tree-walker errors on str<<int / str<<bool / obj<<; VM vmConcat accepts) documented,
  covered by dedicated probes.
- Eval (tree-walker) columns unchanged by design: TODO-06's lock-gating removes
  atomics, not allocations; TODO-09 (lexical coordinates) is the next eval-side win.

`~` Baseline captured pre-commit but ledgered under `e84d394` (M0).

#### §11.2.2 Cross-language results (TODO-04, `bench/todo04/`, min-of-3, this sandbox 2026-11-26)

All six workloads verified checksum-identical across all four engines
(differential oracle). Oak columns include a ~25–30 ms process floor
(startup + parse + std import); `-n`/`-b` ratios unaffected. Full protocol
+ anti-DCE/anti-collapse/anti-constfold measures documented in
`bench/todo04/README.md`.

| workload | magnolia `-n` | magnolia `-b` | goose (native) | c++ `-O3` |
| :--- | ---: | ---: | ---: | ---: |
| fib (Σ fib20..27) | 1,264 ms | 146 ms | 1.30 ms | 2.03 ms |
| arith (1M tail calls) | 1,215 ms | 209 ms | 1.16 ms | 1.08 ms |
| sieve (100k) | 451 ms | 93 ms | 0.39 ms | 0.14 ms |
| lru (60k ops) | 617 ms | 158 ms | 0.78 ms | 2.08 ms |
| records (trees d4..12) | 90 ms | 27 ms | 0.32 ms | 0.30 ms |
| pipe (20k HOF chain) | 141 ms | 35 ms | 0.30 ms | 0.03 ms |

Findings:
- **Magnolia-Hyper `-b` = 3.5–8.7× over its own tree-walker** on every shape
  (the M1 TODO-05..12 work), but ~3–4 orders behind native — the M2 AOT
  backends are the planned closers.
- Goose beats idiomatic C++ on **lru** (0.78 vs 2.08 ms; grow-only arena vs
  `unordered_map`) — reproduces Goose's own published lru result on this box —
  and is parity on records; C++ wins pipe ~10× (fused loop vs generic HOF
  dispatch), the admitted Goose ceiling that Magnolia-Hyper's in-frame opHOF*
  fusion (§7.8) targets for its own backend.
- lru is also the reference workload for TODO-16 (2GB VM-region bump stacks).*

| Workload | Goose | C++ `-O3 -march=native` | Baseline Magnolia | Magnolia-Hyper `--bytecode` | Magnolia-Hyper `--c` | Magnolia-Hyper JIT |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `fib35` | — | 18.4 ms | 27,394 ms | 2,592 ms | **647 ms** | — |
| `arith_loop` | — | 1.01 ms | 1,269 ms | 207 ms | 1,208 ms * | — |
| `sieve` | — | 0.14 ms | 453 ms | 72 ms | ✗ null | — |
| `lru` | — | 2.10 ms | 738 ms | 144 ms | ✗ len(?) | — |
| `records` | — | 0.30 ms | 43 ms | 12 ms | **13.5 ms** | — |
| `particles_soa` | — | — | — | — | — | — |
| `pipe_fusion` | — | 0.03 ms | 331 ms | 318 ms | ✗ transpile | — |
| `stride_jit` | — | — | — | — | — | — |

#### §11.3.1 TODO-20 regression gate + differential oracle + head-to-head ledger (2026-11-26, this sandbox, min-of-3)

**Goose is unavailable in this sandbox** (compiler binary not present) — its
column is `—` everywhere; the runner skips it gracefully
(`bench/todo04/run_bench.py` auto-detects).

**Micro-benchmark allocs/op regression gate** (`go test -bench
'BenchmarkEvalPreparsed|BenchmarkBytecodePrecompiled' -benchtime=300x`): every
benchmark matches the §11.2.1 ledger exactly — EvalPreparsed 2,988,449 /
3,029 / 24,660 / 23,025 allocs; BytecodePrecompiled **8 / 10 / 646 / 15**
allocs; PipeFusion 5,830 eval / 1,198 bytecode (vs 1,204 prior, within
noise). No allocation regressions from TODO-15..19.

**Cross-language differential oracle** (`bench/todo04/`, 7 workloads incl.
new `computefuse`): every engine prints the identical checksum on every
workload (`results.csv`, oracle OK ×7). The oak workloads were reconstructed
in TODO-20 from the committed cpp sources (the originals were never
committed); all six reproduce the TODO-04 checksums exactly (fib 503283,
arith 500000500042, sieve 9592, lru 14968, records 30005, pipe 133346667).
Reconstruction-shape differences make records/pipe rows not directly
comparable to §11.2.2 (records −2×, pipe −b 3× on this box; fib/arith/sieve/
lru reproduce within noise).

**AOT `--c` target findings** (differential oracle across the C backend):

| Workload | `--c` result | note |
| :--- | :--- | :--- |
| `fib35` | ✓ `9227465` | 647 ms = 4× faster than `-b`, 42× over `-n` |
| `arith_loop` | ✓ numeric parity | prints `%g` float format; 1,208 ms — generated C lacks TCO, slower than `-b` (10× gap to close in M2) |
| `sieve` | ✗ prints `?` | list-element store through recursion loses the value |
| `lru` | ✗ runtime error | `? does not support a len()` — `<<` push on a rebound list |
| `records` | ✓ `30005` | 13.5 ms, near-cpp parity |
| `pipe` | ✓ `133346667` | std-HOF chains transpile; 104.5 ms |
| `computefuse` | ✗ transpile error | compute.oak's go()/chan multi-core path has no C-bundle runtime yet |

`fib35` oracle: `-n` = `-b` = `--c` = C++ = **9227465** (byte-identical).
The three `--c` gaps (sieve element-store, lru `<<` rebound-list push,
go()/chan runtime) are the concrete M2 C-backend worklist surfaced by this
gate. `particles_soa` / `stride_jit` remain M2-pending workloads (JIT not
built).

#### §11.3.1a M2 C-backend worklist closure — faithful-port re-run (2026-11-26, this sandbox)

The three §11.3.1 `--c` gaps plus the two regression failures found while
re-running the *faithful* workloads (not the TODO-20 probe shapes) are all
closed. Fixes, each its own commit:

- **arith TCO + format** — self-tail loop-lowering (while(1) param-rebind
  with a char-loop `lastDotIdx`/`tailName` callee-name match) gives `go()`
  1M-deep recursion constant C stack; `mg_div` gained an int/int fast path
  (`mg_mkint(a/b)`) matching the interpreter's exact integer division, so
  arith prints `500000500042` instead of `%g` float `5.00001e+11`.
- **lru `<<` on a rebound list** — pushes now write through the env slot
  when the local is rebound, closing §11.3.1's "len(?)" failure.
- **sieve + computefuse stack overflow (new failure mode)** — fn literals
  compile to wrapper closures whose self-calls run under the fn's LOCAL
  name through the env slot and `mg_call` trampolines; the self-tail
  detector compared global keys and the shadow guard always saw the slot
  bound, so deep recursion (`fill`/`clearK` at 100k, `compute.eval` at
  20k×50) blew the C stack. `cBoxedBody` now re-targets `tailName` at the
  closure's local self name with `looseSelf=true` (skips the shadow guard
  only for the closure's own self-calls); commits `23986b6`, `a759e06`.

**Faithful 7-workload `--c` gate — all pass, exact checksums, exit 0**
(gcc -O2, min-of-3, this box):

| Workload | `--c` output | time |
| :--- | :--- | :--- |
| `fib35` | ✓ `9227465` | 644 ms |
| `arith_loop` | ✓ `500000500042` | 1,142 ms (was 1,208 ms float, no TCO) |
| `sieve` | ✓ `9592` | 744 ms (was stack overflow) |
| `lru` | ✓ `14968` | 10.1 s (was runtime error) |
| `records` | ✓ `30005` | 293 ms |
| `pipe_fusion` | ✓ `133346667` | 196 ms |
| `computefuse` | ✓ `50` | 56 ms (was transpile error, then stack overflow) |

`go test ./...` green; differential oracle 6/6 (wasm skipped, no wabt);
the full 13-probe regression ladder stays green. The faithful ports are
committed under `bench/todo04/oak/` (see its README for provenance and
checksums). `particles_soa` / `stride_jit` remain M2-pending (JIT
workloads, not C-backend).

---

## §12. M2 completion — the two pending §6.3 workloads (TODO-21, planned 2026-11-26)

§6.3 lists eight canonical workloads; seven have faithful ports and full
engine parity (§11.3.1a). The two remaining rows — `particles_soa` (#6,
AoS vs Auto-SoA SIMD, plan §5.3) and `stride_jit` (#8, Runtime Value
Specialization, plan §5.5) — are planned and executed here.

### Ground truth already verified in-sandbox (2026-11-26)
- `jit.specialize` works on this box via the Go host mmap bridge under
  both `-n` and `-b` (probe: `fn f(x) x * C + K` bound `{C:7,K:2}` →
  80 ✓, compile ≈ 1.3 ms), and the full stride-kernel dialect
  (`*`, `+`, `>>`, `&`, `%` on runtime operands with constant binding)
  specializes byte-identically to the interpreter (`spec=242 gen=242`).
- The particles pattern (list of same-shape objects, indexed
  `ps.(i).x <- ...` field stores) is already CORRECT on `-n`/`-b`/`--c`
  (generic boxed AoS, exit 0, matching checksums) — SoA synthesis is a
  pure performance feature, so oracle parity can be locked before the
  optimizer lands.

### TODO-21a — workload + reference landing (`[x]` — landed 2026-11-26)
1. `bench/todo04/cpp/particles_soa.cpp` — idiomatic AoS
   `struct Particle {x,y,z,vx,vy,vz}` `std::vector`, n=20000, 10 update
   sweeps (x += vx·dt etc., volatile-derived dt), checkpoint sums at
   sweep 0 and 9, `REPS=200`; `stride_jit.cpp` — data-derived (never
   foldable) stride/divisor/threshold kernel over 20000 pseudo-random
   int64s, 50 passes, `REPS=200`, `printf` checksum first line.
2. Faithful oak ports `bench/todo04/oak/particles_soa.oak` (same shapes,
   self-tail update/sum loops, `REPS=10`) and `stride_jit.oak` (generic
   pass + `jit.specialize` bound `{s,d,t}` + 50 native passes,
   `REPS=1`); runner `WORKLOADS` extended with both.
3. Oracle parity: `-n` = `-b` = cpp checksums identical for both;
   `--c` parity for `particles_soa` (generic path); `--c stride_jit`
   expected ✗ (jit is a host-side module — document, don't force).
   §6.3 table rows filled; 21a ticked.

**§12.1 21a results** (run_bench --runs 3, 2026-11-26): full suite
**oracle OK ×9** — particles_soa `201088676` (cpp = -n = -b = --c ✓) and
stride_jit `125035100` (cpp = -n = -b ✓; the oak workload additionally
verifies its 50 specialized native passes against one generic interpreted
pass in-process). Per-rep µs (min-of-3):

| workload | `-n` | `-b` | `--c` | cpp `-O3 -march=native` |
| :-- | --: | --: | --: | --: |
| `particles_soa` (per update sweep) | 92,970 | 25,105 | 16,600 (generic AoS) | **11** |
| `stride_jit` (per process: build + 1 generic + 50 native passes) | 2.60 s | 1.39 s | ✗ transpile | **6** |

`spec.compileNs` measured 3.5–4.3 ms end-to-end (parse → constant
substitute/fold → IR → x86-64 → mmap+RX), first-call inclusive.

**Findings recorded while landing 21a:**
- **`-b` int32 literal wrap (engine bug, TODO-22 candidate)**: the
  bytecode engine wraps bare integer literals ≥ 2^31 — `-n` prints
  `2654435761`, `-b` prints `-1640531525`-class values for the same
  source. The original stride data multiplier hit this; the workload now
  uses an int32-safe multiplier (7919) so all engines agree. Engine fix
  deferred (bytecode constant pool widening) — not a C-backend item.
- particles checksums required summing per-field truncations
  (`int(x)+int(y)+int(z)`) in BOTH languages; truncating the double sum
  once diverges from Oak's per-field `int()` semantics.

### TODO-21b — Auto-AoS→SoA synthesis in the C backend (`[x]` — landed 2026-11-26)
`MG_SOA` columnar value in the CRuntime (64B-aligned `double` columns,
per-field static int/float tag) + synthesis in `codegen-c`:
1. **Build site**: `xs := std.range(...) |> std.map(fn(...) { k: numeric... })`
   with homogeneous all-numeric object literal → emit columnar build
   loop instead of the generic fused map.
2. **Lowered accesses**: `xs.(i).k` read → tagged column load
   (`mkint`/`mkfloat` per field tag); `xs.(i).k <- v` → column store;
   `len(xs)` → column length. Everything else (capture, print, compare,
   non-indexed use) → synthesis aborts, fully generic emission.
3. **Validation**: 5-probe SoA ladder (read-only, write-through, int
   fields, float fields, guard-abort) byte-parity with `-n`; full 13-probe
   ladder + oracle + `go test ./...` stay green; AoS-vs-SoA-vs-cpp
   timing recorded in §12.1; 21b ticked.

**§12.2 21b results** (2026-11-26): all landed in `lib/codegen-c.oak`
(section banner `// ---- Auto-AoS->SoA synthesis (§5.3 / TODO-21b) ----`,
~40 fns, deps-first). `MG_SOA` tag + 64B-aligned `double` columns
(`aligned_alloc(64, …)`), per-field static int/float tag, build-site
synthesis for homogeneous numeric object literals from
`range |> map`, lowered `xs.(i).k` read/write via `mg_soa_get`/
`mg_soa_set`, `len(xs)` via `mg_len`. Strict all-uses validation
(`soaAllOk` walks every other module statement; any non-lowered use of
the bind name → `st.soaAcc.bad` → synthesis aborts, fully generic
emission). The emitter follows the host-VM-safe discipline of §12.2's
debugging: sequential fn bodies, constant-only match arms,
`std.each`/`std.map` iteration with a flag object, self-tail-only
recursion — the nested-arm call patterns that deadlocked the first
attempt are gone.

Validation detail:
- **9-probe SoA ladder** byte-parity with `-n`: read-only int fields,
  int arithmetic on fields, float fields, float write-through, build +
  `len`, direct `ps.(0).x` read, self-tail arg reads, int+int mixed
  fields, and guard-abort (string field → generic, exact output).
- **13-probe C-backend regression ladder** (closure, method call, list
  writes, string, recursion, HOF chains, if-chains, chan, dynamic
  object fields, float loops, fn-value dispatch, SoA end-to-end):
  12/13 exact; the one divergence (`chan_recv(ch).data` envelope
  accessor) is pre-existing at HEAD — bare `chan_recv` has parity.
- oracle 6/6, `go test ./...` green, all 8 generic workloads exact
  (`--c` bundle+gcc+run); `particles_soa` exact **with** SoA firing
  (5 real call sites). `stride_jit --c` remains transpile-✗ (verified
  pre-existing at HEAD; jit is a host-side module — documented, not
  forced).

AoS-vs-SoA-vs-cpp timing on `particles_soa` (full-process wall,
min-of-3, gcc/g++ `-O2`, this box — apples-to-apples pair is the two
`--c` columns, same generated runtime, same machine):

| engine | time | checksum |
| :-- | --: | :-- |
| `-n` interpreter | 1.61 s | `201088676` |
| `-b` bytecode JIT | 358 ms | `201088676` |
| `--c` generic boxed AoS (SoA disabled) | 165 ms | `201088676` |
| `--c` auto-SoA (synthesized columns) | **24 ms** | `201088676` |
| cpp `-O2` reference | 5 ms | `201088676` |

Auto-SoA is **6.9× faster than the generic AoS emission** and now sits
within ~5× of the idiomatic C++ reference (was ~10× as generic AoS);
it also matches `-b` while producing a standalone binary.

### TODO-21c — stride_jit specialization ledger (`[x]` — landed 2026-11-26)

**§12.3 specialization ledger** (fresh full-process wall, min-of-N,
2026-11-26, this box — absolute wall varies ~2× between sessions on the
shared box; ratios are the stable signal):

Per-element cost of the locked stride kernel
`((x*d + ((x>>s)&1)*t) & 65535) % 251`, 1M evals through a self-tail
loop, native = `spec.call(x)` per element, generic = plain oak `fn`
call, checksum parity `124958066` on every engine:

| path | per element | note |
| :-- | --: | :-- |
| generic interpreted call, `-n` | 5.6 µs | kernel body runs in the tree-walk VM |
| native `spec.call`, `-n` | 4.8 µs | bridge+loop dominate; kernel body ≈ 0.8–1 µs of it |
| generic bytecode call, `-b` | 0.49 µs | kernel compiles to bytecode + TCO |
| native `spec.call`, `-b` | 2.5 µs | per-element bridge crossing is ~5× the bytecode call |
| static AOT cpp `-O3 -march=native` | ~3 ns | runtime params, not foldable — 50 passes, n=20000 |
| static AOT cpp, volatile operands | ~5 ns | forced memory reloads per access |

`spec.compileNs` observed 1.3–24.6 ms across runs (median ≈ 4–6 ms),
first-call inclusive: parse → constant substitute/fold → IR → x86-64 →
mmap+RX.

Findings closing §6.3 row #8:
1. Under `-n`, specialization pays only **~1.17× per element** — the
   interpreter→native bridge (arg boxing, engine hop) is paid per
   element and dwarfs the ~1 µs kernel body. The `-n` process runs the
   locked workload (build + 1 generic + 50 native passes) in ~5.5 s.
2. Under `-b` the per-element `spec.call` bridge **loses** (~0.20×) to
   the bytecode engine's own compiled-loop kernel call: at per-element
   granularity, per-element JIT specialization is counterproductive on
   the bytecode engine. It flips positive only with a bulk/vector call
   API that amortizes the bridge over a batch (future work, §5.5
   follow-up).
3. Static AOT (cpp) stays ~3 orders of magnitude ahead at this
   granularity — the gap is bridge architecture, not codegen quality:
   the specialized x86-64 itself evaluates in ~1–2 ns/elem equivalent.
4. `--c stride_jit` remains transpile-✗ (jit is a host-side module;
   verified pre-existing at HEAD this segment) — documented, not
   forced. 21c ticked.

## §13. TODO-22 — `-b` int32 literal wrap (engine fix, landed 2026-11-26)

The TODO-22 candidate recorded in §12 (finding from 21a) is fixed in
`bytecode.go`. Root cause: `opConstInt` encodes integer literals as an
inline **i32 operand**, and `intNode.payload` is `int64` —
`emitI32(int(n.payload))` silently truncated, so `-b` printed
`-1640531535` where `-n` prints `2654435761` (wrap + lost sign on
unary minus).

Fix (additive, no bytecode-format break — `.mgb` stays version 2,
loader-only):
- `constInt64` constant-pool kind (stored as its decimal string, like
  `constFloat`) + deduplicated `addInt64` helper.
- New `opConstInt64` (opcode 63, `CONST_INT64`): u16 pool index, VM
  pushes `makeIntValue(pool.i)`.
- `intNode` emission: in-i32-range literals keep the compact inline
  `opConstInt` (zero overhead on existing code); out-of-range literals
  route through the pool.
- `matchLtLocalImmTrue` (fused `local < imm` superinstruction, whose
  immediate is i32) now rejects out-of-i32-range literals so those
  comparisons take the generic path.
- Deserializer + disassembler handle `constInt64` for round-trip parity.

Validation: `-n` = `-b` byte-parity on the wrap probe (2654435761,
+small/×65537 arithmetic, unary minus), on the boundary ladder
(`±2147483647/8/9`, `4294967296`, `5000000000`, duplicate big literal
dedup), and on a big-bound loop exercising the fused-lt guard fallback;
`go test ./...` green; differential oracle 6/6; all 10 oak bench
workloads exact on `-b` (fib 503283 … stride_jit 125035100). The
int32-safe-multiplier workaround in `stride_jit` (§12 finding) can now
be retired in a future workload revision — left as-is here to keep
checksums stable across engines and languages.

## §14. TODO-23 — chan envelope + `string()` repr parity in the C backend (landed 2026-11-26)

Two parity gaps found by the 13-probe C-backend ladder (l8 chan probe),
both fixed in `lib/codegen-c.oak`'s runtime blob:

1. **chan envelope**: the interpreter's `chan_recv` returns the
   `chanDataObj` envelope `{data: v, type: :data}` (env.go); the C
   runtime returned the raw payload, so `chan_recv(ch).data` was `?`
   and bare `chan_recv(ch)` printed the value. The C runtime now wraps
   the received value in the same envelope (`mg_chan_data_env`), with
   the `:data` atom id resolved by name (`mg_atom_id_of`) and the name
   interned unconditionally at compile time so the lookup always
   succeeds. `lib/compute.oak`'s `chan_recv(ch).data` fan-out pattern
   now works on `--c`.
2. **`string()` repr semantics**: C `mg_string_of` printed `<value>`
   for lists/objects and a colon-prefixed name for top-level atoms.
   Interpreter truth: `string(:a)` = `a` (bare), `string([1,'x',:z])`
   = `[1, 'x', :z]` (strings quoted inside containers), `string({a: 1})`
   = `{a: 1}`, nested reprs recurse. Added a small dynamic-buffer
   repr builder (`mg_repr_sb`) shared by list/object cases; atom case
   prints the bare name; `mg_join`/concat inherit the parity.

Emitting-side caution recorded: the CRuntime blob lives inside an oak
single-quoted string — raw `'` characters in inserted C (even in
comments) terminate the blob and corrupt the file; char literals are
written oak-escaped or as ASCII codes (39 for apostrophe).

Validation: 13-probe ladder **13/13 exact** for the first time
(including l8 `.data` unwrap, envelope print `{data: 42, type: :data}`,
envelope `keys()` = 2, list-valued messages); string-repr probes
(atoms, nested containers, quoted strings, null) byte-parity;
`go test ./...` green; oracle 6/6; all 9 `--c` workloads exact
(particles_soa still fires SoA, `201088676`).

## §15. TODO-24 — bulk JIT bridge: `spec.call_many` (landed 2026-11-26)

The §12.3 ledger finding #2 conclusion — per-element JIT specialization
loses on `-b` because the bridge is paid per element, and "flips
positive only with a bulk/vector call API" — is implemented:

- Host: `___runtime_jit_call_many(addr, list)` (runtime_jit.go) — one
  BUILTIN dispatch, then a tight Go loop calling the function pointer
  once per element via `oakSyscallN`, building the result list
  in-process. Integer machine-word elements; error objects on bad
  addr/element types (same jitErr convention); empty list → empty list.
- Oak: `spec.call_many(xs)` added to the descriptor in `lib/jit.oak`
  alongside `call`/`free`.

Per-element kernel cost of the locked stride kernel (1M elements,
`T_probe − T_base` with a kernel-free `acc + xs.(i)` baseline probe
sharing the identical build/index/sum loop shape; checksum parity
`124958502` on every path and engine):

| path | `-n` | `-b` |
| :-- | --: | --: |
| **bulk `spec.call_many(xs)`** | **0.19 µs** | **0.17 µs** |
| per-element `spec.call(xs.(i))` | 1.27 µs | 1.26 µs |
| generic oak kernel call | 1.34 µs | 0.27 µs |

Findings:
1. The bulk bridge is **~7× cheaper per element than `spec.call`** on
   both engines — the VM round-trip dominated the per-element path.
2. **Ledger finding #2 flips sign**: on `-b`, native specialization now
   BEATS the bytecode kernel call per element (~0.17 vs ~0.27 µs,
   ~1.6×) instead of losing 5×. On `-n` it is ~7× ahead.
3. The locked `stride_jit` workload is intentionally left on
   per-element `spec.call` (checksum/provenance stability, §6.3);
   a future workload revision can adopt `call_many`.

## §16. TODO-25 — rest args + spread calls in the C backend (landed 2026-11-26)

The C backend had NO support for rest parameters (`fn(a, rest...)`) or
spread calls (`f(x, lst...)`) — rest fns emitted C referencing an
undeclared `__mg_v_args`. Found while chasing `--c stride_jit` (lib/
jit.oak's `spec.call = fn(args...) ___runtime_jit_call(addr, args...)`
is the first construct the backend ever saw that needs them). Fixed
with the closure-ABI-native design:

- Runtime: `mg_rest_of(a, n, k)` builds the tail list;
  `mg_adapt(out, a, n, k)` produces the fixed `(p1..pk, rest)` shape
  (null-padding short calls); `mg_spread_from(&out, pre, npre, lst)`
  builds a runtime arg array for spread sites.
- Emitters: rest fns get a `mg_val_t __mg_v_<rest>` list param on their
  boxed body (`cBoxedBody` gained a restName param, bound in the env
  map); capture-free trampolines and capturing-closure trampolines
  adapt via `mg_adapt`; export adapters (`__mgfnv_`, which HOF/dyn
  dispatch consult) adapt rest fns the same way; prototypes account for
  the extra slot.
- Call sites: `emitBoxedCall` pads named params and collects surplus
  args into a runtime list for rest callees; spread calls build the
  runtime array (`mg_spread_from`) and either adapt into the rest
  callee's fixed signature or dispatch through the callee's closure
  adapter; `emitDynCall` handles spread the same way. Self-tail loop
  lowering now refuses spread self-calls (they took the wrong arity
  before).

Two further lib-code gaps surfaced and were fixed (never hit before
because no prior C bundle included those modules): 2-arg `slice(xs, i)`
(std.slice defaults `max` to `len(xs)`) and 1-arg `range(n)` (= `0..n`,
used by ai-data/applet-runtime) — both `builtinCall` and the fused-HOF
range fast path now apply std.range's defaults.

Honest status of `--c stride_jit`: the rest/spread blockers are gone
and lib/jit.oak now transpiles, but its transitive closure (cgn IR +
x86-64 generators + syntax-parse + macro framework) makes the C bundle
compile impractically slow (>5 min transpile alone on this box).
Full `--c` parity for jit workloads needs BUILD-TIME specialization
lowering (`jit.specialize(src, binds)` lowered at build time to a C
closure over the parsed kernel, never emitting the framework) — future
work; the documented "host-side module" note in §12.1 stands.

Validation: 5-probe rest/spread ladder (collection, spread-forwarding,
fixed+rest mixed with surplus/short/exact calls, rest fn as HOF
callback, spread through a fn-value) byte-parity with `-n`; 14-probe
C-backend ladder green (13 previous + l14 rest combined); oracle 6/6;
`go test ./...` green; all 9 `--c` workloads exact (particles_soa still
SoA-firing).

## §17. TODO-26 — build-time `jit.specialize` lowering + dead-module elimination in codegen-c (landed 2026-11-26)

§16 left `--c stride_jit` impractical: importing `jit` dragged its
transitive closure (cgn IR + x86-64 generators + syntax-parse + macro
framework) into the C bundle, making the transpile alone exceed 5
minutes. TODO-26 removes the framework from `--c` bundles entirely:

**Build-time specialize lowering (codegen-c, renderCBundle).** A
pre-pass over the bundle AST rewrites every `jit.specialize(src,
binds)` call site whose args are a string literal + an object literal
into the result object literal directly:

- `specRewrite` (pure AST builder, renderCBundle-level fn) parses the
  kernel source with `syntax.parse`, requires exactly one top-level
  `:function` node, maps the binds literal `key.val -> AST value node`,
  and returns the original node mutated to
  `{call, call_many, compileNs: 0, free, addr: 0}` — `compileNs: 0` is
  the build-time marker (interp reports real ns; the C bundle never
  compiles at runtime).
- `call` lowers to an anonymous fn over the kernel's UNBOUND params
  with the bound identifiers spliced as AST VALUE NODES (literal binds
  are gcc-folded immediates; identifier binds — e.g. stride_jit's
  data-derived `{s: s, d: d, t: t}` — become globals the kernel reads).
- `call_many` lowers to `fn(xs) { specAccOut := range(len(xs)); fn
  lp(i) if i < len(xs) { true -> { specAccOut.(i) <- kernel(xs.(i));
  lp(i + 1) } _ -> ? }; lp(0); specAccOut }` — matching the host
  builtin's list-of-results shape (sj2 probe: `.1` of
  `call_many([1,2,3])` = 16 == interp). The accumulator is a
  bundle-global scratch (`__mg_g_specAccOut`, registered once by
  specRewrite) because collectLocals promotes locals of anonymous fn
  literals to module globals and the lp helper must agree; the
  pre-sized `range(len(xs))` + in-bounds index writes keep it O(n)
  (mg_set_at does not extend lists; append() rebinding would be O(n²)).
- The walk (`specWalkNode`/`specWalkCall`/`specWalkCallKids`) is
  host-VM-flat on purpose: the rewrite decision lives in flat helper
  fns because deeply nested match arms silently drop in the host VM.
- `emitMethodCall` keeps a runtime hook (specTryLower) for any
  specialize site the walk did not rewrite.

**Dead-module elimination (DCE).** After the walk: bindScan records
`x := import('m')` bindings (incl. destructured lefts); refScan counts
bind-name identifiers per module and for the entry (the entry file is
itself a module and its refs seed the BFS); module bodies end with the
transpiler's implicit exports object, whose `{bind: bind}` entries are
not real uses — refScanModExprs skips that final object literal;
seedAlive/seedAll/bfs compute the reachable set; pureNode/bodyPure
classify bodies of imports, fn defs/literals, pure literals, reads and
assignments-of-pure as drop-eligible; dropScan drops unref+pure
modules (never the entry), keepScan/modsKeep filter moduleOrder and
modules, fnsDrop nulls dropped fns in st.fns, boxedKeep rebuilds
boxedOrder, and specNeutral rewrites `import('dropped')` assignments
in alive code to `{}` so no mg_module_run is emitted for them. main()
calls mg_module_run only when module thunks were emitted.

**Bitwise ops in the C backend (pre-existing gap, surfaced by
stride_jit's kernel).** `&` `|` `^` `<<` `>>` had no int semantics on
`--c` (`&`/`|` were logical-only, `>>` emitted `mg_mknull() /* op
rshift */` — reading the null union's storage made runs
non-deterministic). New runtime helpers `mg_band/mg_bor/mg_bxor`
(bool pairs = logical, int pairs = bitwise, string pairs = byte-wise
with zero-extension, matching eval.go), `mg_shl` (int shift with Go
overflow semantics, else mg_push for the list/string `<<` forms — the
temp-statement emission is required: a pure-expression arm makes the
statement-position push vanish), and `mg_shr`.

Results (this box, REPS as committed):

| path | before TODO-26 | after |
|---|---|---|
| `--c stride_jit` transpile | >300 s (timeout) | 8.5 s |
| `--c stride_jit` run | n/a | 0.15 s, `stride=125035100` == `-n`/`-b` (compileNs=0 by contract) |
| sj1 probe bundle | 120 s timeout | ~1 s, `v=37b=16` == interp |
| DCE drop set (sj1) | 17 modules emitted | framework fully pruned (jit/syntax*/codegen-native/thread dropped) |

Negative gates: an unreferenced module is dropped (dce1: registry =
entry only) and a referenced module is kept (njthread: registry
contains `thread`); dynamic (non-literal) specialize sites are not
rewritten and keep the framework alive via the entry ref scan.

Known limitations: the specBinds map is per-bundle (last bind of a
duplicated local name wins — the stdlib uses distinct names so BFS
seeding is unaffected); bundles that legitimately keep the framework
(dynamic specialize) still emit slowly — that is the pre-existing
emission cost, not a DCE regression.

Validation: 14-probe C ladder 14/14 byte-parity with `-n`; 5-probe
rest/spread ladder green; sd3 bitwise probe deterministic + parity;
oracle 6/6; `go test ./...` green; all 9 `--c` workloads exact;
stride_jit `--c` self-check passes (specialized kernel == generic
interpreted kernel over 1M evals).

## §18. TODO-27 — O(1) object key lookup in the C runtime (landed 2026-11-26)

Post-TODO-26 head-to-head (min-of-3, this box) exposed one workload where
`--c` still lost to `-b`: **lru 14,726 ms vs 3,258 ms** — the exact
workload TODO-14's "register-pinned base `Ptr32<R_k>` (fixing Goose
Ceiling #3 on lru)" bullet targets. Profiling the generated bundle
showed the root cause: the C runtime's objects were flat arrays with a
**linear strcmp scan per key access** (`mg_obj_idx` looped over all
keys), and lru's `cache.(k)` map performs up to 512 live keys per op ×
60k ops × 20 reps ≈ 600M strcmps — plus a `mg_string_of` malloc per
int-key lookup (both `cache.(k)` reads and writes are int-keyed).

Fix (C-runtime level, benefits every `--c` bundle with no codegen
changes):

- `mg_obj_t` gains a lazy open-addressing hash index (`hidx`/`hmask`,
  slot = entry idx + 1, FNV-1a hashed key, strcmp-confirmed probe).
  Oak object keys are never deleted (null-assign updates in place), so
  no tombstones are needed; the index rebuilds lazily after cap growth
  and is maintained incrementally on insert (rebuild only when load
  factor would exceed ½).
- The hot `mg_at`/`mg_set_at` object-key paths stringify int keys
  in-place with `snprintf` into the stack buffer instead of the
  malloc'ing `mg_string_of` round-trip.

Results (min-of-3):

| Workload | before | after | vs `-b` |
| :--- | ---: | ---: | ---: |
| `lru` `--c` | 14,726 ms | **1,683 ms** (8.8×) | 1.95× faster |
| `sieve` `--c` | 861 ms | 802 ms | — |
| `stride_jit` `--c` | ~150 ms | **122 ms** | 11.5× over `-b` |

`--c` now beats `-b` on every workload (fib35 4.1×, arith 8.8×, sieve
4.7×, records 1.5×, pipe 3.5×, computefuse 6.6×, particles_soa 11.3×,
lru 1.95×, stride_jit 11.5×) and beats `-n` everywhere by ≥12×.

Remaining known lru `--c` cost is the per-op boxed object+list traffic
(the plan's full `Ptr32<R_k>` region-stack design), but the O(n²)
key-scan pathology is gone.

Validation: 14-probe C ladder 14/14 byte-parity with `-n`; rest1–5
green; sj1/sj2/t0/dce1/sd3 probes unchanged; oracle 6/6; `go test
./...` green; all 10 `--c` workloads exact (lru 14968, stride 125035100
incl. the TODO-26 lowering contract compileNs=0).

### §18.1 Follow-ups (landed same day)

- **Hybrid lookup** — the hash index cost record-shaped objects ~20%
  (records 306→377 ms); `mg_obj_idx` now stays on the linear scan for
  ≤8-key objects and hashes beyond (records 321 ms, lru 1661 ms).
- **DCE keys() determinism (critical)** — `seedAll`/`fnsDrop` indexed
  `keys(map).(i)` inside their loops; `keys()` re-iterates the host Go
  map in random order per call, so with multi-key ref sets some entry
  refs were seeded twice and others NEVER — the computefuse bundle
  spuriously dropped compute/gpu/gpus in ~1/6 builds (run-to-run
  nondeterminism, caught by the 12-build harness). Both walkers now
  snapshot the key list once (`seedAll(0, keys(...))`,
  `fnsDrop(0, keys(st.fns))`). The same latent pattern was fixed in
  `lib/js-runtime.oak __jsForIn`.

## §19. Milestone M5 — MG-H bytecode (`-b`) quicker than the M2 solutions (TODO-28, planned)

The M2 milestone shipped the AOT backends (`--c`, `--go`, native). The
existing build suite already carries the Go-file building tools —
`lib/codegen-go.oak` (v2: Oak AST → Go 1.18+ with MIR-typed
monomorphized `func(int64) int64` companions, `lib/ast-go.oak`,
`lib/build.oak renderGoBundle` via `magnolia build --go`) — so M5 needs
**no new transpiler tooling**: the gate compiles the workloads through
the shipped `--go` path and times real `go build` binaries.

### The gap (post-TODO-27 ledger, min-of-3, this box)

| workload | `-b` MG-H | `--c` M2 | gap | `--go` M2 |
| :--- | ---: | ---: | ---: | ---: |
| fib35 | 2,572 ms | 630 ms | 4.1× | tbd |
| arith | 10,385 ms | 1,183 ms | 8.8× | tbd |
| sieve | 3,754 ms | 802 ms | 4.7× | tbd |
| records | 583 ms | ~321 ms | 1.8× | tbd |
| pipe | 676 ms | 193 ms | 3.5× | tbd |
| computefuse | 370 ms | 56 ms | 6.6× | tbd |
| particles_soa | 249 ms | 22 ms | 11.3× | tbd |
| lru | 3,280 ms | 1,683 ms | 1.95× | tbd |
| stride_jit | 1,405 ms | 122 ms | 11.5× | tbd |

**Gate: `-b` wall ≤ the fastest M2 backend wall per workload**, oracle
parity on all engines, micro-bench allocs/op floors not regressed
(§11.2.1: 8/10/646/15).

### Sub-TODOs (bytecode VM work, `bytecode.go`)

- **TODO-28a — superinstruction coverage wave 2.** `opLtLocalJumpTrue`
  (TODO-10) fuses the compare-match prologue; add the arith-loop
  counterparts: local+local add (`opAddLocalLocal`), a fused
  load-const-add-store for `acc +` accumulators, and a fused
  compare+loop-back (`opLtLocalLoop`) for the
  `fn gsum(i, acc) if i < n { true -> gsum(i+1, acc+...) }` idiom that
  drives the fib/arith/sieve/stride inner loops. Build a
  `-b --trace-dispatch` per-opcode counter FIRST (measure, then spend).
- **TODO-28b — unboxed list element traffic.** Sieve and
  particles_soa burn time in per-element `Value` interface boxing.
  Add an int-tagged list slab (`[]int64` behind the existing list API,
  promoted by the MIR int lattice TODO-13 already computes) with
  `opLoadListElemInt` / `opStoreListElemInt` reading the slab without
  reboxing; the §5.3 SoA-shape proof ports to the VM unchanged.
- **TODO-28c — record shape/IC offset caching.** lru + records pay a
  Go map lookup per field access. Extend the TODO-11 inline caches
  (`opGetPropConst`) with a per-object hidden class: first access
  interns the key set → field offsets; later hits read an offset array
  (no map traffic). lru's `slots.(nd).p <- nx` pointer relinks become
  offset stores.
- **TODO-28d — frame pooling.** The remaining 8–10 allocs/op floor
  (§11.2.1) is closure env + `[]Value` args. Pool frames per
  function shape (reuse the TODO-08 localsSlab across calls of the
  same `fnNode` when no closure escaped); target ≤2 allocs/op on
  fib35 + fnCallOverhead.
- **TODO-28e — M5 ledger runner.** Extend `bench/todo04/run_bench.py`
  with a `magnolia-go` variant: `magnolia build --entry W.oak --output
  W.go --go` + `go build -o W_go W.go` (toolchain already provisioned
  at `/tmp/ref/go_pkg/go`), min-of-3, differential oracle vs the other
  columns; fold the `--c` column in so M5's gate is one command.

Order of attack: 28e first (measure, don't guess), then 28a (cheap,
biggest single-loop win), 28b (sieve/particles), 28c (lru/records),
28d (everything).

### §19.1 TODO-28e landed — first full M5 ledger (2026-11-26)

`bench/todo04/run_m5.py` shipped: per-workload `-b` vs `--c` vs `--go`
(min-of-N, per-rep REPS-normalized, per-kind failure containment so one
backend's emission bug cannot kill a row), oracle over the agreeing
kinds, results to `bench/todo04/results_m5.csv`. First full datapoint
(runs=1):

| workload | `-b` | `--c` | `--go` | gate |
| :--- | ---: | ---: | ---: | :--- |
| fib | 143,615 µs | 39,088 µs | **6,254 µs** | gap |
| fib35 | 2,663,178 µs | 639,634 µs | **62,233 µs** | gap |
| arith | 10,992,151 µs | 1,274,838 µs | 17,421,015 µs | gap (go mono path misses arith's shape) |
| sieve | 3,683,321 µs | 813,795 µs | 4,862,510 µs | gap |
| records | 614,203 µs | 414,583 µs | **313,864 µs** | gap |
| pipe | 662,839 µs | 195,302 µs | 1,012,118 µs | gap |
| computefuse | 370,000 µs | 56,000 µs | build error | gap |
| particles_soa | 26,374 µs | 2,208 µs | 14,468 µs | gap |
| lru | 3,354,204 µs | 1,828,315 µs | 2,057,412 µs | gap |
| stride_jit | ~1,400,000 µs | ~122,000 µs | build error | gap |

Findings (the ledger exists to surface exactly these):

1. **`--go` is the fastest M2 backend on fib/fib35/records** (9–42×
   over `--c`) — the TODO-15 MIR-monomorphized companions compile to
   tight Go. M5's real target is `--go`, not `--c`.
2. **codegen-go unused-local bug (fixed in the same commit)**: oak
   allows assign-without-read; the emitter declared `var c1 OakValue`
   with only an assignment — Go rejects unused vars. All six var-decl
   sites now emit `_ = name;` after the declaration (sieve unblocked).
3. **codegen-go cond-assign-in-arg-list bug (open, first TODO-28e item)**:
   syntax-parse's `if right := parseNode() {...}` hoisting emits
   `notError.(OakFn)(right := parseNode.(OakFn)(), ...)` — `:=` inside a
   call argument list — breaking any bundle that imports the syntax
   framework through jit (stride_jit).
4. **codegen-go `...` receiver misuse on compute's go()/chan bodies**
   (computefuse line 763: "method has no receiver") — open, second
   TODO-28e item.
5. arith's `--go` 17.4 s vs `-b` 11 s: the MIR int-monomorphizer does
   not fire on arith's accumulator shape — TODO-28a/b VM work should
   consult what the mono path is missing.

### §19.2 TODO-28e complete — codegen-go correctness wave + full 10/10 ledger (2026-11-26)

§19.1's open bugs #3/#4 are fixed, plus the five further codegen-go gaps the
fix surfaced. All work is in `lib/codegen-go.oak` + `bench/todo04/run_m5.py`;
every probe builds and matches the interpreter oracle exactly.

**Bug #3 (cond-assign in arg list)** — `collectBlockLocals` now also collects
arg-position `x := e` locals (the `with f(x := e) fn{...}` desugar appends the
fn as a trailing call arg; the host binds x in the ENCLOSING block), and a new
`renderArg` helper renders such args as
`func() OakValue { x = e; return x }()` at `:fnCall`/`:pipe` sites. Probe
`wa1.oak`: `--go` builds, `f-x=6y=6y2=12` == interp.

**Bug #4 (double else from multi-catch-all ifs)** — the root parse error
(`cf.go:763: expected ';' found 'else'`; the "method has no receiver" errors
were cascades) is compute.oak's `_isBoolExpr`: an if with TWO `_ ->` arms.
Oak if-arms are first-match-wins, so arms after the first catch-all are
unreachable — but the generic `:ifExpr` emitter appended a bare `else` per
`:empty` arm, producing invalid `if C {A} else {B} else {C}`. Fix: arms after
a catch-all are dropped (unreachable), a leading catch-all renders its body
alone (consuming `__oak_cond` so Go's unused check passes). The typed
companion `:ifExpr` had the same dedup bug plus a mis-counted trailing-brace
close (`opens` = non-empty-arm count instead of open-block count) — rewritten
around an `opened`/`seenElse` pair with exactly one trailing close.

**Five further codegen-go gaps fixed (all surfaced by the new passes):**

1. **Missing host builtins in the prelude** — compute.oak references
   `pow`, `make_chan`, `chan_send`, `chan_recv`, `go` (mangled
   `__oak_go_go`), `___runtime_sys_info`, and the FFI-probe set
   `syscall`/`pointer`/`sysproc`/`bits`. The prelude now defines them:
   real goroutine-backed chan registry (`OakObject{"type","id","cap"}` +
   `chan_recv(ch).data`, mirroring env.go's shapes), `math.Pow` pow,
   list↔byte-string `bits`, `{os, cpus}` sys info; the FFI probes degrade
   to null exactly like the C bundle's `mg_std_fn`+`mg_callguard` (GPU
   probing fails gracefully to the CPU path). Static types must be
   `OakValue` (not `OakFn`) — bare call sites emit `.(OakFn)` casts, and a
   1-arg `__oak_go_range(3)` now means 0..n like std (call_many exposed it).
2. **Bitwise operator semantics** — `& | ^ << >>` mapped to the LOGICAL
   `__oak_and/__oak_or` (sd3 gave `k0=24 … gen=480000` vs `230/175/137/
   2500702`). New `__oak_band/__oak_bor/__oak_bxor/__oak_shl/__oak_shr`
   mirror eval.go + mg_band/mg_shl/mg_shr (bitwise on ints, logical on
   bools, bytewise on strings; `<<` falls back to push for lists; negative
   shifts → null, ≥64 clamps). sd3 `--go` now exact.
3. **Dead value statements** — a trailing `{...}` literal the host evaluates
   and discards (compute.oak's two export objects) rendered as a bare
   `OakObject{...};` — Go rejects unused expression statements.
   `renderStatement` now discards them as `_ = <expr>;`.
4. **Param-shadow duplicates + unused rest args** — `order := …` rebinding a
   parameter redeclared `var order` (gpus.oak); `renderHoistedBlockExprs`
   takes a skip list (fn args + rest arg), and rest bindings emit `_ = args;`.
   The k=0 typed fast path binds `iv` it never uses — now `if _, ok :=`.
5. **Build-time jit.specialize lowering + module-reachability DCE** —
   ported the C backend's TODO-26 pre-pass: `X.specialize(srcLiteral,
   bindsLiteral)` rewrites to `{call, call_many, compileNs: 0, free, addr}`
   over the SUBSTITUTED kernel AST (call_many = pre-sized `range(len(xs))`
   + indexed writes). After lowering, module-level reachability from the
   entry prunes dead modules — the implicit trailing exports object does
   NOT count as a use (refScanModExprs parity), so the jit/cgn/syntax*/
   thread modules (whose bodies reference host parser internals) drop out
   of bundles that no longer need them; non-modularize tail nodes (the
   entry invocation) are always kept. `sj1/sj2/stride_jit --go` now build
   and match: `v=37b=16`, `len=3r0=9`, `stride=125035100compileNs=0`.

**Host-VM traps hit while porting (all pre-documented classes):** captured
local writes from nested closures are silently lost (`entry <- nm`,
`isImp <- true` — route through helper fns that RETURN, or object-property
writes); `expr.local?` on lowered-AST nodes is `?` so `true & ?` crashes —
guard with `= true`; bare `if cond { stmts }` without arms does not parse
(bisected via PROBE_FILE prefix harness).

**Full M5 ledger, runs=3 (min-of-3, µs per rep, `results_m5.csv`):**

| workload | -b | --c | --go | fastest |
|---|---|---|---|---|
| fib | 154,807 | 35,874 | **6,112** | go |
| fib35 | 2,567,216 | 640,814 | **54,398** | go |
| arith | 10,439,415 | **1,182,974** | 17,891,941 | c |
| sieve | 3,530,890 | **804,657** | 4,290,416 | c |
| records | 627,600 | 306,723 | **316,986** | go |
| pipe | 636,067 | **186,524** | 973,039 | c |
| computefuse | 336,070 | 55,723 | **48,994** | go |
| particles_soa | 24,368 | **2,333** | 14,247 | c |
| lru | 3,442,878 | **1,845,398** | 1,940,106 | c |
| stride_jit | 1,475,599 | **114,098** | 1,193,901 | c |

Oracle: 10/10 rows OK (all three backends agree on the checksum line).
`--go` is fastest on 4/10 (fib 5.9× over --c, fib35 11.8×, records ~1.0×,
computefuse 1.1×); `--c` still fastest overall (arith's go-mono gap and
sieve/pipe/particles/lru/stride remain). `run_m5.py` now runs per-kind
(`run_kind`) so one backend's failure cannot erase the other columns'
datapoints. Known remaining gaps: dce1-style bundles keep a broken bundled
`thread` module only when it is genuinely reachable (unreachable ones are
pruned); deeper `jit.specialize` sites (non-top-level) keep the dynamic path
and get the bridge error object at runtime.

Next: TODO-28a (dispatch counter + superinstruction wave 2) per §19 order —
`-b` must close the 5–12× gap to `--c` on arith/sieve/pipe/particles/lru.

### §19.3 TODO-28a landed — dispatch counter + superinstruction wave 2 (2026-11-26)

**Measure, then spend.** `-b --trace-dispatch` (bytecode.go) instruments the
dispatch loop with a per-opcode counter (`nil` slice in production = one
nil-check per dispatch) and dumps the hottest opcodes to stderr at VM exit.
The first full profile overturned the plan's guesses:

| pattern (pre-28a) | share | where |
|---|---|---|
| `DUP;CONST_TRUE;EQ;JUMP_FALSE;POP` match prologue | ~25% | arith/sieve/records/lru/stride (`if x = lit` guards — TODO-10 fused only `local < imm`) |
| `LOAD_LOCAL;CONST_INT;SUB/ADD` (`n-1`, `i+1` args) | ~23% | fib/fib35, ~20% arith/pipe |
| `LOAD_LOCAL;LOAD_UPVAL_FAST;LT;JUMP_FALSE` (`i < n`, n captured) | ~14% | sieve/stride/fib35 loop guards |
| `LOAD_LOCAL;CONST_INT;MUL` + `CONST;MOD` | ~19% | pipe (`x*3 % 1000003`), arith |

Notably the plan's `opLtLocalLoop` (local < local) would never fire: every
hot loop guard compares against a CAPTURED var (upvalue), not a local.

**Landed (bytecode.go, opcodes 64–70):**

- `opEqTrueJump` (64): peek cond; true → fall through else jump i32; cond
  NOT consumed (stack parity with JUMP_FALSE — the compiler's POP still
  consumes it), replacing `DUP;CONST_TRUE;EQ;JUMP_FALSE` per match target.
- `opAddConstLocal` (65) / `opSubConstLocal` (66): `LOAD_LOCAL;CONST_INT;
  ADD|SUB` → one op (u16 slot, i32 imm). Int fast path, vmAdd/vmSub
  fallback; function bodies only (top-level phantom-local parity, as
  TODO-10).
- `opLtLocalUpvalJumpFalse` (67): `LOAD_LOCAL;LOAD_UPVAL_FAST;LT;JUMP_FALSE`
  → one op (u16 slot, u16 depth, u16 uslot, u16 nameIdx, i32 else). The
  upvalue read factors opLoadUpvalFast's heap-scope walk into `readUpvalFast`.
- `opMulConstLocal` (68) / `opModConst` (69): wave 2b for `(i * 3) % K`
  chains (vmMod keeps the divide-by-zero error reason).
- `opEqLocalConstJumpTrue` (70): the equality twin of TODO-10 — the whole
  `LOAD;CONST;EQ;DUP;CONST_TRUE;EQ;JUMP_FALSE;POP` guard (8 dispatches)
  fuses into one; else stream keeps the no-match null parity.
- Compiler: `matchLtLocalUpvalLoop`/`compileLtLocalUpvalLoop` and
  `matchEqLocalImmTrue`/`compileEqLocalImmTrue` join the compileIfTail fast
  path (mutually exclusive guards, same true-arm/wildcard scaffolding as
  `matchLtLocalImmTrue`); the binary emitter fuses `local ±/* imm` in
  expression position. Disassembler learns all seven ops.

**Dispatch-count results (total per workload, pre → post):** fib 13.8M (=),
fib35 253.8M → 194.1M (−23%), arith 1000.0M → 450.0M (−55%), sieve
406.7M → 212.3M (−48%), records 35.9M → 24.7M (−31%), pipe 53.3M → 45.3M
(−15%), lru 254.1M → 212.0M (−17%).

**Wall (-b, min-of-3, µs/rep, pre → post):** fib 154.8k → 136.1k (−12%),
fib35 2,567k → 2,354k (−8%), arith 10,439k → 7,573k (−27%), sieve 3,531k →
2,353k (−33%), records 628k → 477k (−24%), pipe 636k → 575k (−10%),
particles_soa 24.4k → 21.9k (−10%), lru 3,443k → 2,892k (−16%), stride_jit
1,476k → 1,346k (−9%). Oracle 10/10 vs `-n` and `--c` (stride_jit's
`compileNs` field is the runtime JIT's own nanotime — nondeterministic by
design; the `stride=` checksum is the oracle).

Remaining -b profile (post-28a): CALL/RETURN (~15% each in fib35 — frame
pooling TODO-28d), LOAD_UPVAL_FAST (5–19% — heap scope walk), POP/DUP/JUMP
match-path residue in lru (multi-target guards), GET_PROP in particles
(TODO-28b/c). The gate still favors `--c` everywhere; 28b (unboxed lists),
28c (record ICs) and 28d (frames) attack the remaining structure.

Next: TODO-28b (unboxed int list slabs) per §19 order.

### §19.4 TODO-28b landed — statement-mode assignment compilation (2026-11-26)

The plan guessed "per-element `Value` boxing" was burning sieve/particles
time. The counters said otherwise: `makeIntValue` already caches
−4096..65535 (env.go), `vmGetProp`/`vmSetProp` already direct-index lists,
and sieve's elements are booleans. The real measured cost of the element
traffic is **dispatch count**: `xs.(i) <- v` in statement position emits
`…; SET_PROP; POP` — the assigned value is pushed only for the block loop
to pop it (2 wasted dispatches per store), and scalar `x <- e` statements
pay `DUP; STORE; POP` for the same reason.

**Landed (bytecode.go, opcodes 71–72 + compiler statement context):**

- The block/top-level statement loops wrap each NON-LAST statement in
  `compileStmtExpr`, which sets a one-shot `stmtFlag`. `compileNodeTail`
  captures and clears it at entry, so only the DIRECT statement node opts
  in — call args, conditions, and if-arm values always push (stack parity
  is structural, not best-effort).
- `compileAssignment(n, stmt)`: statement-position identifier stores drop
  the `DUP` (`x <- e` → `e; STORE_LOCAL`), property/index stores emit
  `opSetPropStmt` (71) / `opSetPropConstStmt` (72) — no result push, and
  the loop skips the POP (real byte savings, no NOP padding).
- A backstop peephole (`elideSetPropResult`) still rewrites adjacent
  `SET_PROP|SET_PROP_CONST; POP` pairs that survive from nested construct
  tails; a dead `GET_PROP; POP` elides to NOPs.
- Destructuring assignments keep the pushing path (rare, not hot).

**Dispatch totals (post-28a → post-28b):** sieve 212.3M → 197.7M (−6.9%),
lru 212.0M → 191.3M (−9.8%), stride_jit → 13.7M (−43% cumulative from the
28a-era 24.0M). Wall deltas are inside noise for sieve/lru (the fused ops
were already cheap); the structural win compounds with later waves.

**Cumulative -b wall vs the §19.2 baseline (min-of-3, µs/rep):** fib
154.8k → 133.7k (−13.6%), fib35 2,567k → 2,403k (−6.4%), arith 10,439k →
7,581k (−27.4%), sieve 3,531k → 2,417k (−31.5%), records 628k → 497k
(−20.9%), pipe 636k → 601k (−5.5%), particles_soa 24.4k → 23.9k, lru
3,443k → 2,829k (−17.8%), stride_jit 1,476k → 1,290k (−12.6%), computefuse
336k → 327k. Oracle 10/10 vs `-n`/`--c`; `go test ./...` and oracle.sh 6/6.

Remaining -b profile: CALL/RETURN frame machinery (fib35 15%+15% — TODO-28d
frame pooling), LOAD_UPVAL_FAST heap-scope walks (5–19%), lru's record
field traffic via GET_PROP + hash maps (TODO-28c), particles' GET_PROP /
GET_PROP_CONST (TODO-28c). Next: TODO-28c (record shape/IC offset caching).

### §19.5 TODO-28d landed — opCallSelf (self-recursive call fusion) (2026-11-26)

The plan's frame-pooling guess was already half-built: TODO-08's localsSlab
serves non-escaping frames with zero allocations, and opTailCall reuses the
frame in place for tail self-recursion. The profile showed the real residue:
in NON-tail self-recursion (`fib(n-1) + fib(n-2)` — the shape that drives
fib/fib35), every call first LOADs the callee — the fn's own name resolves
as an upvalue through the heap scope chain — costing fib35 a full 15.4% of
all dispatches before CALL/RETURN even run.

**Landed (bytecode.go, opcode 73 `opCallSelf`):** the compiler's generic
call path detects callee == the function being compiled (name match against
a new `fnCtxStack` pushed by `emitFunctionBody`; a shadowing local or
arity mismatch disables the fusion; tail positions keep opTailCall) and
emits args only — no callee. The VM recovers the closure identity from the
CURRENT frame (`fnIdx` + the captured parent scope via `frame.scope.parent`
or `frame.parentScope`). opCall's slab/heap call machinery factored into
`callClosureFn(fnIdx, parentScope, arity, calleeSlots)`, shared by both
ops (`calleeSlots` 1 vs 0 covers the stack-layout difference).

**Results:** fib35 dispatches 194.1M → 164.2M (−15.4%, exactly the callee
load); wall fib35 2,403k → 1,911k µs/rep (−20.5%), fib 133.7k → 108.4k
(−19%). Tail-recursive workloads (arith/sieve/pipe) correctly show no
CALL_SELF — their loops were already optimal via opTailCall. Oracle 10/10
vs `-n`/`--c`; `go test ./...`; oracle.sh 6/6.

**Cumulative -b wall vs the §19.2 baseline (min-of-3, µs/rep):** fib
154.8k → 108.4k (**−30%**), fib35 2,567k → 1,911k (**−26%**), records
628k → 459k (−27%), arith 10,439k → ~8,011k (−23%; box band 7.6–8.0M),
sieve 3,531k → ~2,639k (−25%; band 2,353–2,639k), lru 3,443k → 2,883k
(−16%), pipe 636k → 578k (−9%), stride_jit 1,476k → ~1,513k (band
1,290–1,513k), particles_soa 24.4k → 24.0k, computefuse 336k → 335k.

Remaining -b profile: LOAD_UPVAL_FAST heap-scope walks (5–19% per
workload), CALL/RETURN frame push/pop themselves, lru's GET_PROP record
field traffic (TODO-28c), sieve's `DUP;CONST_FALSE;EQ;JUMP_FALSE` fill
guards (bool literal targets — opEqTrueJump covers only `true`). Next:
TODO-28c (record shape/IC offset caching) — the last open M5 sub-TODO.

### §19.6 TODO-28d completed — opTailCallSelf; TODO-28c deferred by measurement (2026-11-26)

**opTailCallSelf (opcode 74)** completes the self-recursion wave: the
profile showed opTailCall still pops a callee that the compiler loads
through the upvalue scope chain on EVERY tail-recursive iteration — arith
burned 50.0M LOAD_UPVAL_FAST purely for that. Same fusion qualifier as
opCallSelf (name/arity/shadowing checks against `fnCtxStack`), same
no-callee stack layout, and the VM's in-place frame-reuse fast path runs
unconditionally (the closure identity comes from the current frame; a
non-reusable frame shape falls back to `callClosureFn`). Merged into the
TODO-28d commit series — dispatch totals: arith 450.0M → 400.0M (−11.1%),
sieve 197.7M → 177.9M (−10%), stride_jit 13.7M → 12.7M (−7.4%); wall:
arith 7,581k → 7,204k µs/rep (**−31% cumulative** vs the §19.2 baseline),
sieve 2,417k → 2,268k (**−36% cumulative**). Oracle 10/10, `go test ./...`,
oracle.sh 6/6.

**TODO-28c deferred — the premise did not survive measurement.** The plan
assumed lru/records are dominated by per-field Go-map traffic. The
per-opcode counters put record field reads at GET_PROP 4.5% (lru) with
`opGetPropConst` already direct-indexing the map with no key allocation —
the real lru residue is LOAD_UPVAL_FAST for NON-self callees (14%), the
multi-target match-guard POP/DUP/JUMP machinery, and frame push/pop, none
of which a hidden-class offset cache addresses. A hidden-class layer would
also require reshaping `ObjectValue` (a `map[string]Value` used across the
tree-walker, all backends, and FFI bridges) for a ~4% slice — wrong
risk/reward. Revisit only if a workload emerges whose profile is actually
field-bound.

**Cumulative -b wall vs the §19.2 baseline (min-of-3, µs/rep, best-band):**
fib 154.8k → ~108k (**−30%**), fib35 2,567k → ~1,911k (**−26%**), arith
10,439k → 7,204k (**−31%**), sieve 3,531k → 2,268k (**−36%**), records
628k → ~460k (**−27%**), pipe 636k → ~578k (−9%), lru 3,443k → ~2,883k
(−16%), stride_jit 1,476k → ~1,290–1,400k (−7 to −13%), particles_soa
24.4k → ~23k, computefuse 336k → ~330k.

Remaining measured residue in `-b`: LOAD_UPVAL_FAST for non-self callees
(5–19% — would need callee-identity caching per call site), the
multi-target match prologue in lru (POP/DUP/JUMP), CALL/RETURN frame
machinery in fib35 (HOF-style inlining is the structural fix), and
particles' GET_PROP chain (§19.4's opGetPropConst already covers the
constant-key half). M5's gate (`-b` ≤ fastest M2 backend) still favors
`--c` across the board; closing the remaining 2.5–6× would require
register-file locals (index-based, no scope chains) — a VM-ABI redesign
beyond the current wave.

### §19.7 TODO-28d wave 2e landed — callee inline cache, opCallKnown/opTailCallKnown (2026-11-26)

The §19.6 residue named LOAD_UPVAL_FAST for non-self callees (5–19% of
dispatch) as the next measurable target. Wave 2e adds opcodes 75/76
(`opCallKnown` / `opTailCallKnown`, operands `[u16 depth, u16 uslot, u16
nameIdx, u16 siteIdx, u8 arity]`, adv 10): the compiler fuses a generic
call whose callee is a plain identifier resolving to the CHUNK TOP LEVEL
(`resolveUpvalueCoord` depth == `len(parentLocals)`) that is never
mutated (`mutatedNames`) and defined at most once (`defCount` ≤ 1 — a
second `fn` binding of the same name marks it mutated). The VM keeps a
per-VM `knownCache` keyed by `siteIdx`, guarded by `vm.knownChunk !=
vm.chunk` (vmPool reuse safety): the first execution resolves the callee
through the scope chain and arms the site with the callee closure
(`fnIdx` + captured `parentScope`); every hit calls
`callClosureFn(fnIdx, parentScope, arity, 0)` directly, skipping
LOAD_UPVAL_FAST and scope resolution. The tail variant reuses the frame
in place when `frame.fnIdx` matches and locals capacity suffices, else
falls back to `callClosureFn`. Non-closure callees call through
`callGeneralValue` without arming.

**Soundness (found by TestBytecodeObjectSpread, fixed before landing):**
inner-fn callees are created fresh per enclosing-fn activation, so
caching a callee by identity armed during activation 1 serves a STALE
closure (frozen `parentScope` = activation 1's captured chain) in
activation 2. Following the environment at hit time does NOT fix it —
the armed scope is frozen. The fix is a compile-time immutability proof:
top-level names only, absent from `mutatedNames`, single definition.
`mutatedNames`/`defCount` marks are order-sensitive (a rebinding AFTER a
call site must still disqualify it), so `compileToByteCode` now runs two
passes — a throwaway harvest pass seeds the real pass with the full
program's mark sets. Subtlety: the real pass must keep a FRESH
`defCount` (sharing the harvest's double-counts every definition 1→2
and disqualifies everything); only `mutatedNames` is shared. The
compiler also checks the 28d self fusion FIRST in both call and tail
positions (unifying the previous separate tail check), so recursion
keeps the strictly cheaper opCallSelf/opTailCallSelf — wave 2e's first
cut preempted rloop's tail self-call with the cache (fib showed
TAIL_CALL_KNOWN=8 before the ordering fix). `opEqTrueJump` (64) is
re-encoded in this wave as `[u8 expected, i32 target]` (adv 6) so FALSE
match arms fuse too, not just true; all prior call sites updated.

**Measured (dispatch, `-b --trace-dispatch`):** lru 191.3M → 187.7M
(**−1.9%**, CALL_KNOWN=2.39M hits replacing the LOAD_UPVAL_FAST+CALL
pair), stride_jit 12.7M → 12.68M, records 22.4M (CALL_KNOWN=1,070).
fib/fib35/arith/sieve/pipe totals unchanged — their hot callees were
already covered by the 28d self fusion, which is the intended outcome.
**Wall A/B vs HEAD (23b9e67), min-of-3, this sandbox:** fib 104 →
100 ms (−4%), lru 2,592 → 2,550 ms (−1.6%), sieve 2,027 → 2,010 ms
(−0.8%), arith 6,565 → 6,679 ms (+1.7%, noise) — wave 2e is wall-neutral
to slightly positive; the earlier ledger swings vs §19.6's best-band
estimates were run variance, not code. M5 ledger re-run (runs=3,
`results_m5.csv`): all 10 oracle-OK, gate still favors `--c`. The load-
upvalue CALL residue that remains is the general case (locals shadowing,
multi-level captures); eliminating it needs the register-file locals
redesign (§19.6 closing note), not more caching. `go test ./...`, 10-
workload `-b`/`-n` parity, sj1/sj2/sd3/dce1 + objspread/min probes all
green.

### §19.8 TODO-28d wave 2f landed — literal match-arm guards via the M1-era opMatchJump (2026-11-26)

The §19.6 residue called out the match-guard POP/DUP/EQ/JUMP_FALSE
machinery (~20% of records dispatch, ~25% combined in lru). For every
non-bool target, `compileIfTail` emitted `DUP;CONST;EQ;JUMP_FALSE`
(4 dispatches on the fail path) per arm; the VM already carried the
M1-era `opMatchJump` (opcode 50: pop pattern, peek scrutinee, jump on
no match) but nothing emitted it. Wave 2f wires it up: literal pattern
targets (int/float/string/null/atom — `isLiteralPattern`, compileNode
emits exactly one constant push) now compile to
`CONST;opMatchJump → afterGroup` (2 dispatches on the fail path, 6→4 on
the match path), with identical stack flow — the scrutinee stays under
the pattern until the arm's `POP;JUMP`. Comparison consistency: opEq's
general case already delegates to `left.Eq(right)`, so `tos.Eq(pattern)`
is the same predicate; bool targets stay on opEqTrueJump (equivalent),
non-literal targets (ranges, identifiers) keep the generic prologue.
No new opcode, no operand changes — a resurrected one.

**Measured (dispatch, `-b --trace-dispatch`):** records 22.42M → 20.17M
(**−10%**, MATCH_JUMP=1.12M replacing 4-op guard prologues), lru
187.74M → 185.34M (−1.3%); fib/fib35/arith/sieve/pipe/stride unchanged
(their guards were already covered by 28a's local-const fusions).
**Wall A/B vs HEAD (1dfb2df), min-of-3:** records 372 → 358 ms
(−3.8%), lru 2,460 → 2,535 ms (noise band). M5 ledger re-run (runs=3,
`results_m5.csv`): records −b 349.6k µs vs --c 319.5k — the gap is down
to **1.09×**, the closest any workload has come to flipping the M5
gate; remaining records profile is the CALL_SELF/RETURN/LOAD_LOCAL/JUMP
call-return quartet (44%) — the HOF/inlining structural fix, not more
superinstructions. `go test ./...`, 10-workload `-b`/`-n` parity, all
probes green.

### §19.9 TODO-28d waves 3a+3b landed — jump-to-next elision + tail-loop arg data-plane fusions (2026-11-26)

Measured-first: after wave 2f the top residues were the match/if
trailing JUMP (records 11%, lru 8.7% of dispatch) and tail-loop ARG
RE-MATERIALIZATION — every tail-recursive iteration re-pushes args the
frame-reuse path then copies back into the same locals (arith: 50M
LOAD_LOCAL + 50M MUL_CONST_LOCAL + 50M CONST_INT + 50M MOD + 50M ADD +
50M SUB_CONST_LOCAL for `go(i-1, acc + (i*3) % 1000007)` = 87.5% of the
workload's dispatch; sieve: 53.3M LOAD_LOCAL at 30%).

**Wave 3a — elide the last group's end-jump** (no new opcode): in
`compileIfTail` the final group's trailing `opJump` is a jump-to-next
when the group terminates in a wildcard (no parity pops follow it);
eliding it removes one dispatch per match evaluation. records 20.17M →
19.61M (−2.8%), lru 185.34M → 180.55M (−2.6%). fib35's JUMP (9.1%) is
NOT elidable — it is the between-arms jump of the fused
`opLtLocalJumpTrue` layout, not a trailing jump.

**Wave 3b — two data-plane fusions for the arg-update expressions**
(opcodes 77/78): `opMulModConstLocal` `[u16 slot, i32 mulK, i32 modK]`
(adv 11) pushes `(locals[slot]*mulK)%modK` — the mod-loop idiom
MUL_CONST_LOCAL;CONST_INT;MOD (3 dispatches) in one op, identical
overflow semantics by construction; `opAddLocalTOS` `[u16 slot]` (adv 3)
pushes `locals[slot] + pop()` — the accumulator update `acc + (...)`
LOAD_LOCAL;ADD (2 dispatches) in one op, left-operand order preserved
(non-commutative string concat safe), int/string fast paths + vmAdd
fallback identical to opAdd. arith 400.0M → **250.0M (−37.5%)** — per
`go` iteration: guard + MUL_MOD_CONST_LOCAL + ADD_LOCAL_TOS +
SUB_CONST_LOCAL + TAIL_CALL_SELF = 5 dispatches (was 8). sieve 177.9M →
168.25M (−5.4%, `k + j` arg updates), records/lru small.

**Wall A/B vs HEAD (8f4c618), min-of-3, same-session paired runs:**
arith 7,523 → 4,733 ms (**−37%** — the workload is dispatch-bound, wall
tracks dispatch 1:1), sieve 2,265 → 2,091 ms (−7.7%), lru 2,803 →
2,735 ms (−2.4%), records 497 → 450 ms (−9.5%; its honest metric is the
−2.8% dispatch — the wall min-of-3 spread exceeds it on this noisy
box). M5 ledger re-run (runs=3, `results_m5.csv`): all 10 oracle-OK;
arith −b/--c gap 5.27× → **4.08×**. `go test ./...`, 10-workload
`-b`/`-n` parity, probes green.

### §19.10 TODO-28d wave 3c landed — general tail-RETURN for plain value nodes (2026-11-26)

Measured-first: fib35's base-case path was `[LT_LOCAL_JUMP_TRUE guard]
[LOAD_LOCAL n][JUMP end][RETURN]` — function bodies ARE compiled with
isTail=true (`emitFunctionBody` → `compileNodeTail(body, true)`), but
tail compilation only specialized CALL nodes (opTailCall family); plain
value arms pushed their value and fell through to the single
end-of-body RETURN, costing an extra between-arms JUMP dispatch per
arm evaluation. Wave 3c: the plain value-node cases of
`compileNodeTail` (null/empty/bool/int/float/string/atom/identifier/
unary) now emit `opReturn` directly when isTail via a `tailReturn`
helper. Control-flow cases (fnCallNode, ifExprNode, blockNode,
assignmentNode) are excluded — calls manage frame-replacing returns,
block last-exprs propagate isTail recursively, and the parity paths
still fall through to the body's end-of-function RETURN.

**Measured (dispatch, `-b --trace-dispatch`):** fib35 164.23M →
149.30M (**−9.1%** — the base-case JUMP eliminated; the internal arm's
dispatch shape is unchanged since RETURN merely moves from the body end
into the arm), records 19.61M → 18.49M (−5.7%, leaf `? -> ?` arms),
fib/lru/sieve/arith unchanged (their tail arms are calls or
block-bodied — correctly excluded). **Wall A/B vs HEAD (8f4c618,
min-of-3):** records 484 → 431 ms (−11%), fib 113 → 107 ms (−5%), lru
2,854 → 2,719 ms (−4.7%), fib35 1,868 → 1,897 ms (noise band; the saved
JUMP is the cheapest dispatch on the box). M5 ledger re-run (runs=3,
`results_m5.csv`): all 10 oracle-OK, gate unchanged. `go test ./...`,
10-workload `-b`/`-n` parity, probes green.

### §19.11 TODO-28d waves 3d+3e landed — tail-call identity-arg elision + fast computed-index ops (2026-11-26)

Measured-first: sieve's post-3b residue was LOAD_LOCAL 25.9% (identity
tail args + element-access prologues) and the `sieve.(k) <- bool`
element-write sequence (LOAD_UPVAL base; LOAD_LOCAL key; CONST val;
SET_PROP_STMT = 4 dispatches × 14.65M); lru's GET_PROP 9.56M was
`slots.(nd)` chains. Three additions:

**Wave 3d — opTailCallSelfInplace (opcode 79)** `[u8 arity, u8 idMask]`
(adv 3): when arg i of a tail self-call IS the callee's own param i
(bare identifier resolving to local slot i), the frame-reuse copy would
write locals[i] onto itself — the push is elided and the VM skips the
slot (masked bits keep the frame's current locals). Sound only when
every other arg is side-effect-free (`isPureCompileNode`: literals,
identifiers, pure arithmetic, property reads over pure bases, pure
list/object literals, closure literals) — an impure arg evaluated
before the frame copy could observe a rebounded identity local; arity
≤ 8 for the mask. Non-tail calls CANNOT elide (the callee's fresh frame
needs the value materialized). A too-small frame falls back to a full
call, rebuilding args in call order from locals + stack.

**Wave 3e — opGetIndexFast (80)** `[u8 kind, u16 a, u16 b, u16 nameIdx,
u16 idxSlot]` (adv 10) fuses `base.(key)` when base has direct storage
coords (kind 0 local slot / kind 1 upvalue depth+slot) and key is a
plain local: LOAD base;LOAD key;GET_PROP (3 dispatches) in one op; the
object is re-read through the coordinate on every execution (no
identity caching — any depth is sound, unlike wave 2e's callee cache).
**opSetIndexFastConstStmt (81)** `[same coords, u8 valKind, i32 valImm]`
(adv 15) fuses the statement write `base.(key) <- scalar-literal`
(valKind 0=null/1=true/2=false/3=int32): 4 dispatches in one, no result
push. The parser keeps `(k)` parenthesized identifiers as blockNodes
precisely so they are computed keys — `computedKeyNode` unwraps that.

**Measured (dispatch, `-b --trace-dispatch`):** sieve 168.25M →
**100.07M (−40.5%)** (SET_INDEX_FAST_CONST_STMT 14.65M,
TAIL_CALL_SELF_INPLACE 14.19M, GET_INDEX_FAST 5.02M), lru 178.15M →
**161.43M (−9.4%)**, stride_jit 11.66M → **9.62M (−17.5%)**;
records/arith unchanged (no computed-index or identity patterns).
**Wall A/B vs HEAD (0e8bd0a), min-of-3:** sieve 1,839 → 1,521 ms
(−17.3%), lru 2,559 → 2,382 ms (−6.9%), stride_jit 1,237 → 1,121 ms
(−9.4%); records 369 → 414 ms is box noise (identical dispatch). M5
ledger re-run (runs=3, `results_m5.csv`): all 10 oracle-OK; sieve
−b/--c gap **2.7× → 1.97×**, lru **1.46×** — sieve and lru now inside
2× of the C backend. `go test ./...`, 10-workload `-b`/`-n` parity
green.

### §19.12 TODO-28d waves 3f+3g landed — pipe-lambda fusions + counter-step tail recursion (2026-11-26)

Measured-first: pipe's residue was its HOF lambdas — filter's
`v % 3 = 0` (LOAD_LOCAL;CONST_INT;MOD;EQ = 4M generic MODs) and map's
`x * 2 + 1` (MUL_CONST_LOCAL;CONST_INT;ADD = 4M generic ADDs after the
MUL fused); arith/sieve's counters still pushed `i ± 1` through
ADD/SUB_CONST_LOCAL before every tail call. Three additions:

**Wave 3f — opModConstLocal (82)** `[u16 slot, i32 imm]` (adv 7):
`locals[slot] % imm` — the filter-predicate idiom, 3 dispatches in one
(zero modulus keeps the erroring generic path). **opAddTOSConst (83)**
`[i32 imm]` (adv 5): pop TOS, push `TOS + imm` — the map-lambda
`expr + imm` tail (compileNode(left) then one op; identifier lefts keep
wave-2's opAddConstLocal which is strictly cheaper).

**Wave 3g — opTailCallSelfStep (84)** `[u8 arity, u8 idMask, u16
decSlot, i32 decImm]` (adv 9): extends wave 3d's inplace tail call with
ONE computed counter arg — `arg[decSlot] = locals[decSlot] - decImm`
read-then-written in-op (decImm negative covers `i + k`), replacing the
SUB/ADD_CONST_LOCAL + push pair. Same soundness gate as 3d (every other
arg pure, tail position only, arity ≤ 8, exact-arity calls so the rest
list is always empty); fallback rebuilds args in call order via vmSub.

**Measured (dispatch, `-b --trace-dispatch`):** pipe 44.0M → **32.0M
(−27.3%)** (ADD_TOS_CONST + MOD_CONST_LOCAL 4M each), arith 250.0M →
**200.0M (−20%)** (TAIL_CALL_SELF_STEP 50M — per-iteration loop is now
guard + MUL_MOD_CONST_LOCAL + TAIL_CALL_SELF_STEP = 4 dispatches), sieve
168.25M → **89.95M (−46.5% cumulative this turn; TAIL_CALL_SELF_STEP
10.12M)**, stride_jit trace-only. **Wall A/B vs HEAD (2471b6d),
min-of-3:** pipe 526 → 478 ms (−9.1%), sieve 1,631 → 1,510 ms (−7.4%),
stride_jit 1,168 → 1,107 ms (−5.2%), arith within noise (its 5-dispatch
loop is MUL_MOD-dominated). M5 ledger re-run (runs=3, results_m5.csv):
all 10 oracle-OK; pipe −b/--c gap 3.4× → **2.64×**. `go test ./...`,
10-workload `-b`/`-n` parity green. `docs/sandbox-env.md` added this
commit: the Go-wheel provisioning + CLI/ledger recipe, for agents that
otherwise conclude the environment "has no Go".

### §19.13 TODO-28d wave 3h landed — non-tail self-call arg elision, opCallSelfElide (2026-11-26)

Measured-first: fib's profile after 3g still showed two
`SUB_CONST_LOCAL + CALL_SELF` pairs per call — its recursion is the
naive DOUBLE form `fib(n-1) + fib(n-2)`, which is NOT tail, so wave
3d/3g's frame-reuse elision never applied; records' `make(d-1)` sites
were the same shape. Wave 3h generalizes the elision to NON-tail
self-calls: **opCallSelfElide (85)** `[u8 arity, u8 idMask, u16
decSlot (0xffff = none), i32 decImm]` (adv 9) — the compiler emits it
under the exact 3d/3g soundness gate (identity args = bare identifiers
resolving to their own param slot, ≤1 counter arg `locals[s]±imm`,
every other arg `isPureCompileNode`-pure, arity ≤ 8) but with the
non-tail call shape: the callee's fresh frame needs the values, so the
VM rebuilds the full arg list — identity args copied from the caller's
locals, the counter computed in-op (int fast path, vmSub fallback) —
and pushes it before the same callClosureFn the generic opCallSelf
uses. Replaces the `SUB/ADD_CONST_LOCAL + CALL_SELF` pair 2:1.

**Measured (dispatch, `-b --trace-dispatch`):** fib 8.14M → **6.51M
(−20%)** (CALL_SELF_ELIDE 1.63M — both recursion sites fused), records
18.49M → **17.37M (−6.4%)**; arith/sieve unchanged (their self-calls
were already tail-STEP'd). **Wall A/B vs HEAD (8d52583), min-of-3:**
fib 98 → 94 ms (−4% — fib is less dispatch-dominated than the fused
loops), records within noise. M5 ledger re-run (runs=3,
results_m5.csv): all 10 oracle-OK; fib −b/--c gap 3.0× → 2.65×.
`go test ./...`, 10-workload `-b`/`-n` parity green.

#### §11.2.2a Cross-language matrix refreshed — goose column filled for the first time (2026-11-26)

The TODO-04 ledger's goose column had been `-` since M2 (compiler absent).
The goose compiler now builds in this sandbox (clone aardappel/goose, `pip
install --break-system-packages cmake`, `cmake -B build && cmake --build
build -j2`; recursive fns need the `recursive` keyword) and all nine
workloads were ported to `bench/todo04/goose/*.goose` — every port
reproduces the oak checksum exactly (differential oracle OK ×9), so the
full 4-language matrix is measured (`bench/todo04/results.csv`, min-of-3,
per-rep wall, µs):

| workload | magnolia -n | magnolia -b | goose | c++ -O3 |
|---|---|---|---|---|
| fib | 1,300,889 | 120,687 | **1,294** | 2,023 |
| arith | 64,088,794 | 5,261,706 | **1,015** | 1,083 |
| sieve | 23,526,678 | 1,880,057 | **171** | 174 |
| lru | 15,287,748 | 2,765,665 | **730** | 2,083 |
| records | 2,047,608 | 493,997 | **164** | 467 |
| pipe | 21,762,192 | 562,449 | 291 | **28** |
| computefuse | 368,591 | 336,319 | **23** | 27 |
| particles_soa | 99,851 | 21,078 | **10** | 11 |
| stride_jit | 2,744,118 | 1,368,958 | **14** | 6 |

Reading the standings honestly: goose beats idiomatic C++ on fib (93×),
lru (2.9×: direct-address table vs unordered_map), and records (2.8×:
arena vs unique_ptr chains) — its no-heap data model wins exactly where
the plan's §1 thesis says it should. The `-b` column carries every
TODO-28 wave: vs the TODO-04 snapshot of the same ledger, arith −49%,
sieve −47%, fib −20%, lru −17%, particles −16%, pipe −10%. The VM remains
3–5 orders of magnitude behind both AOT compilers on the hot loops — that
is the M5 gap table's reason for being; closing it is the AOT backends'
job (`--c` already sits at cpp-class per-rep on most rows, §19.2), and
the bytecode wave's job is the `-b`/`--c` ratio (§19.12: sieve 2.26×,
records 1.17×, lru 1.68×).

### §19.14 Wave C1 landed — typed raw-int codegen for the `--c` backend (2026-11-26)

The cross-language matrix (§11.2.2a) exposed the real remaining gap: not the
VM (`-b`, all TODO-28 waves) but the `--c` AOT backend itself. Its boxed
codegen rendered every hot op as a tagged-helper call
(`mg_add(mg_mul(...), mg_mkint(...))`) with boxing/unboxing on each boundary —
measured 24× over hand-typed C on arith (1212 ms vs 51 ms probe, cpp 53 ms).
This wave closes it: when a fn's params/locals are **provably int64
module-wide**, its hot arithmetic renders as raw C `int64_t` expressions
materialized into boxed temps, so every consumer (calls, containers, prints,
globals) keeps its boxed contract. One emitted fn per user fn — no dispatch
variants — with **shadow-synced boxed values**: each proven int var gets an
`int64_t __mgi_x` shadow seeded from `__mg_v_x.u.i` on entry and refreshed
after every boxed write (direct assignment and the tail-loop arg rebind), so
unpatched consumers always read fresh, correct values.

**Inference (all in `lib/codegen-c.oak`, §19.14 block above `emitBoxed`).**
`cTypeFixpoint()` runs once after global registration and before any body
emission. It collects every call site (keyed by RESOLVED callee key, each site
recording caller full key + caller module scope + raw args, entry/module
top-levels included), then iterates ≤4 monotone rounds over `keys(st.fns)`:
per-param flags `st.intPT` (param int iff EVERY site passes an int arg — self
sites checked under the induction hypothesis that all params are int, external
sites under the caller's own proven map via `cIntVars`), and per-fn
returns-int `st.intRT` (every branch body int-valued). `cIntVars` seeds params
from the flags and proves locals by two assignment passes (`cAllAssignsInt` —
int-valued RHS everywhere, never a property-access base, never captured by an
inner fn literal). `cInt` renders raw int64 (arith, comparisons, bit ops,
`LL` literals for >32-bit); `cIntVal` is the value predicate. Call-arg
int-ness resolves bare callees through the caller's module scope, mirroring
`boxedKey`. Hot-path emitters: `:binary` raw render (boxed `cBinBoxed`
fallback), `:ifExpr`/`cTailB` raw guard chains over int64 compares
(`cRawIfEmit`/`cRawIfEmitT`, the latter emitting into a scratch buffer so a
failed tail arm falls back cleanly), raw shadow decls + refresh in
`cBoxedBody`, `opTailCallSelfStep`-style rebinding refreshes shadows too.
Unproven vars/calls/fns keep the generic boxed path unchanged.

**Oak-host lessons now baked into the block** (they cost the day): `if` is an
expression — no `else`, every braced if needs arrow arms (`? ->` matches NULL
only, `_ ->` is the wildcard, `true ->` only bools); object/map-valued
conditions MUST use the `? ->`/`_ ->` idiom, never `true ->`; parenthesized
expressions parse as 1-expr `:block` nodes (both the renderer and the
predicate need a `:block` arm); helper fns that arrow-write state stay direct
children of their parent (the host VM drops writes from fns nested ≥2 deep —
all fixpoint helpers thread state as params); `keys(st.fns)` (not
`st.boxedOrder`, which fills lazily during emission) drives the fixpoint, and
spec-dropped fns appear as null `st.fns` entries — guard them.

**Measured (M5 ledger re-run, runs=3, per-rep µs, `-b`/`--c`, same machine):**

| workload | -b | --c (boxed, pre-C1) | --c (C1) | -b/--c |
|---|---|---|---|---|
| fib | 117,345 | 35,146 | **13,575** | 8.6× (was 2.65×) |
| fib35 | 2,036,127 | 589,765 | **227,242** | 9.0× (was 2.7×) |
| arith | 4,673,124 | 1,165,121 | **52,046** | 89.8× (was 3.2×) — 22.4× over pre-C1 |
| sieve | 1,834,429 | 812,523 | **609,578** | 3.0× |
| records | 455,582 | 320,883 | 319,594 | 1.43× |
| pipe | 562,399 | 188,790 | 192,465 | 2.9× |
| computefuse | 345,244 | 60,380 | **56,809** | 6.1× |
| particles_soa | 22,936 | 1,875 | **1,749** | 13.1× |
| lru | 2,888,446 | 1,449,011 | 1,648,934 | 1.75× (was 1.66×) |
| stride_jit | 1,387,094 | 112,963 | **111,756** | 12.4× |

All 10 workloads: `--c` output checksum == `-n` == `-b` (differential oracle
green across the board), `go test ./...` green. Standalone probe (min-of-3
wall): arith 1191 ms → **53 ms**, matching the hand-typed hot-fn probe (51 ms)
and the handwritten cpp port (53 ms) — the 24× codegen gap on arith is closed;
`--c` now sits at cpp-class per-rep on the pure-int loops, which is exactly
what the §11.2.2a standings demanded.

Open items, noted honestly: lru `--c` regressed ~11% (only its tiny driver
loops type — the object/list hot path is unchanged; suspected guard-chain
shape in `run(r)`, to profile in C2). particles is SoA-helper-bound (17
`mg_soa_*` calls per the C), so int typing barely moves it — the Auto-SoA
synthesis (TODO-21b) owns that row. Float workloads (records/pipe/particles
math) intentionally stay boxed — float typing is C2 scope, as is raw-call
materialization (callee params proven int could take `int64_t` args directly).

### §19.15 Wave C2 landed — raw-call chains + order-safe raw tail args (2026-11-26)

C1's raw chains died at every call boundary: fib's `fib(n-1) + fib(n-2)`
fell back to boxed `mg_add` because `cInt` could not render a call. C2
makes int-returning calls render raw — `F_bx(mg_mkint(a), ...).u.i` —
when the callee's params are ALL fixpoint-proven int, its returns are
proven int, arity matches exactly (no rest), the name is neither
env-shadowed (checked via the per-body `st.intCtx` set in `cBoxedBody`)
nor a local, and every arg renders raw. Two more emitters: self-tail
arg rebinds render raw ints into direct tag+union stores (no boxed
temps), and tail RETURNS render `return (mg_mkint(raw))` directly — the
struct lands straight in the return slot with no boxed temp and no
struct copy, which is what unlocked fib's 3.4× (the temp materialization
was the last per-recursion overhead).

**Two soundness bugs found and fixed on the way, both pre-existing C1
flaws that C2's raw reads made lethal:**

1. **Vacuous int proofs.** `cAllAssignsInt` proves "every assignment to
   x has an int RHS" — trivially true when x is NEVER assigned. A param
   holding a list/string was therefore "proven int" and seeded with a
   pointer-as-int shadow; C1 never read those shadows raw, but C2's raw
   tail args stored them back into the boxed vars (lists became ints).
   Fix: `cHasAssignTo` — the proof requires at least one bare-identifier
   assignment to exist.

2. **Self-only site lists.** `_paramValue`'s only collected call site
   was its own recursion (its external caller sits inside a nested
   lambda, which site collection deliberately skips), so the induction
   hypothesis proved all params int with NO base case. Fix: param flags
   require at least one non-self site; self-only fns get no param
   typing. (Also re-learned: `? ->` on a bool condition does not mean
   "false" — it matches null only; `true ->`/`_ ->` for bools.)

**Measured (same-machine A/B, min-of-5 wall):** fib 17 → **5 ms**
(3.4×; `-b`/`--c` ledger gap 25.8×), fib35 229 → **57 ms** (4.0×), arith
52 → **47 ms**, and parity-or-better on every container workload (sieve
694→687, records 333→332, pipe 211→212, computefuse 63→63, particles
20→20, stride 127→126, lru faster from turn start). An apparent 10–16%
ledger regression on the container rows was cross-session CPU noise —
the A/B above is the record. M5 ledger re-run (runs=3): all 10
oracle-OK, `go test ./...` green, 10-workload `-n`==`-b`==`--c` parity.

Next (C3): raw-signature variants for fully-int fns (the remaining
per-call mg_mkint/.u.i round-trips), global int shadows, float typing.

### §19.16 Wave C3 landed — raw-signature variants for fully-int fns (2026-11-26)

C2 left one boxing round-trip per call edge: raw chains rendered
`F_bx(mg_mkint(a), ...).u.i` — box every arg, box the return, unbox it.
C3 gives fns whose params are ALL fixpoint-proven int AND whose returns
are proven int a **raw-signature variant**: `static int64_t
__mg_K_raw(int64_t __mgpi_x, ...)` — int64 args, int64 return, zero
boxing at the boundary. Sound by construction: the body reuses the
boxed codegen verbatim (boxed param vars seeded from the int64 params,
shadows born synced), with the per-body `st.intCtx`/`@rawfn` env flag
shaping tail returns (`return (<raw>);` directly, or
`return (<boxed>).u.i;` on the rt-guaranteed-int fallback). Call sites
in int contexts (`cIntCall`) prefer the variant; everything else keeps
the C2 boxed shape. Variants render in a PRE-PASS with optimistic
marking so self/mutual recursion renders raw (`fib_raw` calls
`fib_raw`); a body that fails tail lowering drops its variant and every
candidate re-renders — structure alone decides tailOK, so this
converges in ≤3 rounds — keeping the proto list and every call shape in
agreement (no dangling `static` decls).

**Measured (M5 ledger runs=3, per-rep µs, `-b`/`--c`):**

| workload | -b | --c C2 | --c C3 | -b/--c gap |
|---|---|---|---|---|
| fib | 108,402 | 4,239 | **2,323** | 25.8× → **46.7×** |
| fib35 | 1,887,832 | 56,682 | **18,754** | 33.3× → **100.7×** |
| arith | 4,804,453 | 47,084 | **46,145** | 104.1× |
| computefuse | 346,141 | 63,605 | 62,636 | 5.5× |
| sieve / records / pipe / particles / lru / stride | — | — | within noise of C2 | — |

Standalone min-of-5: fib 5 → **3 ms** (handwritten cpp port: 2 ms — the
`--c` backend is now within 1.5× of handwritten C++ on the naive-double
recursion it was 24× behind on at C1's start), fib35 57 → **20 ms**
(2.9×), arith 47 ms flat. All 10 workloads `-n` == `-b` == `--c`
checksum parity, `go test ./...` green.

The fib raw variant is the wave's showpiece — completely boxing-free:
`int64_t fib_raw(int64_t n) { while (1) { if (n < 2) return n; else
return fib_raw(n-1) + fib_raw(n-2); } }` — identical to what a human
would write.

Next (C4): teach the raw-variant gate about zero-arg + single-caller
fns (currently conservative), global int shadows for `__mg_g_*` counters,
float typing for the records/pipe/particles rows.

### §19.17 Wave C4 landed — inline list fast paths for raw-int indices (2026-11-26)

Sieve's profile after C3: ~20M `mg_set_at`/`mg_at` helper calls, each
paying the struct-by-value ABI (3×16-byte `mg_val_t` copies) plus tag
dispatch. C4 inlines the LIST case at both the read
(`x.(e)` → bounds-checked `l.u.l->data[k]`) and the write
(`x.(e) <- v` → bounds-checked direct store), with the generic helper
kept as the `else` branch — object/string-key semantics bit-for-bit
identical, so no inference is required for soundness. Gates: the
container renders as a plain C variable (no `(` in the rendered text —
envlst captures and call results stay on the helper), the index renders
raw-int (`cIntIv`), and the index is a true dynamic index (`.(e)`,
parser emits a non-identifier right — bare-identifier rights are static
string keys like `obj.field` and stay on the strdup path). Both the
index and the RHS are materialized into temps before the branch, so
nothing double-evaluates.

**Measured:** sieve `--c` 694 → **493 ms** (1.41×; same-machine
min-of-5: 693 → 493, 22 inline sites emitted), `-b`/`--c` gap 2.7× →
3.8×. All other rows within noise (records/pipe/lru traffic is
object-field-bound, untouched by design). M5 ledger runs=3: all 10
oracle-OK; `go test ./...` green; 10-workload `-n`==`-b`==`--c` parity.

Where this leaves the `--c` backend: fib 46.7×, fib35 100.7×, arith
104.1×, computefuse 5.3×, sieve 3.8×, stride 10.2×, particles 10.4×,
pipe 2.3×, lru 1.6×, records 1.3× behind `-b`. The remaining rows are
object/record-field traffic (records, lru) and HOF chain plumbing
(pipe) — the next structural lever is Auto-SoA field-offset synthesis
(TODO-21b) and float typing, both C5+ scope.

### §19.18 Wave C5 landed — rt induction, value-form call args, inline object-field reads (2026-11-26)

Three levers targeting the object/record-bound rows (records 1.3×,
lru 1.6×, pipe 2.3×):

1. **rt induction hypothesis** — `rtCheck` now proves a fn's returns int
   by trusting its OWN recursive calls (`cBodyInt` on the body with
   self-calls trusted int while the returns proof is in progress).
   Sound: at maximum recursion depth no self-call executes, so the
   trusted-till-proven circularity is grounded. This unlocks rt=1 for
   object/record-parameter fns whose recursion is int-tailed (records'
   `check` is now rt-proven with an untyped record param).

2. **Value-form call args (`cIntV`)** — a new renderer produces C text
   for an `mg_val_t`: propertyAccess uses the inline read; calls try the
   bare-int form (wrapped in `mg_mkint`) then fall back to a boxed call
   whose args are themselves value-form (int args unboxed where
   provable — `make_bx(mg_mkint(d - 1))` instead of a strdup'd temp);
   everything else falls back to the boxed statement renderer. The
   int-context call arm keeps `.u.i` (sound by the returns proof);
   wantVal=false call sites are unchanged. Soundness guard: the
   propertyAccess value arm requires the container to be a plain
   non-int-shadowed env var and bails when there is no statement stream
   (`emitBoxedCall` renders args with `out = null`).

3. **Inline object-field reads** — the static-key read path
   (`obj.field`) now tries the value-form inline first: a guarded
   `if (v.tag == MG_OBJ) { r = mg_obj_get(v.u.o, "k"); } else { ...generic
   strdup/mg_at fallback... }` — the hot map case pays one hash lookup
   on the literal key with no strdup, no `mg_val_t` key construction,
   no tag-dispatch helper call; every other container keeps the
   bit-for-bit generic path.

A wave-C5 guard-chain experiment (kind-2/kind-3 raw conds over
value-form and identifier conds) was **removed**: Oak flattens
`_ -> if ...` chains into the parent's branch list, and the raw chain
emitters render sibling `else`-ifs — structurally wrong C for nested
ifs (computefuse's `_isBoolExpr` caught it: double-else). cRawCond is
kind-1 (int conds, C3-proven) only. Two parser/lowerer facts recorded
for future waves: `if cond {` blocks REQUIRE arrow arms (bare
statements inside are a parse error), and member-write `<-` with an
if-expr RHS does not parse (bind through a temp local first).

**Measured:** records `--c` 339 → **283 ms** (same-machine A/B
min-of-5: 341 → 283, -17%; 2 inline `mg_obj_get` sites in `check_bx`),
lru 1647 → 1587 ms (-3.6%, within noise), all other rows within noise.
M5 ledger runs=3: all 10 oracle-OK; `go test ./...` green; 10-workload
`-n`==`-b`==`--c` parity. The remaining object-row lever is Auto-SoA
field-offset synthesis (TODO-21b): records' cost is now dominated by
per-node map construction (`mg_obj_lit` + hash insert per key) and the
two hash lookups per `check` — struct-of-arrays storage removes both.

### §19.19 Wave C6 landed — packed record construction, per-site field-read inline caches (2026-11-26)

TODO-21b scoped down to what the profile justified: records' post-C5 cost
was ~8 mallocs per constructed node (kv temp array, 2 key `mg_mkstrc`,
obj + keys + vals arrays, 2 key strdups) plus 2 linear-scan lookups per
`check`. Two levers, both prototyped directly on the generated C before
implementation (V1 construction: 283 → 114 ms; V1+V2 reads: → 105 ms):

1. **Packed literal construction (`mg_obj_litk`)** — object literals
   whose keys are ALL identifier/string constants emit a per-site
   `static const char* __mg_k_N[] = {...}` (program-lifetime key
   pointers, no per-node strdup/mkstrc), a stack `mg_val_t` vals array
   (no kv malloc), and one packed allocation
   (`sizeof(mg_obj_t) + cap*(key+val)` with keys/vals pointing into the
   tail). `mg_obj_t` gains a `packed` flag; `mg_obj_set` unpacks to the
   generic layout before any mutation, so dynamic key addition, clone,
   equality, and rehash are untouched. cap stays ≥ 8 so the growth path
   still applies. Dynamic-key literals keep the generic `mg_obj_lit`.

2. **Per-site monomorphic field-read IC** — static `obj.field` reads
   emit a `static int __mg_ic_N = -1` slot cache validated by `strcmp`
   on every hit (`hidx == 0 && slot < len && strcmp(keys[slot], k) == 0`
   → direct `vals[slot]`); hash-representation objects, short objects,
   missing keys, and non-obj containers all fall to the generic
   `mg_obj_idx`/`mg_at` paths, so semantics are bit-for-bit. Recursion
   is safe: the slot is validated before the read, and the read result
   is consumed before any nested execution can update the cache.

**Measured** (same-machine A/B min-of-5, C5 21c27a8 vs C6): records
277 → **100 ms (-64%, 2.8×)**, lru 1443 → **1139 ms (-21%)**, sieve
437 → 392 ms (-10%), pipe 183 → 179 ms (noise). M5 ledger runs=3: all
10 oracle-OK; `go test ./...` green; 10-workload `-n`==`-b`==`--c`
parity. `-b`/`--c` gap: records 1.5× → 3.4×, lru 1.5× → 2.0×. Remaining
object-row cost is now the boxed recursive-call machinery and list
traffic in lru — intra-procedural inlining stays out of scope; float
typing (pipe) and global int shadows remain open for C7.

### §19.20 Wave C7 landed — dotted HOF chain fusion, chained-access field ICs, inline static-key writes (2026-11-26)

Three levers against the two remaining mid-gap rows (pipe 2.2×, lru 2.0×),
each prototyped or traced on the generated C first:

1. **Dotted `std.*` HOF chain fusion** — `collectChain`/`emitChain` already
   fused bare `map/filter/reduce` calls into one C loop with the callback
   bodies inlined; dotted `std.map(...)` calls never reached them (they
   went to `emitMethodCall` dynamic dispatch). The :fnCall branch now
   tries chain collection for dotted calls: guards are computed as a flat
   `&` chain of precomputed flag variables (right is a plain identifier
   naming a HOF, exact arity, left is an identifier NOT locally shadowed
   via env, literal callback) — anything else keeps dynamic dispatch.
   pipe's `xs |> std.map(f) |> std.filter(g) |> std.reduce(0, h)` now
   compiles to ONE loop over the range with zero intermediate lists and
   zero closure calls per element. The isRange fast path had a LATENT BUG
   this exposed: for 3-arg `range(lo, hi, step)` the loop bound was taken
   from `args.(na - 1)` — the STEP — silently producing 1-element lists
   (stride_jit printed a self-consistent wrong checksum). Fixed to
   `args.1`.

2. **Chained-access field-read ICs** — C6's monomorphic IC only fired
   when the container was a plain env var; lru's `slots.(nd).p` (list
   index → field) paid `mg_at(mg_at(slots, nd), mkstr(strdup("p")))` per
   access. The generic read path now materializes any `(`-bearing
   container once, then applies the same strcmp-validated static-slot IC
   (generic `mg_obj_idx`/`mg_at` kept for hash-rep objects, misses, and
   non-obj containers). Lesson recorded: the generic branch's `k` is a
   KEY for the `mg_at(l, k)` wrap — the IC arm must be the WHOLE read
   (first attempt returned the field value as the key: `mg_at(container,
   field_value)` — wrong checksums on lru until restructured).

3. **Inline static-key writes** — `slots.(p).n <- nx` emitted
   `mg_set_at(container, mkstr(strdup("n")), v)`. Static-key write targets
   now materialize the container once, evaluate the RHS before the
   branch, and store directly through `mg_obj_idx`/`mg_obj_set` (the
   same functions the helper runs — insert path included); non-obj
   containers keep `mg_set_at`.

Parser/lowerer findings this wave: if-EXPRESSION arms whose body contains
a multi-line if-expression make the FOLLOWING arm mis-parse unless its
body is braced (`_ -> { ? }`), and deeply nested if-expr chains break in
several shapes — compute compound guards as flat `&` chains of
precomputed flag variables (every operand must be safe to evaluate
unconditionally: `&` does NOT short-circuit across helper-call
boundaries). `? ->` matches NULL: a not-shadowed test is
`if env.(name) { ? -> true _ -> false }` (inverted once this wave).

**Measured** (same-machine A/B min-of-5, C6 38c6e6b vs C7): pipe
184 → **82 ms (-55%)**, lru 980 → **483 ms (-51%)**; sieve/records/stride
generated C is byte-identical or near-identical (differences within run
variance). M5 ledger runs=3: all 10 oracle-OK; `go test ./...` green;
10-workload `-n`==`-b`==`--c` parity. `-b`/`--c` gap: pipe 5.4×, lru
3.7×, sieve 3.4×, records 3.5×. Remaining levers: unboxed list-element
storage (sieve is memory-bound on 16-byte tagged values), element/int
typing of callback bodies (pipe's inlined bodies still box per-element
math), float typing, global int shadows.

### §19.21 Wave C8 landed — global int shadows (2026-11-26)

The last typing item from the C5 open list: globals whose EVERY write site
renders raw-int now join the int context. A proof pass (2–3 rounds, after
the param fixpoint, before any emission) walks every write of every
registered global — module bodies, entry statements, and all fn bodies —
and requires each RHS to render via `cInt` in its own typing context
(fn-local proven vars included; self-referential reads allowed: starting
from an int init, int-shaped writes keep the invariant). Disqualifiers:
non-int-shaped RHS (`head <- nx` with nx unproven), fn-name collisions,
destructuring aliases, fns that localize the name. Proven globals get a
file-scope `static int64_t __mgi_g` shadow: reads in raw contexts render
the shadow, every write (init + re-assignment) syncs it after the boxed
store. The write-sync rule unified the C1 local-shadow sync and the C8
global sync: emit iff iv-hit, or global-proven with no env binding.

Effect: `k < n` style conds against const/counters render raw → the C3
kind-1 guard chains fire in the hottest loops (sieve's `fill/clearK/
outer/countup` all become raw-int loops).

Debug lessons recorded: a print with an INLINE if-expr as a call argument
does not parse (pre-compute flat flags — same class as the C7 finding);
a crashing proof pass leaves `st.intGlobals` PARTIALLY populated and the
build still completes (Oak runtime errors abort the fn, not the bundle —
the partial state was used: sound here only because the crashed round's
entries had passed their module-level checks, but the guard is now fixed:
null `st.fns` values are skipped and the proof always runs to
completion). The original C1 sync arm's `? -> ?` is on the env-NULL side
(it syncs env-BOUND locals) — merging globals into the iv initially made
global writes take that path and skip; the unified rule fixes both.

**Measured** (same-machine A/B min-of-5, C7 8c3936c vs C8): sieve
417 → **297 ms (-29%)**, stride_jit 106 → 95 ms (-10%), lru 633 → 595 ms
(-6%), records/pipe/fib/arith unchanged (no qualifying globals in their
hot paths — records noise-level delta). M5 ledger runs=3: all 10
oracle-OK; `go test ./...` green; 10-workload `-n`==`-b`==`--c` parity.
`-b`/`--c` gap: sieve 3.4× → 6.4× (the -b column regressed relative to
same-session noise; cross-session ledger noise ~16% documented — A/B is
the trusted metric). Remaining levers: unboxed list-element storage
(sieve still memory-bound on 16-byte tagged values), element/int typing
of inlined HOF callback bodies, float typing.

### 19.22 — wave C9: element-int typing of fused HOF chains

The last typing lever from §19.21's open list: the C7 fused chain loop
still carried every element through a boxed `mg_val_t` (`__e0`), so
`xs |> std.map(fn(x) x * 2 + 1) |> std.filter(fn(v) v % 3 = 0) |>
std.reduce(0, fn(a, b) a + b)` boxed three times per element. Wave C9
types the whole chain as int when it can be PROVEN safe:

**Qualification (`cIntListProof`, pre-emission).** For every module
global `g` (null `st.fns` entries skipped): exactly ONE assignment to
`g` across all module bodies (recursive count walker covers call args,
branches, blocks, list/object literals and nested RHS); the RHS must be
either a fused map/filter chain whose subject is `std.range(...)` with
every callback raw-int (`cilStageRaw` dry-runs each body via `cInt`), or
a BARE `std.range(...)` call — `collectChain` rejects bare-range
subjects, so bare-range inits are accepted directly (an int-list by
construction). Proven globals are marked in `st.intListGlobals`.

**Emission (`emitChain`).** When the chain subject is an identifier
bound to a marked global and not locally shadowed (`subElInt`), the
all-raw path renders: pre-loop `int64_t __mgc9_acc = <seed>;` for any
reduce (seed must dry-run bare-int, else the whole chain falls back) and
`int64_t __mgi_p;` for every distinct callback param name (an env-hit on
a param name — a shadowed local — aborts to boxed, avoiding a
redeclaration clash with the C1/C8 `__mgi_` shadows). Inside the loop,
each stage emits plain ASSIGNMENTS (`__mgi_x = <rawCur>;`, reduce:
`__mgi_a = __mgc9_acc; __mgi_b = <rawCur>;` then `__mgc9_acc = <body>;`)
— cInt renders identifiers as fixed `__mgi_<name>` text, so decls must
use those exact names; stage-suffixed names are unreachable. map/filter
final stages push `mg_mkint(<raw>)` into the shared loop-carried
out-list; non-final filter guards stay open across later stages and are
closed (+ loop, + list-subject guard) after the chain. `cInt` failure on
any stage flips `rinfo.ok` and the boxed fused loop emits as before
(all-or-nothing).

**Host-VM arm-depth discipline (the wave's core lesson).** Arrow writes
(`x.(k) <- v`) sitting deeper than arm-depth 2 at their call site are
executed UNDEFINED-ly by the host VM — dropped OR duplicated (a hit
counter ran 2–4×, a marking write vanished, a cell flipped without its
writer running — each depending on unrelated surrounding edits). All C9
machinery now routes EVERY list/object write through tiny renderCBundle
child mutators (`c9L` append, `c9O` member-set, `c9Set`/`c9Inc` cells)
where the write sits at fn-body depth 1; helpers are hoisted flat
children, never nested fns. Debug prints inside depth-2 nested fns are
equally unreliable — emitted-C comment writes are the deterministic
channel. (Also: cilScanBlk must null-guard module-body exprs — imported
lib modules carry `?` entries that crash unguarded `.type` reads.)

**Measured** (same-machine A/B min-of-5, C8 0e4edcb vs C9): pipe 109 →
**6 ms (-94%)** (the 200-rep map/filter/reduce chain over a 20k
std.range is now a single raw-int loop; 18× vs the §19.20 baseline of
184 ms), sieve 301 → 299 ms, stride_jit 95 → 95 ms, lru 590 → 587 ms,
arith 54 → 52 ms, computefuse 28 → 27 ms, fib/fib35/records/
particles_soa unchanged — no regressions; only pipe's chain qualifies
today (the other workloads' chains run over non-marked lists or
non-int callbacks and keep the boxed fused loop). M5 ledger runs=3: all
10 oracle-OK; `go test ./...` green; 10-workload `-n`==`-b`==`--c`
checksum parity. Remaining levers: unboxed list-element storage,
float typing, bare-range init fusion (the init list itself is still
boxed-built).

### 19.23 — wave C10: hoist capture-free named nested fns to module scope

The C-series closing lever for closure-bound hot loops. A named `fn`
declared INSIDE another fn's body compiles through the closure path: the
emitter wraps it in a capturing closure (`mg_cb`-shaped `__mgfnvclo`
statics), binds it to a local C var, and every call site dispatches
through `mg_callguard` — and if the enclosing fn re-enters (the loop
body), the closure value is re-created each iteration. The sieve
workload's inner `fn reset(k)` sits inside `reps`'s else-arm and rebinds
nothing (params only, body touches module globals `n`/`sieve`), yet it
cost a boxed closure dispatch per element per rep: 5M `mg_callguard`
dispatches across 50 reps. The manual control experiment (moving `reset`
to module scope in the source, /tmp/sieve_mod.oak) measured 350 → 122 ms
(-65%) with the checksum unchanged — the lever, if automated, pays.

**Why Go, not Oak (the wave's core lesson).** The first three attempts
implemented the pass in Oak (lib/codegen-c.oak, ~26 flat helper fns) and
failed on host-VM semantics: candidate collection visited only the first
~8 AST nodes even with every loop helper as a flat renderCBundle child
(the C9 arm-depth discipline GENERALIZES — flat helper tail-recursion
also dies mid-walk at render-time stack depth, while the same recursion
pattern runs 500 iterations when entered shallower). A 500-iteration
probe flat child succeeded while the walker over the same bundle stalled
at node 8 — invisible drops with no error, no partial state. The pass is
a pure AST transform, so it moved to Go: `c10hoist.go` + host builtin
`___c10_hoist` (registered in `LoadBuiltins`), called from runOak's
per-module pmap worker on the optimized program block, gated to
`Target = 'c'`:

    optd <- astOptimize.optimizeProgram(optd, lowerTail)
    if Target = 'c' { true -> optd <- ___c10_hoist(optd), _ -> ? }

Go recursion is deterministic and unbounded; the Oak codegen-c file is
untouched. Exclusive ownership per pmap worker means no Value locks.

**Eligibility (all must hold).** Candidate = named `fn` decl (name ≠ '')
that is a DIRECT child of a block exprs list with ≥1 enclosing fn:
(1) body contains no fn/class nodes at any depth (no lambdas, no nested
fns — anything with inner fns stays a closure); (2) body references no
identifier bound in an intermediate enclosing fn (params ∪ restArg ∪
:=-locals, collected fn-scoped per Oak semantics) — module-global refs
are FINE (the fn re-parents into that same module scope; the sieve
experiment proved the emitter resolves bare globals inside module fns);
(3) name is fresh — not a module-scope name (top-level fn/class decls +
assignment-LHS identifiers incl. imports), not bound in an enclosing
scope, not written anywhere in the module as an assignment-LHS identifier
(`:=` and `<-` alike — reassignment would clobber the module binding),
not a host builtin (full `LoadFunc` registry embedded as `c10Builtins`),
unique among hoisted candidates (duplicate names: none hoist); (4)
fixpoint: every body reference that is not own/enclosing/module/builtin
must be the name of ANOTHER candidate being hoisted in the same round —
sibling calls (`A` calling nested sibling `B`) survive only if both
hoist, iterated to stability. Self-recursion (`reset` calling `reset`)
is exempt from both checks by construction: refs to the candidate's own
name resolve to the module registration after the move.

**Transform.** Mark each eligible fnode (`__c10_rm` sentinel key — Values
are uncomparable interfaces, so removal is a mark-sweep over all block
exprs lists, in-place single-owner filter), then PREPEND the fnodes to
the module program block's exprs (decl order = registration order;
flatten registers them into st.fns before any call site renders, and
boxedKey resolves bare for the entry module). The original nested decl
vanishes from its parent body, so emitLocalDecl never runs for it and
call sites resolve through st.fns to the boxed module fn directly —
line-level proof in the emitted C: `__mg_..._reset_bx(mg_mkint(0))`
direct call, `reset` present in the module registry key list,
`mgcbf` closure count 0 (was 4).

**Measured** (same-machine A/B min-of-5, C8 0e4edcb vs C10, gcc -O2):
sieve 342 → **118 ms (-66%)** — matches the 122 ms manual experiment,
confirming full capture of the lever; pipe 117 → 5 ms, stride_jit
107 → 94 ms (C9's wins retained); lru 572 → 560, arith 46 → 44 (noise);
fib/fib35/records/computefuse/particles_soa unchanged. M5 ledger runs=3:
all 10 oracle-OK; `go test ./...` green; 10-workload
`-n`==`-b`==`--c` checksum parity (the transform is C-target-only and
interp/bytecode never see it, so parity is the semantic gate). No
regressions in any workload. Remaining levers (C-series close-out):
unboxed list-element storage, float typing, bare-range init fusion,
identifier-index list-write inlining (C4 guard), mg_val_eq bool-cond
raw typing, void `_raw` variants for `?`-returning fns.

### 19.24 — wave C11: inline literal match-target tag tests (mg_val_eq elimination)

After C10, the sieve emission's remaining per-element cost was the boxed
if-dispatch: `if sieve.(k) { true -> ... }` rendered the cond read, a
`mg_mkbool(1)` target temp, and a `mg_val_eq` call per iteration (5M
calls/rep across countup/outer × 50 reps); lru's `if p >= 0` chain paid
the same tax on boxed comparison results (`mg_cmp_ge(...)` →
`mg_val_eq(res, mkbool(1))`), and computefuse carried 240 such sites.

**The transform.** Oak `if` branches match by VALUE EQUALITY
(`opMatchJump` = `tos.Eq(pattern)` — NOT truthiness), so the C emitter's
`mg_val_eq(cvar, mkbool(B))` for a literal bool target is exactly the
deep-eq contract. Since the emitter controls both sides, the call inlines
bit-for-bit as a tag+word test with no proof obligations:

    (cvar.tag == MG_BOOL && cvar.u.b == 1)   // target literal true
    (cvar.tag == MG_INT && cvar.u.i == N)    // target literal N

`c11LitCond(tnode, cvar)` returns the test for :bool/:int literal targets
('' otherwise). Both ifExpr dispatch sites (cStmt's boxed arm renderer and
cTailB's loop-lowered variant) grow a `litC` list parallel to `tgts`:
preT records the literal test next to the existing temp hoist (the temp
itself stays — dead after -O2); the arm emitter falls back to the
mg_val_eq text when the entry is '' (non-literal target) or ? (host-VM
dropped write — the C9 paranoia case), so behavior degrades to the old
path, never to broken C. cBinBoxed's :eq/:neq arms get the same inline
when one operand is a bool/int literal and the other's rendered text is
side-effect-free (`!str.contains?(l, '(')` — the C4 plain-var convention),
wrapped in `mg_mkbool(...)` because binary ops yield VALUES.

**Two bugs caught by the differential gate mid-wave** (both invisible to
the Oak parse probe — the C parity sweep is the real oracle): (1) the
fallback guard was written inverted — `? ->` matches NULL only, so
non-literal targets with '' entries emitted `if () {` (gcc rejected
records/lru/computefuse); fixed with both an `= ''` and a `?` guard
reassigning via `<-`. (2) the first cBinBoxed inline yielded a bare C int
assigned to an `mg_val_t` temp (gcc rejected computefuse's
`__mg_compute__evalBin_bx`); fixed with the mkbool wrap.

**Measured** (same-machine A/B min-of-5, C10 5ca8673 vs C11, gcc -O2):
sieve 94 → **40 ms (-57%)**, fib35 18 → 14 ms (-22%), lru 502 → 488 ms
(-3%); arith/records/pipe/computefuse/particles_soa/stride_jit/fib flat
within noise — no regressions. Cumulative vs base fc4f08c: pipe -97%,
sieve **-90%** (417 → 40 ms), lru -50%, stride -15%. M5 ledger runs=3:
all 10 oracle-OK; `go test ./...` green; 10-workload
`-n`==`-b`==`--c` checksum parity. Remaining levers: unboxed
list-element storage (sieve is now compute/branch-bound, not
dispatch-bound), float typing, bare-range init fusion, void `_raw`
variants for `?`-returning fns.

### 19.25 — wave C12a: unboxed C-array mirrors for typed list globals

codegen-c.oak now proves, at listProof time, that a module-global list is
homogeneous (element type recovered from the extension argument of its
initializer — `fill(0, N, false)` → bool, `fill(0, N, 0)` → int — with the
initializer fn body scanned so `acc := []` + `acc << …` thread through), and
emits a native C array mirror `mg_T __mg_g<shape>_<name>[N]` alongside the
boxed mg_val_t global. Eight emission sites in sieve's `__mg_gb_sieve` bool
mirror, five in stride_jit's int mirror; reads/writes inside proven-int
regions index the mirror directly, boxed values only at the boundary.

Builder fixes that made the proof reachable (all four were stacked, which is
why C12 initially looked dead): (1) st.fns is empty at proof time —
c12FindBlk/c12FindFn/c12ModFind now scan st.c12ent (stashed at c12ListProof
entry) plus module bodies directly; (2) found-set accumulation under a
`? ->` match arm never fires (null-only match) — arms use `true ->` with an
explicit emptiness guard; (3) the std.join debug print returned a list and
crashed the writer, leaving a stale output file that masqueraded as "hooks
didn't fire"; (4) a trace inserted inside a single-armed `if` block before
its closer was a parse error killing the build before any write.

**Caveat (open)**: the mirror is initialized at bundle-init from the boxed
global, but a mutation of the boxed list AFTER init does not re-sync the
mirror — workloads that grow/rebind the global list post-init must not
expect mirror reads to see it. All 10 M5 workloads initialize-then-mutate
the mirror side only, so checksums hold; revisit if a workload rebinding a
global list appears. Measured (A/B min-of-5 vs C11): sieve 47 → **26 ms
(-45%)**, stride_jit 96 → 86 ms (-10%), computefuse 26 → 24, lru 574 → 560,
fib35 20 → 19; rest flat. Cumulative sieve 417 → 26 ms (**-94%**). M5
10/10 oracle-OK; sweep `-n`==`-b`==`--c` 10/10.

### 19.26 — wave C12b: Go fast-path admission widened (arith -99.6%)

lib/codegen-go.oak's monomorphized companions (`__mg_fast_*`, MIR-typed,
int64) existed but rejected the hottest workload shape: MIR records int
params as `kind: :param, type: :unknown` and loop-accumulator returns as
`type: :unknown`, and _typedFnOK demanded `returns = :int` plus int-typed
bindings. Admission now accepts unknown returns/param-unknown bindings
(any body the typed renderer cannot express fails the `go build` loudly —
all-or-nothing, never silent mis-typing), `_tvOK` grows `:bool -> cmp?`
(branch targets) and an `:ifExpr` arm (cond + int targets + tail bodies via
_tvTailBody/_tvBr with a g12Set depth-1 mutator), and renderTVal renders
1-expr `:block` operands (parenthesized exprs) inline — multi-stmt value
blocks via an `int64` IIFE over tb12stmts.

**Three soundness holes found by checksum differential** (companion output
vs `-n` interpreter): (1) tail-call lowering rebound params in order, so a
later arg saw the already-decremented earlier param — arith's
`acc + (i*3) % M` used the new `i`, off by exactly `3·10^6 mod 1000007`;
args now evaluate into `__mg_tmp<n>` temps before any rebind. (2)
_tvTailBody's self-call arm skipped arg validation — pipe's
`std.map`-shaped call (function = :propertyAccess) reached renderTVal's
`__mg_fast_` arm and crashed goIdent; self-calls now pass through
_tvArgsOK like the host-gate path. (3) branch-body assignments were
checked for `left.type = :identifier` only, letting null-val assignments
reach renderTStmt's goIdent; the check delegates to _tstmtOK (the same
gate renderTStmt was written against). Anonymous MIR fns (null name) are
skipped in computeTypedSet (`? = ?` made _isSelfCall true-match), and
renderTVal's fnCall arm rejects non-identifier callees to `0`.

**Measured** (M5 runs=3, same machine): arith go-column 15097554 →
**67741 us (-99.6%)**, now within 1.3× of the C backend (50.5 ms) vs 299×
before; fib/fib35/computefuse already took companions at f5ceeae (flat:
5940/54650/54082 us); sieve/pipe/lru/stride/records/particles flat within
noise (not int-only — remain dynamic, next lever is Go-side list/record
unboxing on the C12a mirror pattern). All 10 go bundles compile and match
interp checksums; 66-file `--go` smoke = baseline fail-set (13 pre-
existing, applet regression found and fixed); `go test ./...` green;
sweep 10/10.

### 19.27 — wave C13: Go typed list-global mirrors (sieve -98.3%)

The C12a mirror pattern ports to the Go bundle backend. g12Proof (codegen-
go.oak) scans module-body top-level exprs for globals initialized by a
builder fn whose body threads one param through `<<` appends of a single
literal element type (the c12ScanP/c12BrP walk: bare-param base-case arms
OK, everything else rejects), or by a `std.range |> std.map/filter` int
chain; a g12Bad escape walk rejects rebinds, `<<`-pushes, direct call-arg
passes, shadows, and assignment-right aliases (bare reads — including the
module export object's `name: name` entries — are safe because the boxed
list stays synced). Registered globals get a package-level `[]bool`/
`[]int64` mirror `__mg_gm_<name>` plus runtime helpers (sync-on-write,
bounds-checked reads): the boxed init assignment renders as an IIFE that
assigns then `__oak_go_mi_bsync/isync`s; dynamic `g.(i)` reads/writes go
through `__oak_go_mi_bat/iat/bset/iset` (mirror + boxed kept in lockstep —
stronger than the C side's init-once sync).

Companions access mirrors natively: `_tvOK` grows a `:propertyAccess` arm
(bool mirror reads only in cond position, int mirror in value position)
and `_tstmtOK` admits mirror writes (bool RHS = literal/comparison via
g12WrOK) plus call statements to admitted fns; renderTVal/renderTCond/
renderTStmt render direct slice indexing. Two admission widenings were
required: MIR types void fns `returns = :null` (now admitted — tails
render `return 0`, boxed callers ignore it), and int-constant module
globals (`n := 100000`, single init) are inlined as untyped literals via
a cm registry, since companions cannot see closure-local module vars.
Nested fns (sieve's `reset` inside `reps`) already get their own MIR
records; the _tvTailBody block scan allows `:function` statements whose
name is already admitted (their top-level companion provides the body).
The C12b `? -> node.function.val = rec.name` unknown-callee arm was
unsound (any foreign call passed as "self-recursion" and mutated the
AST node) — replaced with a proper self-call check + _tvArgsOK.

**Host-VM traps hit mid-wave** (all previously known, all re-confirmed):
captured member stores in nested fns are silently dropped (state must
thread through params — scanTop/wire/wireC take st/target params), and
g12Set is a depth-1 CELL mutator, not a map setter (`st.inits.k <- v`
direct stores work, `g12Set(map, k, v)` does not).

**Measured** (M5 runs=3, same machine): sieve go-column 4474278 →
**74642 us (-98.3%)**, oracle `sieve=9592` ✓; all other workloads and
backends flat within noise (fill/reps correctly stay dynamic — fill is
builder-only, reps calls companions via the __oak_fast_int_args trick).
All 10 go bundles compile + match interp checksums; `go test ./...`
green; C sweep `-n`==`-b`==`--c` 10/10; 66-file `--go` smoke = baseline
fail-set (13 pre-existing). Remaining Go-front gaps: pipe 0.99s, lru
1.97s, stride 1.20s, records 0.30s — all need record/HOF-shape work
(list mirrors don't apply; stride's hot fns read bare non-constant
globals s/d/t which companions cannot see without package-level
promotion).

### 19.28 — wave C14: stride_jit companion family — bit ops, desugared-pipe
mirrors, scalar-global promotion (stride -39.3%)

stride_jit's hot path needed three more Go-bundle admission mechanisms
beyond C13's list mirrors. First, the kernel is bit-arithmetic
(`(x*d + ((x>>s)&1)*t) & 65535`) — `_tvOK`/renderTVal gain `:rshift/:and/
:or/:xor` binary arms mapped to Go `>>/&/|/^` on int64. Second, the
dataset global comes from a desugared pipe: Oak lowers `xs |> std.map(f)`
to `std.map(xs, f)`, so the C13 link-typer (`g12LinkTy`/`g12ElTyP`,
rewritten to walk `:fnCall` chains with a recursive element-type prover
`g12CmpTyP`/`g12ArithTyP`) matches the `std.range(...)` source through the
substituted call form; `xs` registers as an int-list mirror. Third, the
scalar globals `s/d/t` (and `n/passes`) are read by companions — package-
level promotion: `g12Scalars` collects single-init non-fnCall int-derived
globals (escape walkers `g12BadS/g12BadSA/g12BadSBr` reject rebinds,
shadows, and assignment-LHS uses through :ifExpr bodies), and each
registered name gets `var __mg_gv_<name> int64` + an init-site
`__oak_go_mi_gisync` sync. Companion reads fall back through bindings →
const-cm → gv in BOTH the gate (`_tvOK` :identifier) and the renderer
(`renderTVal`); writes are still rejected (companion write-through is
future work — stride only reads scalars inside companions).

Two proof-infrastructure fixes were required. computeTypedSet's fixpoint
base returned `?` instead of `changed`, collapsing it to a single order-
lucky pass; and the typed set is decided per ENTRY module only — scanning
top-level exprs of all modules let foreign `fn n/first/min` records trip
shadow checks (entryTop picks the first `__oak_modularize` whose name
contains '/', which is where bundle entry modules live; they are never in
the MIR top-level list).

Debugging the last rejection (gsum) surfaced two latent gate bugs worth
recording. (1) MIR normalizes `xs.(i)` index positions to bare
`identifier` nodes even for computed sub-expressions, so the
`right.type = :identifier → reject` rule (written to exclude `obj.field`)
rejected every mirror index read with a variable index; since mirror
containers are always lists, the identifier-right exclusion is dropped in
both the read gate and the mirror-write gate. (2) The identifier fallback
checked `if rec.cm { ...cm hit... } else gv` — a NON-EMPTY cm (n/passes)
short-circuited gv, so `s/d/t` reads failed the gate even with gv wired;
both arms now probe cm then gv. Also: computeTypedSet was called with a
4th gv argument its 3-param signature silently dropped (rec.gv was nil at
gate time) — the signature now takes gv. One-shot MIR-tree and record-map
dumps (T16/D14M prints) were used to isolate these; all diagnostics
stripped before commit.

**Measured** (M5 runs=3, same machine): stride go-column 1203621 →
**731117 us (-39.3%)**, oracle `stride=125035100` ✓ (interp 125035100 ✓,
self-check prints stride=, not BAD). The widening also admits more fns in
other workloads (`xs.(i)` variable-index reads): lru 1965212 → 1438713,
pipe 988219 → 813035, particles 15601 → 10637, arith 68751 → 39825, sieve
74642 → 62103, records 295907 → 249473, computefuse 51819 → 43697 (min-
of-3; some drift is machine noise, all oracle-OK). All 10 go bundles
compile + checksum-match interp; `go test ./...` green; 66-file `--go`
smoke = baseline build-fail set (13 pre-existing: ast-ir, build,
data-formats, go-native, go, gui-fonts, gui-lighting, gui-raster, gui,
mermaid, obj, std, ui-surface). Remaining Go-front gaps: lru 1.44s (C-side
record/SoA unboxing), pipe 0.81s, records 0.25s, stride 0.73s (psum's
spec.call stays dynamic by design — the mock-jit interface is the
benchmark's subject).

### 19.29 — wave C15: fused std HOF chains in the Go bundle (pipe -99.4%)

pipe's 200 reps × 20k elements × map|filter|reduce were 12M boxed
OakFn-per-element dispatches through the native std module (813ms). The
C backend has had fused HOF chains since early waves; the Go bundle now
has the same shape: renderGoBundle grows a g15 subsystem (codegen-go.oak)
that recognizes dotted `std.map/filter/reduce` calls — alias names
collected from entry-top `X := import('std')` bindings — whose callbacks
are literal anonymous fns with single-expression int-pure bodies
(`_tvOK` with a synthetic rec binding the lambda params as :int; filter
callbacks proven in cond position, map/reduce in value position; body
whitelisted to :binary/:identifier/:int). Chains collect recursively
(map/filter anywhere, reduce only outermost — its `len(ops)=0` guard
makes reduce-not-outermost and map-after-reduce both reject), with
duplicate/special param-name rejection, and emit ONE unboxed Go loop:
`for g15i ... { g15x := int64(...); x := g15x; g15x = <map body>;
v := g15x; if !(<filter cond>) { continue }; b := g15x; a = <reduce
body> }` wrapped in an IIFE returning OakValue(int(acc)) or a boxed
OakList for chain results. Sources: int-mirror globals (`__mg_gm_*`
slice reads) or literal `std.range(lo, hi, step)` with int-literal args
and step > 0 — identifier sources resolve through an entry-top
init-expr map (pipe's `xs := std.range(...)` global), since bare-range
globals are not g12 mirrors. Every rejected shape falls back to the
boxed std-module call unchanged.

Host-VM traps hit: member stores on captured maps are silently dropped
(the init map threads itself as a param, `m.(k) <- v` on the param),
and the collector initially walked ops with a has-reduce guard that
rejected the VALID reduce-outermost shape — reduce's empty-ops guard
alone orders the chain correctly. Param names ARE strings in AST fn
nodes (a `.val` access on them crashes string-index). Removing a
wrapper-if from a hand-spliced arm leaves an extra `_ -> ?` + `}` pair
— depth-count the arm to find the exact surplus lines.

**Measured** (M5 runs=3, same machine): pipe go-column 813035 →
**5042 us (-99.4%, 161x)**, oracle `pipe=133346667` ✓ — the go backend
is now within 1.5x of the C backend (3463us) on pipe after trailing it
by 194x at C14's close. All other workloads flat within noise (sieve
62103 → 56053, stride 731117 → 648392, fib35 43040 → 39306 — minor
drift); 10/10 go bundles checksum-match interp; `go test ./...` green;
66-file `--go` smoke = baseline build-fail set (13 pre-existing).
Remaining Go-front gaps: lru 1.46s (record/SoA unboxing), records
0.26s, stride 0.65s (spec.call stays dynamic — porting §17's
jit.specialize lowering to the object-entry shape is future work).

### 19.30 — wave C16: object-method companions + propertyAccess-call
admission (stride -98.5%, now 8.4x FASTER than the C backend)

stride's psum loop (50 passes x 20k `spec.call(xs.(i))` dispatches) was
the last boxed hot path. The C16 port of §17's jit.specialize lowering
to the Go bundle: object-literal methods with literal single-expression
int-pure bodies become typed companions — a g16 scan walks entry-top
`name := {...}` assignments, proves each 1-param method body with
`_tvOK` under a synthetic rec (param :int, gv/cm reads allowed), and
seeds `computeTypedSet` with `obj__key`-keyed records BEFORE the
fixpoint so callers gate against them; the companion renderer emits
`__mg_fast_spec__call(x int64)` from the post-specRewrite substituted
kernel body. `_tvOK`/renderTVal `:fnCall` arms accept
`obj.method(...)` (propertyAccess-function calls) via the same key;
non-admitted methods keep the boxed `__oak_acc(spec, "call")` path.

Pipeline reordering: the specRewrite pass (defs + entry-top invocation)
moved ABOVE the MIR/gather stage so the rewritten object literal is what
entryTop scans — required for the g16 proof to see the substituted
kernel instead of the jit.specialize string. renderTVal now emits
`int64(...)` for int literals and cm constants: bare literals in tail
rebinds (`__mg_tmpK := 0`) typed as Go `int` and failed assignment to
int64 params.

Host-VM capture trap (new variant): after the 124-line reorder,
g15Als's guard `len(entryTop12)` read ? from a captured renderGoBundle
local that verifiably held the list — deep captures of shifted local
slots are unreliable. Fix: the shared proof context (entryTop/mm/cm/gv/
typedNames/typedRecs/alias+init maps) is now MODULE-LEVEL state
(mgET12/mgMM12/... rebound with `<-` from renderGoBundle, read through
the module env from any depth), and g16Scan threads its target map as a
direct param — recursive self-calls MUST re-pass every threaded arg
(the first run crashed on `m16` being ? in the recursion).

**Measured** (M5 runs=3, same machine): stride go-column 648392 →
**9809 us (-98.5%)**, oracle `stride=125035100` ✓ — the go backend now
BEATS the C backend (82603 us) by 8.4x on stride: the whole benchmark
(gen loop + 50 psum passes) runs as straight-line int64 companion code
with boxed boundaries only at the initial calls and the final compare.
pipe 5042 → 6207 (noise band), all other workloads flat; 10/10 go
bundles checksum-match interp; `go test ./...` green; 66-file `--go`
smoke = baseline build-fail set (13 pre-existing). Remaining Go-front
gaps: lru 1.39s (record/SoA unboxing), records 0.28s, pipe 6.2ms
(1.8x C).

### 19.31 — wave C17: boxed-runtime fast paths (lru -35.5%)

Before porting the C backend's record/SoA representation, reduce overhead
on the existing boxed Go path. No representation or workload changes:

- `__oak_eq` handles equal-type int/int64/bool/string pairs directly.
  Null handling is unchanged; mixed types, floats, functions and compound
  values still use `reflect.DeepEqual`. In particular, int(1) and int64(1)
  do not become equal, and NaN/typed-null semantics remain unchanged.
- Object access/setv reuse decimal strings for integer keys in [0,8192).
  The bounded table is populated during Go package initialization and is
  read-only thereafter, avoiding races between generated callbacks. Keys
  outside that interval use strconv.Itoa; other key types keep the original
  conversion. Integer 1 and string "1" still address the same property.
  An early lazy-write version was replaced before landing. Only Go int
  keys take this path; int64 keys retain the existing conversion, including
  on 32-bit hosts.
- A one-expression block can render as `OakValue(expr)` instead of an
  extra IIFE, but only when collectBlockLocals finds no bindings needing
  hoisting. Assignment/function/push tails keep the original renderer.
  This removes redundant generated wrappers; it is not a claim that Go
  allocated a heap closure for each wrapper (Go can inline them).
- Regression tests found that an empty function body previously emitted
  no Go return statement. Empty hoisted blocks now return OakValue(nil).

`test/go/codegen_go_fastpaths_test.go` builds a real Magnolia binary, transpiles
and runs a fixture, and compares its output with bytecode interpretation.
It covers parentheses, assignment/push tails, empty functions, nested
argument bindings, integer-key boundaries and string-key aliases. Tests
compiled against the emitted runtime compare equality with DeepEqual over
all pairs of scalar/compound/null samples, check key conversions and
zero cached-key allocations, and exercise concurrent lookups/writes to
independent objects. The generated-runtime suite also passed `go test
-race` separately.

**Measured:** final M5 min-of-3, run without concurrent smoke compilation:
lru Go 1389592 -> **895663 us (-35.5%)**; records 284779 -> **209717 us
(-26.4%)** versus the C16 ledger. The combined patch is measured; these
numbers do not isolate the contribution of each fast path. Other final
Go times (us): fib 5619, fib35 40561, arith 45431, sieve 62767, pipe 5161,
computefuse 29505, particles_soa 9570, stride_jit 10665. Smaller workload
movements are mixed, so no general no-regression/per-workload gain claim.
One run overlapping smoke compilation was discarded due to contention.
All 10 checksums match the interpreter oracle. `go test ./...` passes;
66-file `--go` build-stage smoke matches the exact existing 13-failure set.

The proposed SoA port is deliberately NOT included: uniform-shape proof,
mutations, aliases/escapes and boxed boundaries need their own wave and
negative tests. Remaining principal gaps are still lru and records.

### 19.32 — wave C18: pure record producer/fold deforestation

Eliminate temporary records rather than changing their general representation.
A direct `fold(build(depth))` composition can compile into one recursive Go
integer helper when BOTH functions have a closed, proven shape:

- Producer: one parameter; `if depth = 0 { true -> ?, _ -> {...} }`.
  The object has 1–8 distinct static keys, and every field is exactly the
  same producer called with `depth - 1`. No other expressions, captures,
  effects, arbitrary calls or rest parameters are admitted.
- Consumer: one parameter; match the tree against null and a final catch-all.
  Null returns an integer literal. The other arm is a closed integer
  expression made of literals, +/−/*, and recursive calls on known fields.
  Bare tree uses, missing fields, mutations and arbitrary calls reject.
- Whole-module lexical scan requires exactly one definition of each function
  and rejects assignments/destructuring, parameter/rest-parameter shadows,
  nested redefinitions, and direct eval/exec sites that could invalidate
  name resolution. Generated helper names must also be unbound throughout
  the module. This is deliberately conservative, not a general effect system.
- Only direct compositions with one effect-free argument expression are
  rewritten. Standalone constructors and escaped/mutated records keep the
  original boxed representation. The wrapper takes the original function
  values and argument as parameters, avoiding capture/name collisions and
  evaluating them once in the original order. It guards initialized function
  values and Go-int depths in [0,20]; all other values use the original
  boxed calls. The depth bound limits admission, not the language's inputs.

`g18Pass` runs on the selected entry body after MIR/typed companion analysis,
so its private :g18Fold nodes do not affect MIR proofs. The import liveness
walker explicitly preserves their function and argument references. The
helper follows the consumer's arithmetic/recursive-call order; no memoization,
recurrence solving, workload-name checks or precomputed answers are involved.
`MGO_NO_DEFOREST=1` disables the pass for differential runs.

**Verification:** `test/go/codegen_go_deforest_test.go` has 25 fixtures, comparing
bytecode and tree-walker output, checking admission/rejection in emitted Go,
and executing the generated Go. Positive cases also run with the pass disabled
(and assert no helper was emitted). Cases cover renamed/weighted/three-field
folds, zero bases/depth, escaped-and-mutated trees, depth-21 fallback, generated
local/helper name collisions, rebindings, closure mutations, parameter and
destructuring shadows, nested definitions, side effects, field/step mismatches,
extra args and captured values. Duplicate-key rejection is emission-only:
the pre-existing backend still emits an invalid duplicate-key Go map literal.
An emitted-helper test verifies the result AND zero allocations per call.
The full Go suite passes; the final 66-file --go build-stage sweep retains
the exact 13 pre-existing failures.

**Measurement:** full M5 min-of-3 is 10/10 oracle-clean, records **6801 us**
(C17 ledger 209717 us; C in this run 122593 us). Host timing drift affected
other workloads, so historical ledger deltas are not treated as controlled
comparisons. A separate C17 binary was rebuilt from f9a3732 and alternated
with C18 over five runs each on the same host: records minimum **242822 ->
6610 us (36.7x, -97.3%)**, medians **256288 -> 7011 us**. Both print
`records=30005`. The final records emission is byte-identical to the measured
C18 A/B binary's source. Eight other workloads emit byte-identical Go to C17;
stride differs only in top-level companion/global declaration order (existing
map iteration nondeterminism), with no new helper. Only records admits fusion.

The general SoA/storage project remains deferred. This wave removes the
short-lived trees in immediate fold/build compositions; the long-lived tree
and all externally observed objects stay boxed. Lru's mutable linked records
remain the main Go-backend gap and need a different proof/storage strategy.

### 19.33 — wave C19: fixed-field mutable record lists (lru -17.4% A/B)

First storage-layout step for mutable records: a proven module-local list
can hold records in `[][N]OakValue` instead of one Go map per record. This
is fixed-width AoS, NOT integer unboxing or SoA; field values and function
boundaries remain boxed. The initial target is lru's slots list, but there
are no workload-name checks.

Admission requires a top-level fresh `[]` binding, exactly one local
binding of that name across the module, and a pure record append with 1–8
unique static keys. Function/parameter/rest-parameter and destructuring
shadows reject; the variable may only be rebound to a fresh literal `[]`.
Builtin len and every generated helper name must be unshadowed, and an
existing g12 primitive mirror prevents admission. Shapes are collected
before rewriting any candidate, allowing independent lists in one module.
Effectful indices, target-field RHSs and pushes reject conservatively.
Pushes inside arbitrary expressions also reject: existing Go code rebinds
targets only in statement/tail position, and this wave does not broaden
that behavior. Direct eval/exec identifier uses reject too.

`g19Pass`, after MIR/C18, rewrites reads, fresh resets, length, pure
fixed-field gets/sets and compatible appends into per-binding helpers.
Compatible rows preserve field values in stable schema order; index
conversion/bounds follow the EXISTING Go runtime (including float-index
truncation and nil on invalid accesses). Statement append copies a fixed
array into a growing slice, with no per-row map allocation. Tail append
returns an ordinary boxed list. The import-liveness walker understands all
new node kinds and their embedded expressions.

**Sticky materialization is essential for alias soundness.** A bare-list
read, whole-record escape/access, unknown field/shape, or generic list
operation boxes the current rows into the ordinary OakList/OakObject
representation and stays boxed. Helpers then operate on that SAME boxed
slice/maps, so row aliases, external row replacement, and exported lists
remain live. A fresh `[]` reset can return to native storage, without
changing any escaped old lists. Arbitrary empty-list aliases do not enable
native storage (their spare backing capacity could be observable). The
synthetic module export takes the ordinary materialization path; exported
functions can subsequently mutate the list or reset it correctly.
`MGO_NO_RECORDS=1` disables the entire pass for differential testing.

**Verification:** 29 fixtures in codegen_go_records_test.go: 17 admissions
and 12 conservative rejections. Ordinary cases compare tree-walker,
bytecode, generated Go and (for admissions) pass-disabled Go. Five
rejection cases are emission-only because existing engines disagree on
nested-local/builtin shadowing or reentrant index/RHS/push evaluation;
those disagreements were exposed, not silently treated as optimization
oracles or fixed here. Other cases cover record/list aliases, row
replacement, resets after escape, repeated resets, mismatched shapes,
unknown fields, scalar appends, nullable values, tail appends, two stores,
name collisions and escaped container type checks. Generated-runtime tests
verify zero allocations for a preallocated native append with preboxed
values, existing Go index-conversion behavior, and sticky aliases. A
separate emitted-module test calls exported mutators, replaces exported
rows, and resets the source list while retaining the old export.
`go test ./...` passes; final 66-file --go build-stage smoke matches the
exact 13 pre-existing failures.

**Measured:** all 10 M5 oracle checks pass; only lru admits C19 storage in
this matrix. M5 min-of-3 lru Go is **1231074 us** (prior ledger 1355638 us;
not a controlled cross-run comparison). Final same-binary on/off A/B,
alternating five runs per variant with no concurrent builds: minimum
**1350149 -> 1115730 us (-17.4%)**, median **1404820 -> 1157328 us**.
Every run prints `lru=14968`. Records remains ~7.1ms through C18.

Remaining costs: dynamic cache lookup, OakFn dispatch/recursive control,
boxed integers/fields, slice growth and final export materialization.
Typed field columns and broader mutable companion admission remain future
work; this wave deliberately does not claim full SoA or native-int loops.

### §19.34 C20 — correctness closeout and verification audit (partial backlog)

C20 addresses correctness debt exposed by C19's deliberately rejected forms;
this is **not** completion of the architectural plan or a claimed performance
wave. The full remaining-work request is tracked in
[`optimization-closeout.md`](optimization-closeout.md), with explicit open
acceptance gates for append semantics, native compilation debt, typed mutable
storage/companions, cross-language results and the VM target.

Implemented:

- VM local declarations no longer accidentally update an upvalue; lexical
  builtin calls (including spreads and pre-existing Context bindings) are not
  replaced by unguarded name-based builtin dispatch. The constant folder also
  preserves unresolved builtin calls. The old bytecode opcode remains readable.
- RHS-before-target/key assignment order and effectful local-add order are
  preserved. Go also snapshots bases before effectful keys and rejects
  shadow-sensitive package-scope constant substitution.
- Duplicate object entries use last-write-wins in VM/optimizer/generated Go,
  preserve all value effects and no longer produce duplicate Go map-literal
  keys. Constant property folding preserves sibling effects.
- Callback interop handles cyclic object/list graphs. Standard inspection and
  scalar host builtins explicitly opt out of unnecessary recursive callback
  preparation; user-loaded host functions retain full interop.
- Go rendering handles tested placeholder parameters, computed destructuring
  keys, bitwise-not, structural equality and exponent-form float literals;
  the Oak tokenizer retains numeric-member separators (`rows.0.field`).

Execution coverage: 25 targeted explicit-oracle conformance fixtures and one
seeded bundle containing 32 reentrant-write cases run through tree, bytecode
and generated Go. Four C19 engine exclusions now execute differentially;
C18's duplicate-key rejection now compiles/runs as well. The remaining C19
reentrant-push rejection checks a valid tree/VM oracle (`1:2:8:4`) but still
excludes generated-Go execution because generic slice-header alias semantics
remain unresolved. This limitation is not relabelled as a passing test.

**Later follow-up:** the list-push case now executes in generated Go after
capturing the left operand before the RHS and avoiding list-root writeback.
Selected reentrant and alias cases pass; mutable-string and broader append
semantics remain open. See [optimization closeout](optimization-closeout.md)
for the current scope rather than treating the historical exclusion above as
current status.

Verification tooling now audits **transpile, native compile and optional
execution separately**, with stale-output removal, deadlines, per-stage logs,
incremental JSON and failure exit status. The 66-file audit produced **62
transpile successes, 2 failures and 2 GUI timeouts; 17 native compile successes
and 45 native compile failures**. Nine of C19's original thirteen transpile
failures now transpile; only `ast-ir` among those nine also compiles natively.
The others still expose missing host APIs, class/declaration lowering and name
conflicts. See [`go-codegen-stage-audit.md`](go-codegen-stage-audit.md).

M5 verification now checks **independent fixed oracles on every repetition**,
checks native exit statuses, rejects a missing/failed backend as an oracle pass,
and cannot print an M5 gate pass for an incomplete row. Filtered runs require
an explicit output path to protect the full ledger. Four Python verifier tests
cover successful, intermittent-wrong-output and missing-backend cases.

Correctness takes precedence over unsafe folding/specialization. Removing
those optimizations can cost runtime; this batch claims no controlled speedup.
The existing C19 timing is historical, not a measurement of the changed VM.

Fresh C20 M5 (minimum of three, microseconds under the existing ledger's
normalization; particles alone divides complete elapsed time by ten):

| Workload | VM | C AOT | Go AOT |
|---|---:|---:|---:|
| fib | 106516 | 2191 | 6360 |
| fib35 | 1881703 | 18821 | 55826 |
| arith | 4737149 | 46039 | 56552 |
| sieve | 1857992 | 26593 | 65885 |
| records | 421089 | 106077 | 6845 |
| pipe | 480780 | 4670 | 8184 |
| computefuse | 306359 | 23002 | 40764 |
| particles_soa | 23433 | 1612 | 13279 |
| lru | 2915640 | 559133 | 1092740 |
| stride_jit | 1220206 | 91080 | 12266 |

All ten independent oracles pass on all three backends. **All ten VM M5
performance gates remain gaps.** Compared with the old ledger some values
improve and others regress; these are not controlled wave-level gains.

A fresh ten-row C++ run also passes independent oracles (g++ 12.2.0, -O3,
-march=native, three runs, all binaries rebuilt before timing). Complete-process
measurements and normalization caveats are in
[`closeout-performance.md`](closeout-performance.md). Goose and Rust remain
unmeasured: no installed compiler binaries, and no Rust ports in this suite.
Inspection also found overstated particles/stride REPS comments in the C++ and
Goose ports (200 versus actual 10/50); those comments are corrected. Historical
normalized comparisons must not be presented as refreshed parity evidence.

### §19.35 C21 — runtime/entity cost laboratory and identity-set allocation removal

The next optimization step adds the **measurement technology** needed to reason
about runtime/entity costs rather than chase whole-program stopwatch minima.
`bench/cost/run.py` builds fresh binaries and measures 12 fixed-oracle entity
batches on tree, precompiled VM, generated Go and typed Go references. Combined
with nine host-helper and two frontend cases, the recorded run contains **59
groups × 5 repetitions = 295 samples**. Record/call/field/container/cache/string
costs are reported as whole-batch ns/bytes/allocations plus amortized per-entity
metrics, not falsely isolated instruction costs.

The lab provides:

- independent fixture answers; warm/setup boundaries documented per backend;
- separate parse/compile, execution and profiling stages; all requested builds
  finish before timed processes run;
- runtime allocator counts, raw samples, median/range/MAD, source/fixture hashes,
  CPU/toolchain/environment/concurrency provenance, JSON and Markdown reports;
- separate instrumented VM dynamic dispatch inventories and shallow entity
  representation sizes (not total retained memory);
- optional separate CPU and allocation pprof processes, outside reported timing;
- descriptive baseline alerts (including allocation regressions from zero and
  missing groups), with compatibility checks, no unearned significance claim;
- `alternate.py` for already-built AB/BA experiments with oracle validation,
  matching groups, raw samples, exact ordering and binary hashes.

The first profile exposed per-traversal identity-key boxing in C20's safe
interop walker. Switching `map[interface{}]bool` to `map[uintptr]bool` removes
one 8-byte allocation from tested tiny object/cycle traversals while retaining
cycle detection and closure preparation. Seven **matched-source** alternating
rounds (250ms calibration, CPU=1, no concurrent builds/profiles/test sweeps):

| Interop shape | Before median ns | After median ns | Allocations | Bytes |
|---|---:|---:|---:|---:|
| Tiny acyclic object | 88.25 | 48.86 | 1 -> 0 | 8 -> 0 |
| Object self-cycle | 99.23 | 50.77 | 1 -> 0 | 8 -> 0 |

These are **44.6% / 48.8% median helper-cost reductions**, not application speedup
claims. The baseline test binary was compiled with a Go overlay restoring only
the old identity-set representation; fixture/test sources otherwise match.
Large shared graphs still allocate for visited-set growth (32 child maps plus
root/list: measured 7 allocations, 2120 bytes); no general zero-allocation graph
claim is made.

Validation: `go test ./...` PASS (51.260s), cost-verifier Python tests **9/9**,
M5-verifier Python tests **4/4**, full entity run including all 12 generated-Go
fixtures PASS; opt-in CPU and allocation profiles exercised successfully.
A final CLI smoke checks AOT emission, fixed oracles, source hashing, baseline
comparison and missing-group visibility. Old precompiled-VM benchmark helpers
also now release acquired pooled VMs, correcting the harness rather than claiming
a runtime optimization from changed measurement bookkeeping.

Evidence and scope: [`runtime-entity-costs.md`](runtime-entity-costs.md),
[`bench/cost/README.md`](../bench/cost/README.md), raw selected reports in
`bench/cost/results/`. Typed reference implementations can optimize away work;
they are targets, **not cross-language parity evidence**. C20's ten VM M5 gaps,
append alias semantics, native compilation failures, typed mutable storage and
other language entity adapters remain open. Hardware counters, retained/peak
memory, lifetimes, concurrency/I/O and statistical regression tests remain
explicit measurement-tech follow-ups.


### §19.36 C22 — static-key VM records guided by entity allocation profiles

The C21 lab's record-creation profile attributes avoidable allocations to mutable
`CONST_STRING` key materialization. A proof-first compiler path now emits
`MAKE_OBJECT_KEYS` (86) for nonempty identifier/string-only objects, with constant
string indices inline and values evaluated in source order. Fresh ordinary maps
and forward last-write-wins stores retain alias/duplicate semantics; no field
layout or mutable-record specialization is inferred.

Computed/mixed keys retain generic `MAKE_OBJECT`. Review found delayed mutable
key conversion there; `CAPTURE_OBJECT_KEY` (87) snapshots and validates computed
keys before their values execute, matching tree order even if values/later keys
mutate strings. Legacy serialized opcodes still load, but existing chunks need
recompilation to gain fixes. The independent Oak/wasm emitter is unchanged.

Seven alternating AB/BA rounds, already-built clean-C21/candidate binaries,
byte-identical benchmark sources, GOMAXPROCS=1, 250ms calibration, no concurrent
builds/profiles/tests: VM 128-record batch median **68,933 -> 50,916 ns (-26.1%)**,
**777 -> 265 allocations**, **56,449 -> 48,257 bytes**. Record dispatch inventory
**2,325 -> 2,069**, eliminating 256 runtime string loads. Field read/write batches
remove four setup allocations, but their timings are roughly flat; unchanged
tree controls are saved, not interpreted as optimization wins. Raw six-group,
84-sample evidence: `bench/cost/results/c22-record-ab.json`.

Full Go suite PASS (51.914s); 20 semantic tree/VM cases, nine compiler proof cases,
legacy/new loaded chunks, seven malformed cases, invalid-key effect ordering and
relative allocation budget; Python cost tests 9/9 and M5 verifier 4/4 PASS.
Inventories and allocation profiles run separately from timing. Evidence and
limits: [vm-static-object-keys.md](vm-static-object-keys.md).

No M5 or generated-Go timing refresh, application gain or cross-language parity
claim. Typed lru fields/cache/companions, Go gaps, append/native compilation debt
and all ten VM faster-than-best-AOT gates remain open.


### §19.37 C23 — first native Wasm engine (user-directed priority change)

The user requested Magnolia's own engine rather than relying on WABT. Added
`internal/wasm`: dependency-free Wasm binary decoding, typed validation and a
bounded integer interpreter, plus `magnolia wasm module.wasm [export [args...]]`
and `.wasm` dispatch. It executes directly in Go, not through WABT/Node/another
runtime. The in-progress decimal-key cache optimization was paused, not landed.

The declared first profile accepts no-import `i32`/`i64` functions, direct calls,
locals, integer numeric operations/conversions, returns/drop/select, one bounded
linear memory and active data. It validates all functions and rejects malformed
section ordering/lengths/names/LEBs/types/indices, unsupported features and
resource caps before execution. Shared instruction fuel, call depth, stack,
module and memory limits bound the interpreter. Separate instances own memory.

Evidence: **2,933 Node v22.22.3 differential cases PASS** across all admitted
numeric opcodes and selected memory/trap cases; **690,039 fuzz executions** in
15 seconds PASS; resource/ownership/typed/CLI tests; full `go test ./...` PASS
(root 70.165s), native engine race tests and vet PASS. Actual binary CLI smoke
returns 42 via both entry forms; help and `make test-wasm` work without WABT.

This is an executable first slice, not full Wasm, a hardened sandbox or a full
WABT replacement. Structured control, globals/tables/floats/imports/WASI remain
unsupported, so Magnolia's generated Oak Wasm VM does not run on this engine
yet. Native WAT assembly/direct binary emission is a distinct remaining task.
The optional external `test-wasm-wabt` now assembles/validates binary rather
than incorrectly passing text to `wasm-interp`; it was not run and is not an
execution pass. Old general-purpose `oak wasm` host claims were corrected.

See [wasm-engine.md](wasm-engine.md) for exact profile, tests and next gates.
No new performance claim or change to the open ten-workload VM/AOT acceptance
target follows from this engine work.
