# Language landscape: speed, memory, size, syntax and trade-offs

This is a **curated breadth-first review**, not literally every programming
language or a universal leaderboard. It covers Magnolia's closest dynamic,
embeddable and multi-target competitors plus important systems, web, managed,
functional and data-language alternatives. It distinguishes a language from
its implementations: the same source language can have different compilers,
VMs, memory managers and results.

**Evidence levels:** “local” below means a benchmark run in this checkout;
“documented” means an external project's stated design, not a measured result;
“not measured” means there is no local performance number. Missing results are
not zero. Source links support the named design observations, not Magnolia
parity. All local files, sample data and reproducibility commands are in
[`bench/language-snapshot/`](../bench/language-snapshot/).

## What is measured locally

**Historical Magnolia baselines:** the generated-C results below predate the
conservative integer-specialization safety change; see [C backend safety](c-backend-safety.md)
for measured regressions and targeted memory fixes. The generated-Go results
also predate the [Go integer-key and startup changes](go-backend-keys.md).
These historical rows should not be presented as current-backend performance.

One deterministic, sequential integer recurrence with runtime-supplied N,
using the same starting value, constants, remainder and result in each
implementation. Every fresh process was checked against a separately computed
checksum. `N=10,000` gave `45468`; `N=100,000` gave `83822`. The Magnolia
fixture uses tail recursion; the other examples use loops. This tests arithmetic,
control flow and startup—not general algorithm or allocation performance.
Inputs are positive; malformed-argument behavior is not compared. C, Go and
Lua use integer arithmetic; Node uses exact-number arithmetic within the
small tested range; LuaJIT's implementation can differ internally.

Five fresh processes per mode and size, order rotated/reversed, with one
unmeasured fresh-process warmup per mode. **These are cold process times:**
that warmup helps OS caches but does not carry JIT optimization into the next
process. AOT build is excluded. Linux x86-64, shared two-CPU Intel Xeon
2.60 GHz environment, `GOMAXPROCS=1`; tool versions and all individual
measurements are in [`results-2026-11-26.json`](../bench/language-snapshot/results-2026-11-26.json).
Wall time includes startup, argument conversion and printing. Peak RSS is
whole-process `wait4` maximum in **KiB**, including shared resident pages;
it is not live heap, allocated bytes, or exclusive machine memory. The small C
measurement helper forks the target so the Python driver's RSS isn't counted
as the target's initial high-water mark. Scheduling and sub-millisecond timer
noise matter particularly for the shortest rows.

| Implementation | 10k wall median ms (range) | 100k wall median ms (range) | 100k peak RSS median KiB |
|---|---:|---:|---:|
| Magnolia tree | 63.60 (62.34–84.21) | 225.16 (192.53–259.55) | 71,396 |
| Magnolia bytecode | 46.12 (43.46–50.47) | 83.15 (76.01–92.15) | 34,512 |
| Magnolia → JS / Node | 36.69 (32.00–39.71) | 36.02 (34.80–36.91) | 50,896 |
| Magnolia → Go | 5.90 (4.56–6.03) | 17.33 (16.17–17.63) | 10,436 |
| Magnolia → C / GCC | 1.54 (1.46–1.84) | 3.06 (2.67–3.42) | 1,876 |
| CPython 3.11.2 | 11.24 (10.77–12.54) | 17.44 (16.70–22.33) | 7,836 |
| JS / Node 22.22.3 | 29.22 (24.83–34.59) | 28.14 (25.50–30.39) | 46,452 |
| Lua 5.4.8 | 1.62 (1.51–1.96) | 2.28 (2.20–2.56) | 2,116 |
| LuaJIT 2.1 | 2.11 (1.74–2.29) | 2.86 (2.81–2.95) | 2,296 |
| Hand-written C / GCC | 1.33 (1.20–1.83) | 1.68 (1.55–1.83) | 1,480 |
| Hand-written Go 1.26.6 | 1.70 (1.41–1.75) | 2.10 (1.78–2.15) | 1,972 |

