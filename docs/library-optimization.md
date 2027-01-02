# Library optimization review

This review favors existing API and evaluation semantics over mechanical use
of new syntax. The changes are:

* Literal-true generated array comprehensions use a specialized helper that
  snapshots the list and invokes the generated projection with one argument.
  The public variadic `arrayAll` helper is unchanged. The common two-phase
  `filter`/`map` idiom was not mechanically replaced: comprehensions
  interleave filtering and mapping, accept lists, and snapshot their input.
* An internal compile-time macro emits packed color channel extraction in
  `gui-color`, removing a redundant clamp after integer masking. The public
  functions and BGR layout remain the same. Video's parallel mapper also
  avoids a per-channel index helper call; its scheduling is unchanged.
* The host reader underlying `foreign` uses `stat` only as an allocation/read
  size hint. It still reads until EOF or the 1 MiB limit plus one, so stale
  sizes, growth, short reads, and overflow remain observable as before.
  Custom VFS readers still provide their own allocation bounds.

Existing general-purpose library reads were not converted to `foreign`:
its result wrapper, validation, format limits and 1 MiB cap would change their
contracts. The optimization instead benefits existing and future uses of
foreign imports without inventing an unsafe conversion. Use the filetype-first
forms described in [foreign imports](foreign-imports.md).

## Measurements

`bench/bench-library-optimizations.oak` runs the same workloads on any two
Magnolia binaries; run from the repository root and alternate fresh processes,
with and without `-b`. The script reports checksums and uses the checked-in
26-byte JSON fixture. Timings exclude module loading/expansion, not whole
process startup. On one Linux host, three interleaved pairs yielded these
ranges (milliseconds, baseline → changed):

| Workload | Tree walker | Bytecode |
| --- | --- | --- |
| 100,000 RGB extractions | 1,469–1,635 → 509–564 | 1,194–1,303 → 290–347 |
| 20,000-element projection | 108–143 → 97–113 | 117–143 → 74–107 |
| 1,000 small foreign reads | 157–173 → 41–44 | 129–147 → 66–89 |
| 96×72 RGB parallel mapping, one worker | 673–703 → 624–683 | 665–676 → 598–746 |

These are small, noisy microbenchmarks, not promises for other workloads; the
video result in particular is inconclusive on bytecode. Checksums and output
lengths matched. The video benchmark was taken with the equivalent expanded
low-level index expression; the checked-in version uses that expression
directly to avoid unnecessary macro processing. Startup and full application
performance were not measured.

## AST constructor review

The built-in comprehension and foreign expanders now use `VirtualToken`
constructors, as do the GUI and error-predicate macros and the builder’s module
wrapper. Borrowed caller nodes
are passed through, and constructor defaults are covered by tests. The generic
`VirtualToken.node` still merges a caller-provided field object; fixed-layout
constructors no longer pay for that generic merge. Some compiler ASTs retain
hand-built nodes because they carry special `decls`, locality or source-token
metadata, and a blanket rewrite would risk changing those contracts.

`bench/bench-syntax-constructors.oak` compares the old and new implementation
with fresh processes. In three interleaved pairs on a busy Linux host, creating
10,000 binary nodes fell from 680–738 ms to 55–63 ms (tree walker), and
588–656 ms to 25–34 ms (bytecode). By contrast, 1,000 pairs of
comprehension/foreign expansions increased from 92–110 ms to 108–149 ms
(tree walker), and 77–109 ms to 98–118 ms (bytecode). These are noisy
microbenchmarks under contention, not whole-program measurements: the helper
calls improve maintainability and speed the public constructors, but do add
some expander overhead compared with handwritten objects.

### Reducing constructor overhead

