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

`tools/bench-library-optimizations.oak` runs the same workloads on any two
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

`tools/bench-syntax-constructors.oak` compares the old and new implementation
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

The larger `tools/bench-macro-expansion.oak` diagnostic includes parsing,
macro walking and rendering 100 forms: in four pairs, timings overlapped
substantially (tree walker 233–287 ms before and 241–264 ms after; bytecode
240–285 ms before and 246–307 ms after). Thus these measurements show a
localized win, **not** a demonstrated end-to-end speedup. Run both scripts
against baseline and changed binaries, in alternating fresh processes and with
and without `-b`, to measure on your own workload.

`tools/profile-macro-expansion.oak` separates parsing, the macro walk, and
rendering for the same workload. In a small local run parsing dominated; this
suggests that future whole-pass work should profile tokenization and parsing
before adding more constructor-specific optimizations. Stage timings vary with
host load, and the profiler is a diagnostic rather than a statistical test.

## Tokenization and parsing

`tools/profile-parser.oak` separates `syntax.tokenize` from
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
`tools/profile-parser.oak` and `tools/bench-macro-expansion.oak` against
alternating baseline and modified binaries, both normally and with `-b`.

`tools/check-tokenizer-differential.py BEFORE AFTER` compares complete token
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