Magnolia's CLI and generated backends expose different command-line argument
prefixes; the runner supplies a dummy argument to generated C/Go so that the
same Oak source sees N at the same position. Both Node variants require an
external Node runtime. C is linked with the host C library. The Magnolia CLI
binary embeds its libraries. Timings aren't adjusted to conceal these startup
or deployment differences. Nothing here proves JIT steady-state speed, long-run
memory behavior, multithreading throughput, another workload, or cross-backend
semantic equivalence. In particular this one short Lua/LuaJIT result does **not**
show that the interpreter is generally faster than the JIT.

### Syntax, source and deployable size

Raw source sizes in bytes (gzip is gzip of the exact file, including whitespace,
headers, argument handling and newline). These examples were authored for this
experiment, not exhaustively golfed or style-normalized. C and Go include
argument checks omitted in the other examples. This is a visibility metric,
not a fair global measure of language expressiveness or maintainability.

| Recurrence source | Raw bytes | gzip bytes |
|---|---:|---:|
| Oak | 129 | 128 |
| Python | 97 | 108 |
| JavaScript | 132 | 135 |
| Lua | 95 | 104 |
| Go | 209 | 182 |
| C | 247 | 193 |

Selected raw build outputs, **not equivalent deployment packages**:

| Artifact | Bytes | Dependencies/meaning |
|---|---:|---|
| Magnolia CLI binary | 17,872,464 | Includes embedded libraries; used for tree and bytecode execution. |
| Magnolia generated JS | 26,886 | Generated text; needs Node (or a compatible host). |
| Magnolia generated Go source / executable | 73,119 / 5,726,228 | Source and independently built executable, Go build defaults. |
| Magnolia generated C source / executable | 80,417 / 77,312 | GCC `-O2`; dynamically linked host libraries not included. |
| Hand-written Go executable | 2,404,044 | Go build defaults; not the same runtime/deployment model as C or Node. |
| Hand-written C executable | 16,016 | GCC `-O2`; host libraries excluded. |
| Lua interpreter binary | 293,648 | Locally built 5.4.8 interpreter; script and shared libraries excluded. |
| LuaJIT interpreter binary | 588,848 | Locally built LuaJIT binary; script and shared libraries excluded. |

No minification, stripping, compression, total installed dependency size or
linker-size audit is applied to artifacts. Comparing a tiny script with a
self-contained executable or an executable without counting its shared
libraries would be misleading. A single warm-cache build measurement was also
captured: Magnolia JS emission 336 ms, Go emission 269 ms plus Go build 784 ms,
C emission 191 ms plus GCC 1,033 ms; hand Go build 173 ms, C GCC 39 ms. These
are single observations, **not** cold-build or incremental-build comparisons;
compiler cache, toolchain and work differ. Build `wait4` data in JSON must not
be read as aggregate peak memory across a compiler's concurrent descendants.

### Allocation-heavy caveat: C backend memory growth

The measurements below predate the subsequent conservative C specialization
change and the spread-argument and object-literal temporary cleanups; the
list-allocation issue remains open. See [C backend safety](c-backend-safety.md)
for newer correctness and targeted before/after measurements.

A second **Magnolia-only** stress fixture creates and discards a two-element
list per iteration, and verifies a separately calculated integer sum. Three
fresh processes per mode/size; RSS is peak whole-process memory, not a heap
profile. See [`churn-2026-11-26.json`](../bench/language-snapshot/churn-2026-11-26.json).

| Mode | 100k peak RSS median KiB (range) | 500k peak RSS median KiB (range) |
|---|---:|---:|
| Tree | 61,836 (60,308–66,932) | 77,956 (77,428–80,124) |
| Bytecode | 46,424 (44,416–48,308) | 65,668 (62,304–71,740) |
| Generated C | 16,040 (15,860–16,128) | 72,312 (72,092–72,388) |

For this fixture, inspection of emitted C shows `mg_list_new(2)` inside the
loop and no list deallocation on that loop path. Its growth is a **concrete
long-running C-backend risk**, despite the low short arithmetic benchmark RSS.
Do not extrapolate a universal byte-per-object rate from two peaks. Fixing it
requires a real ownership/GC/lifetime design, including aliases, cycles,
closures and callbacks—not simply freeing the list at the end of every scope.
The bytecode/tree numbers also include GC and startup and cannot be treated as
retained-heap measurements.