`VirtualToken.ImportMemberNode` constructs a fresh `import(module).member`
AST in one call. The comprehension and foreign expanders use it instead of
calling five individual constructors, and optional fields avoid unnecessary
`default` function calls. It does not cache mutable nodes. In four interleaved
fresh-process pairs on one Linux host, the diagnostic 1,000-pair expansion
microbenchmark fell from 74–97 ms to 47–61 ms on the tree walker, and from
70–88 ms to 45–50 ms with bytecode. Expanded source matched byte-for-byte.

The larger `bench/bench-macro-expansion.oak` diagnostic includes parsing,
macro walking and rendering 100 forms: in four pairs, timings overlapped
substantially (tree walker 233–287 ms before and 241–264 ms after; bytecode
240–285 ms before and 246–307 ms after). Thus these measurements show a
localized win, **not** a demonstrated end-to-end speedup. Run both scripts
against baseline and changed binaries, in alternating fresh processes and with
and without `-b`, to measure on your own workload.

`bench/profile-macro-expansion.oak` separates parsing, the macro walk, and
rendering for the same workload. In a small local run parsing dominated; this
suggests that future whole-pass work should profile tokenization and parsing
before adding more constructor-specific optimizations. Stage timings vary with
host load, and the profiler is a diagnostic rather than a statistical test.

## Tokenization and parsing

`bench/profile-parser.oak` separates `syntax.tokenize` from
`syntax.parseTokens` on 100 macro forms and on `lib/collections.oak`. A small
local profile found tokenization was the larger share for the first input,
while AST construction was larger for the second. The tokenizer's implicit
comma check now matches delimiter kinds directly rather than allocating and
scanning two short lists for every token. The tokenizer's historical
`contains?` alias remains exported for compatibility. The AST parser itself
was not changed.

In four alternating fresh-process pairs on one Linux host, the macro input's
tokenization took 88–136 ms before versus 57–72 ms after in the tree walker,
and 83–97 ms versus 55–75 ms in bytecode. For `collections.oak`, it took
239–316 ms versus 172–240 ms, and 249–289 ms versus 189–206 ms respectively.
For the full 100-form macro expansion and rendering workload, the tree-walker
range was 288–350 ms before versus 237–299 ms after; bytecode was 242–269 ms
versus 205–227 ms. These are noisy local microbenchmarks, not a general speed
claim; parsing measurements overlapped and startup was excluded. Repeat
`bench/profile-parser.oak` and `bench/bench-macro-expansion.oak` against
alternating baseline and modified binaries, both normally and with `-b`.

`test/tooling/check-tokenizer-differential.py BEFORE AFTER` compares complete token
streams and parser error details over 217 deterministic edge/random byte inputs
and eleven libraries in both engines. The regression suite also checks every
opener/closer pair, explicit and synthetic commas, malformed input, comment
positions, and non-ASCII bytes; these checks preserve existing behavior rather
than asserting that malformed source is valid.

The generated-Go, JavaScript and C regression fixtures exercise the broader
token cases. A generated-C crash in this fixture was traced to the runtime
slicing a string as a list; the runtime now handles string slices and the
fixture runs on C too. This targeted coverage is not evidence that all
tokenizer workloads are supported by every backend.

### Native tokenizer allocation trial

A first-evaluation profile showed substantial tokenization and allocation work
while loading macro dependencies. The native tokenizer now converts each
complete identifier or ordinary numeral rune span to a string once, rather than
constructing and concatenating separate first-character and suffix strings.
It keeps the existing base-prefix handling, including its historical behavior
on malformed exponent/prefix combinations. This is a native tokenizer change,
not a change to Oak's self-hosted tokenizer or macro semantics.

