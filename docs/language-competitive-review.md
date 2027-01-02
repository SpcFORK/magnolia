# Magnolia language gap review: correctness before competitive claims

This review addresses the language/runtime/compiler as a whole, not just the
canvas browser. It compares specific ideas and observed Magnolia paths; it is
not an assertion that all Magnolia targets or competitor programs are supported.
The Voxel project here is [Voxellius/Voxel](https://github.com/Voxellius/Voxel),
a language and VxC runtime, **not** the unrelated `voxel-land` terrain plugin.
The Voxel source inspected was commit `4c6a4d074f3839f8a2cb066cf87dbc166ea0a67f`.

## What we are missing or misusing

| Area | Competitor observation | Magnolia evidence and correction | Next gate |
| --- | --- | --- | --- |
| Language boundaries | Voxel documents a compiler, runtime, bytecode, tests, eager/short-circuit operators and [different byte and character string operations](https://github.com/Voxellius/Voxel/blob/4c6a4d074f3839f8a2cb066cf87dbc166ea0a67f/docs/en/voxel/strings.md). | `voxel-tokenize`, `voxel-parse`, `ast-voxel` and `voxel-runtime` provide partial translation, **not** a VxC VM. The prior byte-based `length`, indexing and substring did not meet the documented valid-UTF-8 behavior. `conformance-voxel-unicode` now checks a small subset; reverse/cut/pad remain byte-oriented and invalid-byte behavior is Magnolia-specific. | Run a pinned upstream source/expected-output corpus, not just AST snapshots. Track float32, aliasing, exception propagation, prototype order, module loading and bytes/buffers separately. |
| Optimization and side effects | [Voxel describes DCE](https://github.com/Voxellius/Voxel/tree/4c6a4d074f3839f8a2cb066cf87dbc166ea0a67f) that retains observable effects, including possible getter calls. | Magnolia's `ast-optimize` folds and removes some branches; it is not evidence of equivalent whole-program Voxel tree shaking. `test/conformance-c-computed-call.test.oak` exposed a C emitter failure for computed callable members; a targeted fix now evaluates the base, key, lookup and arguments in order. `conformance-c-null-binding` covers a separate identifier-vs-literal defect. | Maintain mutation, getter/callback, shadowing, error and evaluation-order oracles for optimized **and** unoptimized native, bytecode, JS, Go and C paths before broadening any purity assumptions. |
| Typed reasoning | [Plum's recursive structural-type article](https://marcelgarus.dev/plum-types) explains equivalence with finite traversal of pairs of type positions, including recursive references. | `mir.oak` has useful finite shape, capped-union and self-reference approximations. Calling those a Plum-equivalent type system would overstate them: no general recursive type-equivalence or soundness proof follows. Named pipeline stages are labels, not proof. | Introduce a bounded, explicit type-graph equivalence corpus, diagnostics and conservative unknowns before using recursive type results to eliminate runtime checks. Avoid assuming string labels prove equivalence. |
| Macros and generated code | [Rust's macro reference](https://doc.rust-lang.org/reference/macros-by-example.html) specifies syntax matching, fragment kinds and scope behavior. | Magnolia has useful AST construction, `ast`/`fromAst`, control and collection forms, but built-in matching is syntactic and macro expansion is not hygienic. `with_resource` cannot guarantee cleanup on errors/crashes. The prior `match` helper could convert `_` to null through an object field; it now returns the selected value directly and stops scanning. | Add explicit binding identities / fresh-name ownership, expansion provenance, negative capture and evaluation-order tests. Do not label best-effort renaming as hygiene. |
| Performance and memory | [Goose](https://github.com/aardappel/goose) attributes its reported benchmark results to an integrated static lifetime/data-stack model, inline layouts and destination construction. These claims describe Goose's workloads, not Magnolia's results. | Magnolia's dynamic aliases and runtime representations do not automatically inherit Goose's lifetime proofs or layout guarantees. Historical tables have normalization issues documented in `closeout-performance.md`; M5 remained open in that recorded run. No current Goose/Plum/Voxel head-to-head was run here. | Profile representative code; establish alias, escape, exception and backend proofs; use guarded fast paths with boxed fallback. Benchmark compilation separately, measure allocations/retained memory, and report variance and matched work. |
| Portable text | [Go specifies UTF-8 source text and code points](https://go.dev/ref/spec#Source_code_representation); source code points are not the same as bytes or grapheme clusters. | Oak strings remain byte-oriented; the new `unicode-utf8-index` explicitly maps valid UTF-8 to byte offsets and treats each malformed byte as a unit. This is a library operation, not a silent language-wide string semantic change. | Differential-test invalid and supplementary characters; specify source positions, normalization and byte/code-point/grapheme APIs separately. Avoid silently changing existing byte consumers. |
| Backend contracts | Language feature lists do not guarantee that all implementations preserve evaluation order, aliasing and errors. | `frontend-unification.md` records separate Go and Oak frontends. C and Go still have documented specialization and semantic gaps. A syntax facade or code generator is not a unified frontend or a validated backend. | Expand negative and randomized differential fixtures, compare error class/evaluation counts, and require generated programs to compile **and execute** on named targets. |

## Useful opportunities beyond a competitor checklist

1. **Explainable guarded optimization:** expose why a fast path was accepted or
   rejected, with a machine-readable binding/effect/alias reason and the
   fallback that remains. This connects diagnostics, optimizer correctness
   and profiling without pretending dynamic values are statically owned.
2. **Portable semantic manifests:** let an application declare required numeric,
   Unicode, scheduling, I/O and backend features, then check those requirements
   against *tested* capability records. Distinguish compilation from execution,
   optional platform bindings from promises, and unsupported from untested.
3. **Macro expansion provenance:** retain call-site and introduced-binding
   origins through AST rewrites and backends. Add capture diagnostics before
   attempting automatic hygiene; source spelling alone is not identity.
4. **Compact programs with effect proofs:** benchmark bytecode/bundle size,
   startup and peak memory independently. Experiment with dependency pruning
   only when initialization order, getters, exceptions and dynamic lookups are
   accounted for; code-size wins must not change observable behavior.
5. **Shared text indexing:** reuse explicit UTF-8 boundaries for editors,
   foreign language adapters and diagnostics while preserving byte offsets at
   the existing Oak API boundary. Cache only against immutable snapshots or
   explicit mutation generations; Oak strings can be mutable.

These are proposals and test gates, not completed features or parity claims.
The browser's optional Voxel adapter is a declarative DOM-mutation subset, not
an implementation of VxC, Voxel's standard library, or general JavaScript.

## A measured local dispatch change

`bench/bench-match-dispatch.py BEFORE AFTER --samples 5 --iterations 400`
alternated two already-built binaries with `GOMAXPROCS=1` on one shared Linux
x86-64 Intel Xeon host (Go 1.26.6). The fixture builds 64 literal cases once,
checks every output, and times complete processes including startup, module
loading, spreading, loop and callback work. Before/after medians in ms
(min–max), first/middle/last/missing case respectively:

| Mode | First | Middle | Last | Missing |
| --- | --- | --- | --- | --- |
| Tree before | 169.46 (126.24–277.50) | 156.11 (152.89–207.45) | 195.37 (177.79–212.91) | 171.68 (147.67–219.78) |
| Tree after | 12.30 (10.30–20.60) | 60.51 (44.78–75.17) | 77.38 (64.96–92.66) | 75.05 (58.06–82.65) |
| Bytecode before | 169.35 (129.88–202.63) | 192.85 (161.68–234.73) | 208.63 (128.65–264.07) | 150.13 (143.87–199.62) |
| Bytecode after | 25.84 (23.01–26.91) | 63.69 (53.40–75.10) | 112.91 (99.05–140.37) | 72.72 (70.82–105.11) |

The sample ranges show substantial shared-host noise. This is one helper
microbenchmark, not a general VM, application or cross-language speedup, and
is not the M5 workload ledger. The before/after binaries' SHA-256 digests are
`6d59711d7bbcf09785293d3185820eba6b37024e29e8e30fda870e5e0d9f8b42`
and `64b6d843a1018ec95c32d548ebefef59e14e505c9ea90334486c38cbe0acef65`.

### UTF-8 indexing: measured scope and remaining risk

A second same-host bytecode microbenchmark used
`python3 bench/bench-voxel-utf8.py BEFORE AFTER` (three alternating samples,
`GOMAXPROCS=1`). It checks ten calls on a 1,001-code-point string, including
whole-process startup, module loading and input construction. Median ms
(min–max): first-character index **160.28 (127.12–160.67) before**, **14.94
(14.51–18.78) after**; character length **169.36 (158.95–179.19) before**,
**157.80 (144.88–166.30) after**. This demonstrates less work for this
particular early index, not a general text speedup; length still scans the
whole input and the ranges overlap. We did not measure memory allocation.

The before and after binaries respectively had SHA-256
`64b6d843a1018ec95c32d548ebefef59e14e505c9ea90334486c38cbe0acef65` and
`89a49861c5361dc973020a375c9cf3788cd3d20db7073b2a2993cea21d282f50`. The latter embeds changes
to `unicode-utf8-index` and `voxel-runtime`; binaries embed their libraries.

The registered `unicode-utf8-index` Oak suite checks 166 deterministic valid
and arbitrary-byte vectors for count, offsets and a span on native, bytecode,
JS, Go and C, using expected values precomputed with a Python strict decoder. `conformance-voxel-unicode-long` additionally
completed 30,001 code points on those five backends in this environment. Those
are bounded tests, not a proof of stack safety or a guarantee for larger input;
scans recurse and substring still allocates a full boundary list. The oracle's
malformed-byte policy is explicitly Magnolia's, not an upstream Voxel claim.

For a wider family-by-family review and a fresh local speed, memory, source-size
and artifact-size snapshot, see [language landscape](language-landscape.md).

For C indirect-call correctness, its measured performance cost, and the scoped
spread-argument memory fix, see [C backend safety](c-backend-safety.md).