### Reproduce

Build Magnolia from the current source tree; binaries embed libraries. Install
Python 3, GCC, Node and Go, and optionally put Lua and LuaJIT on PATH:

```sh
mkdir -p tmp
go build -o tmp/magnolia-snapshot .
python3 bench/language-snapshot/run.py --magnolia tmp/magnolia-snapshot \
  --samples 5 --iterations 10000 100000 --output tmp/new-snapshot.json
python3 bench/language-snapshot/churn.py --magnolia tmp/magnolia-snapshot \
  --samples 3 --output tmp/new-churn.json
```

The runner fails on compiler errors, timeout, nonzero status or checksum
mismatch and explicitly reports missing optional tools. Linux and GCC are
required for the small measurement helper. The recorded Magnolia binary's
SHA-256 was `89a49861c5361dc973020a375c9cf3788cd3d20db7073b2a2993cea21d282f50`;
it came from the **dirty** shared worktree, not just the branch base commit.
Lua 5.4.8 was compiled from upstream tag commit
`6e22fedb74cf0c9b6656e9fce8b7331db847c605` with GCC `-O2`, and LuaJIT from
`3bfb8fa4ab970b36d42d108ead04e92341c49998` using its default make build.
The compilers/interpreters are external dependencies, not vendored in the repo.

## External quantitative examples (not local results)