`TestTokenPayloadDifferential` compares token kind, payload, position and
consumption against the former scanner on edge cases, 1,000 deterministic
random byte inputs and the checkout's top-level library sources. The comparison
covers the modified scanner paths; it does not prove all runtime behavior.
`BenchmarkMacroFirstEvaluation` measures a new context's first evaluation,
including macro dependency initialization, but not a fresh process. In three
alternating Linux samples of five iterations, the interpreter builtin case
allocated approximately 170,323 → 152,236 objects per evaluation and the user
macro case 808,888 → 739,744. Timings varied: builtin interpreter medians were
30.5 → 27.7 ms (ranges 29.1–31.1 and 24.7–32.7 ms), and bytecode medians were
24.4 → 21.1 ms (ranges 20.2–31.0 and 20.6–27.1 ms). These ranges overlap;
the measurements establish a localized allocation reduction, not a reliable
end-to-end speedup.

For whole-process diagnostics, build before/after binaries and run
`python3 bench/bench-tokenizer-macro-startup.py BEFORE AFTER`. In nine
alternating pairs, the `gui-color`/`errors` cold-import medians were
514.6 → 498.6 ms in interpreter and 356.6 → 358.4 ms in bytecode; ranges
substantially overlapped. A temporary guarded `matScale` comprehension trial
measured 245.1 → 223.1 and 206.5 → 195.7 ms, also with overlapping ranges.
The comparison checks outputs and snapshot markers. It does not establish a
whole-process speedup or make that matrix migration advisable.

## Built-in macros and GUI startup

The new control/data forms prioritize explicit semantics, not automatic speed.
A trial that rewrote renderer-status branching to `match` made the GUI import
load the macro runtime on that path and was removed: in four interleaved Linux
runs of the headless `samples/ui-guide.oak`, that build took 0.488–0.525 s
versus 0.413–0.479 s for the earlier binary. A build without that GUI rewrite
subsequently took 0.424–0.456 s versus 0.412–0.448 s for the earlier binary.
These are coarse fresh-process wall times on one host, include interpreter
startup and command generation, and are not native frame timings or a general
performance claim. This is why existing hot paths are not mechanically
rewritten to use the new forms without workload-specific measurements.

## Generated-bytecode closure safety (MGB v2)

The MGB v2 function table does not store `needsHeapScope`. The Go VM loader
now conservatively enables a heap scope for every loaded function, preserving
captured locals and escaped closures without changing the on-disk format.
`test/bytecode-closure-bundle.integration.oak` and the configuration VFS
composition exercise the actual builder and loader. Native source bytecode
retains its existing selective allocation optimization.

`go test . -run '^TestMGBV2FunctionScopes$' -bench '^BenchmarkMGBV2ScopeFrameCost$' -benchtime=500ms -count=2 -cpu=1`
compares 2,000 capture-free calls using the same Go-compiled bytecode with
only the frame-scope flag changed (not a whole-program MGB benchmark). On one
Linux amd64 Xeon host, slab frames measured 764–771 µs and 6 allocations per
operation; conservative heap frames measured 859–879 µs and 4,006 allocations.
These two noisy samples illustrate a real allocation/performance tradeoff, not
an end-to-end guarantee. Future format metadata or safe bytecode analysis may
recover the optimization; correctness does not depend on it. Generated Oak
run with `-b` has a separate known issue. The MGB builder now opts into the Go
VM's signed 64-bit constant pool for large integer literals; the WASM/Virtual
compiler remains on its previous 32-bit path.

## Macro call sites and bridged callbacks

A trial converted CSV header validation, style-token filtering, the FIR sum and
AI quantization to the corresponding comprehension forms. The four edits were
**not retained**: three interleaved baseline/candidate process pairs using
`bench/bench-macro-migrations.oak` found, for example, the 400 early-invalid
CSV checks at 47–61 → 58–67 ms in the tree walker and 51–64 → 55–85 ms in
bytecode; 200 style compilations at 66–70 → 77–99 ms and 63–65 → 72–83 ms.
The other short samples were noisy or regressed on at least one mode. Both
binaries in that comparison used the same pooled-callback experiment; only
the candidate contained the four library edits. Checksums matched. Timings
exclude import/expansion and are not a whole-application benchmark.

A second CSV trial used `:some` with 16 independent length buckets:
equal names have equal lengths, and equality stays list-based rather than using
potentially hazardous host object keys. The buckets add overhead for small or
early-invalid inputs, and equally sized names can still require quadratic
comparisons. On the 40-header valid case, three process pairs measured 140–142
→ 121–130 ms (tree walker) and 140–148 → 120–130 ms (bytecode) for 80
validations, excluding startup. The early-duplicate case went 47–55 → 61–67
ms and 46–55 → 56–59 ms for 400 validations. A tiny fresh-process example
(including startup and imports) had five-sample medians 96.8 → 101.5 ms.
In three more pairs with 40 equal-length valid names, 80 validations took
133–139 → 165–189 ms (tree walker) and 135–140 → 148–152 ms (bytecode).
The paired binaries had the same callback implementation and differed in CSV
code (apart from an inactive dispatch-tracing fallback). Because the revised
version regressed startup, early errors and equal-length inputs, it too was
reverted; the actual call-site differential fixture remains.

The WAT assembler's two `:find_index` trial rewrites were reverted. In-process
measurements were inconclusive; whole-process runs of
`bench/bench-wat-macro-candidate.oak` had medians 155 → 1,737 ms on this host
(five pairs, including startup), with otherwise different callback implementations
in bytecode-capable binaries. The folded zero-label `br_table` now returns an
error rather than entering an unbounded unsigned-LEB loop.

A separate bytecode bottleneck was allocating a full VM and 65,536-slot locals
slab for each callback bridged into an interpreter helper. Bridged callbacks
now normally reuse a smaller 1,024-slot slab; overflow already falls back to
heap frames. Recursive or concurrent re-entry of the same callback uses a
separate pooled VM instead of resetting the active one. This fixes a reproduced
reentrant-result bug; it is not a claim that shared callback state is generally
thread-safe. In three alternating bytecode process pairs on this host,
`bench/bench-macro-candidates.oak` measured:

| Diagnostic workload | Before | After |
| --- | ---: | ---: |
| 400 early-invalid header candidate searches | 183–193 ms | 56–69 ms |
| 200 candidate style filters | 174–186 ms | 45–55 ms |
| 400 candidate 63-element folds | 266–273 ms | 154–175 ms |
| 300 candidate 63-element quantization maps | 180–188 ms | 96–104 ms |

These are microbenchmarks of synthetic call-site alternatives, not the actual
reverted library edits; checksums matched. Direct `std.reduce`/`std.map`
were much faster in those measurements because their bytecode calls then had
in-frame specialization, whereas comprehension callbacks crossed into
interpreter helpers. That unsafe specialization has since been disabled, as
described below. Large workloads are dominated by per-element work, so the smaller initial VM does not imply a
universal speedup. The repeatable cross-language workload in
[`bench/macro-query`](../bench/macro-query/README.md) produced the same checksum
in all five samples. Median whole-process times on this host were 995 ms
(interpreter), 833 → 831 ms (bytecode before → after), 15.7 ms (generated C),
1.94 ms (Goose) and 2.53 ms (C++). Native process startup is a large fraction
of those short timings; the three source implementations have different
allocation/evaluation strategies and Goose used GCC `-O2` while C++/generated C
used `-O3 -march=native`. These results emphatically do **not** establish a win
over Goose or C++; further profiling and in-VM collection specialization are
needed. Goose compiler revision was `55c1b44`.


## HOF correctness and the cost of disabling an unsafe fast path

The previous bytecode compiler specialized any object property named `map`,
`filter`, `each`, or `reduce` with a literal callback, without checking the
callee. Custom functions were silently replaced with standard-library behavior.
Its loop also fixed the input length before the first callback, whereas
`std.map`, `filter`, `each`, and `reduce` observe live input and reevaluate
length. The old string-map shortcut suppressed errors for incompatible values.