* [Voxel's pinned README](https://github.com/Voxellius/Voxel/tree/4c6a4d074f3839f8a2cb066cf87dbc166ea0a67f) shows **32 bytes of VxC bytecode** for its particular
  hello-world example. This excludes the VxC runtime, compiler and external
  system interface; it is not comparable to the Magnolia executable above.
* [Zig's overview](https://ziglang.org/learn/overview/) gives a **9,944-byte**
  stripped, single-threaded `ReleaseSmall` static Linux hello executable for
  the documented configuration. That is the project's example, not a result
  reproduced here and not the recurrence workload.
* [LuaJIT's FFI documentation](https://luajit.org/ext_ffi.html) reports its
  own illustrative image workload at **22 MB versus 640 KB** and **9.57 s
  versus 0.48 s** for Lua tables versus FFI structures, respectively. Those
  are the project's example, workload, implementation and machine—not a
  Magnolia comparison, a generic FFI speedup or equivalent memory-safety claim.

These examples show why code size, data layout and work boundaries must be
reported together. They do not establish a ranking for the recurrence above.

## Competitor families and lessons for Magnolia

The following are documented architectural comparisons, **not measurements**
except where an implementation appears in the local table above.

| Languages / implementation | Distinctive design or useful property | Magnolia opportunity / trade-off |
|---|---|---|
| C / C++ | Direct native compilation, explicit data layout and low-level control; safety depends on code and tooling. | Keep generated C portable, but first solve observable allocation lifetime and specialization correctness. Compare equal safety checks and linked dependencies. |
| [Rust](https://doc.rust-lang.org/book/ch04-00-understanding-ownership.html) | Ownership and borrowing support memory safety without a tracing collector in safe Rust; explicit `unsafe` has additional obligations. | Study lifetime/effect proofs and diagnostics. Dynamic aliases prevent simply assuming Magnolia values are Rust-like owned values. |
| [Zig](https://ziglang.org/learn/overview/), [Odin](https://pkg.odin-lang.org/core/mem/) | Explicit allocator interfaces and size/performance/safety trade-offs; Zig has a size-oriented release mode. | Make allocation and build-size costs visible and optional low-level APIs explicit. Automatic memory reclamation and allocator plumbing are not interchangeable. |
| [Go](https://go.dev/doc/gc-guide) | GC tuning explicitly trades memory against CPU; profiling and lightweight concurrency are central to its runtime. | Measure Magnolia's Go-host allocation rate, GC, p95 latency and heap, rather than attributing whole-process RSS to data alone. |
| [Swift](https://docs.swift.org/latest/documentation/the-swift-programming-language/automaticreferencecounting/), [Nim](https://nim-lang.org/docs/destructors.html) | Swift ARC manages class references; Nim ARC/ORC use destructors/moves and ORC includes cycle handling. | Deterministic resource cleanup and cycle tests are distinct from tracing GC; weak references/ownership rules have complexity. |
| [Goose](https://github.com/aardappel/goose) | Project describes statically assigned data stacks, inferred reference roots, inline variable-sized data and direct-to-C output. | Benchmark current pinned compiler on matching work; do not transfer its ownership or benchmark claims to dynamic Magnolia without proofs. Not locally measured here. |
| [Lua](https://www.lua.org/about.html) / [LuaJIT](https://luajit.org/luajit.html) | Lua emphasizes a compact embeddable VM; LuaJIT adds a trace compiler and FFI. | Measure interpreter size, host embedding and call/property costs separately from JIT warmup. Their local recurrence results are above; they do not cover embedding. |
| [MicroPython](https://docs.micropython.org/en/latest/reference/constrained.html) | Explicit attention to constrained heap, fragmentation and GC observability on microcontrollers. | Add allocation budgeting and small-host tests before claiming Magnolia is suitable for microcontrollers. |
| CPython / PyPy | Python source has multiple implementations; CPython 3.13 introduced an optional experimental JIT and 3.14 documents free-threaded builds. | Compare exact version/build and installed footprint; CPython 3.11 here is not a proxy for PyPy, free-threaded CPython or scientific native libraries. [CPython 3.13](https://docs.python.org/3.13/whatsnew/3.13.html), [3.14](https://docs.python.org/3.14/whatsnew/3.14.html). |
| [JavaScript / V8](https://v8.dev/blog/holiday-season-2023), [TypeScript](https://www.typescriptlang.org/docs/handbook/typescript-from-scratch.html) | V8 has multiple compiler tiers; TypeScript checks and erases types while preserving JavaScript runtime behavior. | Separate parse, startup and warm steady state; use gradual static diagnostics without promising TS types change runtime safety. Node is measured, browsers are not. |
| [Java / HotSpot](https://docs.oracle.com/javase/9/jrockit-hotspot/compilation-optimization.htm), Kotlin/JVM, Scala, Clojure | JVM languages can use adaptive compilation and GC; source-level abstractions and library behaviors still differ. | Magnolia's bounded Java/JVM adapters are not a full JVM. Compare startup, steady state, heap limits, diagnostics and interop with real JVM workloads before claiming compatibility. |
| C# / [.NET Native AOT](https://learn.microsoft.com/en-us/dotnet/maui/deployment/nativeaot?view=net-maui-9.0), F# | Managed runtime and deployment modes allow different startup/size choices; AOT imposes trimming and dynamic-code restrictions. | Publish explicit Magnolia backend capability/interop constraints; compare whole deployment sets and trim safety rather than only emitted code. |
| [Dart](https://dart.dev/overview) | JIT development and AOT deployment, including JS/Wasm web targets, with a managed runtime. | Support developer iteration separately from optimized output, and measure startup, generated size and backend differences. No Dart measurement here. |
| [Haxe](https://haxe.org/documentation/introduction/compiler-targets.html) | Typed multi-target compiler explicitly lists target support and capabilities. | Maintain a tested feature-by-backend matrix, including known divergences; compiling one target is not proof of parity across all. |
| [Julia](https://docs.julialang.org/en/v1/manual/performance-tips/) | Type-specialized compilation and allocation tooling; initial compilation can dominate a first call. | Make specialization/boxing and allocation visible; distinguish first-call latency from sustained throughput. Dynamic guards and fallbacks are essential. |
| [OCaml](https://ocaml.org/about), Haskell, F# | Functional programming, algebraic data types and pattern matching; implementation, laziness and runtime behavior differ substantially between them. | Explore explicit data modeling, totality checks and good pattern diagnostics; do not claim Magnolia's syntactic `match` is exhaustiveness-checked typed matching. |
| [Erlang / BEAM](https://www.erlang.org/doc/apps/erts/garbagecollection.html), Elixir | BEAM uses per-process memory/collection and a message-passing model. | Test task isolation, cancellation, bounded queues and p99 responsiveness separately from simple loop throughput. Magnolia worker yields are not evidence of BEAM-style fault isolation. |
| [Racket](https://docs.racket-lang.org/guide/macros.html), Scheme/Common Lisp | Racket offers syntax objects, macro tooling and language construction; Lisp-family macro systems differ from each other. | Track syntax origins and bindings, add macro inspection and capture tests; current Magnolia macros are not automatically hygienic. |
| [GDScript](https://docs.godotengine.org/en/stable/classes/class_variant.html) | Godot's engine-facing Variant and optional typing connect scripting to editing and engine APIs. | Prioritize stable engine integration, editor feedback and value representation; small language syntax alone does not provide an ecosystem. |
| [Voxellius/Voxel](https://github.com/Voxellius/Voxel) | Project documents compact VxC bytecode, effect-aware DCE and a C runtime, aimed at portability including low-powered devices. | Magnolia has an experimental frontend and partial runtime, not VxC. Measure pinned upstream compiler/runtime, bytecode plus runtime, correctness and long-lived memory before comparisons. Not locally benchmarked here. |
| [Plum](https://marcelgarus.dev/plum-types) / [Orchard](https://github.com/MarcelGarus/orchard) | Plum's article describes structural recursive-type equivalence; Orchard describes an interactive environment and multiple execution stages. | Magnolia's bounded MIR shape approximation isn't equivalent. Evaluate type-graph soundness, incremental feedback and stage contracts rather than borrowing stage names. No local performance data. |
| Ruby, PHP, R, MATLAB-family, JavaScript-hosted DSLs | Often compete on libraries, iteration and deployment more than a small arithmetic loop; versions and native-library usage matter. | Include real parser/data/UI workloads and dependencies before making ecosystem or productivity claims. No local performance data. |

WebAssembly is a **target format/runtime ecosystem**, not one language. Its
[design goals](https://webassembly.org/) include compact portable binary code
and host integration; it does not guarantee that every compiled program is as
fast as native or safe against resource exhaustion. Likewise, VxC bytecode and
an executable containing a VM are different deployment units.

The library's targeted deletion and ownership-index experiments, including
regression coverage and workloads where the trade-off is less clear, are
reported in [library deletion](library-deletion.md).

## Priority backlog from the evidence

1. **C memory and semantics:** characterize list/object/string/closure
   ownership with aliases and cycles, add long-running allocation tests and
   pick a sound reclamation strategy. Keep the conservative indirect-call
   fallback until a sound, measured specialization strategy replaces it; the
   focused fixtures now pass, but
   broader backend parity remains unproven.
2. **Representative benchmark suite:** add independently checked allocation,
   string/Unicode, map/object mutation, sorting, parsing and real application
   workloads; separate startup, warm throughput, p50/p95/p99, CPU, RSS and live
   heap. Pin compiler versions, flags, data and host; alternate runs and report
   all samples. Include negative/overflow cases and compilation failures.
3. **Deployment cost:** count executable plus dynamic libraries/interpreter,
   raw and compressed artifacts, startup and install size. Add source-size
   examples with agreed coding conventions and reader studies rather than
   presenting a single byte count as language quality.
4. **Useful compiler feedback:** explain why values are boxed, allocations are
   retained or a specialization is rejected; show observable effects, error
   and alias assumptions and preserve a correct fallback.
5. **Tooling and semantics:** document backend capability differences, macro
   provenance/hygiene, debugging, FFI, packaging and security boundaries. Test
   these with examples—not feature-list checkmarks.

The external [LangArena suite](https://github.com/kostya/LangArena) is one
potential workload source; its project describes separate runtime, memory,
compile-time and expressiveness metrics, but ports, checksums, compiler flags
and hardware still need independent review. Its rankings and other public
benchmark tables are **not** local Magnolia results. The older
[`competitive-matrix-c27.md`](competitive-matrix-c27.md) has known
normalization debt; use the fresh narrowly scoped measurements above instead
of its historical cross-language ratios.