New source uses ordinary calls. For compatibility, old `HOF_*` bytecode ops
reconstruct the callback and dispatch the actual captured callee instead of
running the old loop; regression tests exercise custom and standard callees,
all four legacy ops, callback capture, absent serialized ASTs and live mutation.
This is a **correctness fix with a performance cost**. In three interleaved
bytecode pairs using `bench/bench-macro-candidates.oak`, direct `std.reduce`
(400 folds of 63 items) rose from 2.0–7.5 ms to 49.7–88.9 ms, and direct
`std.map` (300 maps of 63 items) rose from 6.4–8.1 ms to 54.6–97.2 ms.
The host was noisy; all checksums matched. In a separate five-pair
cross-language query diagnostic, medians were 825 → 815 ms before → after,
with overlapping ranges (803–858 and 781–865 ms); this workload does not
exercise the disabled optimization directly. Those query samples used an
intermediate binary with the old loop unreachable but not yet removed.

The C generator had the same last-property-name issue: for example,
`custom.map(...)` was fused as though it called `std.map`. HOF chain fusion
is disabled there too; dynamic calls now pass the cross-backend fixture,
including reassignment of `std.map`. The generated-Go fusion similarly
assumed that a std-looking alias still contained the original function; a
three-argument `std.range` repro returned a mapped list instead of the
rebound function’s `333`. That fusion is disabled as well. Three alternating
whole-process pairs of generated-Go `bench/todo04/oak/pipe.oak` (200 repetitions
on 20,000 integers) had medians 12.8 → 2,656 ms, ranges 11.3–13.9 →
2,597–2,829 ms; both printed `pipe=133346667`. This is a substantial loss on
that workload and a reason to develop a genuinely guarded replacement.

Seven alternating whole-process pairs on
`bench/macro-query` with `cc -O3 -march=native` had medians 14.2 → 19.2 ms
(ranges 13.9–14.8 and 18.8–20.0 ms), checksum identical. A five-sample run
of the full diagnostic after the bytecode and C changes gave medians 952 ms (interpreter),
835 → 849 ms (bytecode before → after), 20.9 ms (current generated C),
1.94 ms (Goose) and 2.36 ms (C++). These workloads differ in allocation and
optimization, and native startup is substantial; neither comparison establishes
a speedup over Goose or C++.

Do not re-enable an in-frame or fused path based only on a name. A future fast path
needs actual callee and helper identity guards, correct mutation and callback
argument/escape behavior, error parity, legacy bytecode compatibility and
benchmarks against the generic fallback. The broader library audit and
physical browser/GPU/platform checks remain incomplete.

## Non-escaping bridged callback frames

Interpreter-to-bytecode callbacks with fixed arity, no inner function literals,
and sufficient slab space now use a non-escaping VM locals window. The window
is initialized per call and cleared afterwards; escaping closures, variadic
callbacks, and oversized frames still use the heap path. Re-entrant callbacks
still use a separate VM. Name-based captured-variable operations and tail
calls between distinct closures of the same template are covered by regression
tests. This does not restore the unsafe HOF shortcuts or generated-Go fusion.

On one Linux x86-64 host, three alternating 200 ms Go microbenchmark pairs
(`BenchmarkBytecodeBridgedCallback`, excluding compilation and VM setup) gave:

| Callback | Before median (range) | After median (range) | Allocations before → after |
| --- | --- | --- | --- |
| fixed-arity, non-escaping | 145.6 ns (134.4–150.8) | 53.79 ns (53.69–60.51) | 2 / 80 B → 0 / 0 B |
| returns an inner closure | 216.3 ns (214.5–221.3) | 215.9 ns (204.9–227.4) | 3 / 128 B → 3 / 128 B |
| variadic | 182.2 ns (174.2–183.7) | 200.5 ns (173.5–200.9) | 3 / 120 B → 3 / 120 B |

The latter results overlap and are not evidence of a win; the small guard may
add overhead. A five-sample interleaved **whole-process** `bench/macro-query`
run, including startup, produced bytecode medians of 862.4 ms before and
861.0 ms after (ranges 782.1–880.1 and 805.2–873.3 ms). Generated C, Goose,
and C++ medians were 20.34, 1.95, and 2.51 ms, respectively. All reported
`query=666733332`. Different allocation and evaluation strategies limit those
cross-language comparisons. The callback microbenchmark is a localized win,
not a demonstrated end-to-end speedup; generated-Go's fusion regression
remains open. Results will vary with host load and compiler versions.

### Plan for recovering generated-Go HOF performance

The disabled fusion cannot be made safe merely by checking the property name
or even the final callee: module properties and helpers are mutable, source
expressions must execute once, and each map/filter/reduce phase has observable
ordering. A conservative implementation should proceed in stages:

1. Record baseline profiles and differential traces for representative chains,
   including mutable aliases, reassigned helper functions and range, live list
   growth, non-list inputs, error ordering, overflow, callback side effects,
   and callback/seed/source expressions with side effects.
2. Design exact runtime identity guards for every function/helper the fast path
   bypasses. Evaluate the original callee and arguments in their original order
   exactly once; a guard failure must dispatch those captured values normally.
   Do not read stale mirror globals or synthesize a range in place of a call.
3. Initially optimize only demonstrably pure, total callbacks and compatible
   numeric types, preserving phase order and iteration semantics. Guards must
   cover input representation, dynamic helper identity and mutations; do not
   fuse a chain whose intermediate allocations, exceptions, or callbacks are
   observable. Extend eligibility only with targeted differential tests.
4. Compare alternating baseline/candidate whole-process benchmarks, including
   short, large, and mutation-heavy cases, and check checksums on every run.
   Keep changes only when they improve relevant workloads without regressions.

No such guarded fusion is enabled by this plan. The generated-Go `pipe`
regression remains open; the callback-frame optimization above addresses a
different bytecode path and does not recover that benchmark.

## Macro definitions and real library calls

User-macro invocation now constructs the indirect Virtual call as an AST rather
than rendering and reparsing that call for every expansion. The macro body and
argument rules are unchanged by that optimization. Built-in forms can separately
be used in an `mc` body; see the [usage guide](std-macros-guide.md). The
shared `syntax-templates` module uses `ast(...)` and `fromAst(...)` to build
conditional, one-argument call, and bitmask nodes. The `comprehend(:if, ...)`
and foreign reader expanders and the `gui-color` channel generator use these
constructors; `gui-color` also quotes its shift. Each input is inserted once
per generated use, preserving the conditional's lazy branches and the library
paths' existing evaluation counts. These are compile-time syntax templates,
not runtime calls to a macro.

A five-pair alternating fresh-process comparison against an overlay of the
previous implementations found cold foreign/comprehension fixture medians of
96.0/121.6 ms (interpreter) and 101.1/125.1 ms (bytecode), baseline/candidate.
A repeated-expansion diagnostic had medians of 678.3/693.3 ms and
640.4/644.1 ms respectively. Outputs matched. These limited, noisy measurements
show a cold-start cost, not a speedup; the change is retained for simpler,
shared AST construction. Putting the quotes directly into the larger expander
modules instead added roughly 0.9–1.0 seconds in this experiment, so the
small shared module avoids most of that penalty. Results depend on host load.

For a reproducible diagnostic, build a local Magnolia CLI and run:

```sh
python3 bench/bench-macro-def-compare.py /path/to/magnolia --baseline-ref 523da8d
python3 bench/bench-macro-def-compare.py /path/to/magnolia --module gui-color --baseline-ref 2cbf8f4
```

The script marker-verifies snapshot overrides, alternates fresh processes,
checks outputs, and separates cold imports, timed calls to the real
`gui-color`/`errors` APIs, and a repeated-expansion diagnostic. It does not
measure a whole build. In one noisy Linux run of five pairs, the repeated
user-expansion medians before/after the call-AST change were 857.6/284.7 ms in
interpreter mode and 777.6/272.0 ms in bytecode mode. That diagnostic includes
parsing and rendering the input and output but excludes process startup.

For the earlier `gui-color` body migration to `comprehend(:if, ...)`, median
cold-import times were 426.0/410.7 ms for interpreter and 558.2/581.8 ms for
bytecode; timed library
call medians were 127.4/122.6 and 104.8/113.1 ms respectively. Ranges overlapped
substantially. These measurements show no reliable call-site speedup and do not
establish a general startup improvement. Snapshotting, callbacks, source parsing
and loading still make many comprehensions unsuitable for mechanical migration;
compare behavior and representative workloads before using them in hot paths.

Two additional candidates were not retained. Splitting macro expansion away
from the build-import graph had overlapping startup ranges on seven paired runs
and no consistent gain in real-library imports. Rewriting the private error
predicate's macro-body conditional with `comprehend(:if, ...)` passed the
focused errors tests but did not improve its measured call site; in one
seven-pair interpreter run, cold `errors` import medians were 350.0/370.5 ms
(baseline/candidate, ranges 328.6–379.3/332.8–409.9 ms). The ranges overlap;
this does not prove a regression, but it does not justify the migration as an
optimization either. These historical measurements predate the current AST
quotation implementation and are not performance results for it.

### Matrix scaling trial

A separate trial replaced only the inner map in `ai-linalg.matScale` with a
`comprehend(:array, ...)` for list rows, retaining `map` for other row types
and the original outer map. This is a temporary candidate, **not a retained
migration**. `test/ai-matscale-macro-parity.integration.oak` checks the real
call site against the original implementation on selected numeric, ragged,
empty and non-list cases, and checks result/input independence. It passed for
baseline and candidate in interpreter and bytecode. The retained baseline
fixture also passed in generated Go and Node. These tests do not establish
candidate parity for concurrent mutation, exceptions, or all target runtimes;
the comprehension snapshots list rows whereas the original map reads live.

Run the marker-verified, alternating snapshot comparison with:

```sh
python3 bench/bench-matscale-macro-compare.py /path/to/magnolia --samples 5
```

On one Linux run, median baseline/candidate cold import plus one call was
17.0/228.9 ms in interpreter mode and 17.3/224.9 ms in bytecode. Timed 100
calls on 4×4 matrices were 11.3/43.1 ms and 8.9/40.2 ms; timed 20 calls on
24×24 matrices were 37.9/86.5 ms and 36.6/81.9 ms. Cold times include process
startup and expansion, whereas the hot timings exclude imports and matrix
construction. All checksums matched. These focused results are not general AI
or whole-build benchmarks; both startup and the tested hot paths regressed, so
the candidate was discarded rather than changing `matScale`.

## High-cardinality group-by

The general `comprehend(:group_by, ...)` runtime now switches from scanning
output keys to a private validated key index after 16 new buckets. It retains
the previous small-group path and falls back to output-key scanning for key
spellings affected by JS identifier mangling. Callback order, shallow snapshot,
error behavior and bucket identity remain covered by regression fixtures.
The fallback preserves existing behavior; it does not solve JS key collisions.

`bench/bench-group-by.oak` contains a reference scan and compares 1,800 distinct
keys and 1,800 values in three buckets, timing grouping after imports. The
following numbers instead compare binaries built immediately before and after
the change, in an interleaved three-pair Linux run: unique-key medians
baseline/candidate were 3,253.9/38.8 ms (tree) and 3,126.1/39.3 ms
(bytecode). Three-bucket medians were 22.7/30.0 ms and
22.2/25.7 ms, with overlapping ranges and a possible small-group regression.
Checksums matched. These are targeted, noisy measurements, not a whole-program
or cross-backend speed guarantee.
