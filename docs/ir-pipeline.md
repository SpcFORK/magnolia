# The Magnolia IR pipeline — named stages

> **Historical design map, not a completed semantic contract.** Native and
> Oak tooling still use different frontends; see [frontend unification](frontend-unification.md).
> MIR's finite shape/union approximations are not Plum's recursive structural
> type equivalence, stage naming does not make passes read-only, and neither
> matching names nor emitting code establishes parity or a speedup. See the
> [language competitive review](language-competitive-review.md).

Plum (Marcel Garus) names every compiler stage — Ilt→Ast→Egg→Yogurt→Waffle→
Ground — so each transformation is legible, testable, and citable. Magnolia
has analogous pieces, though their representations and guarantees differ.
This document proposes vocabulary for the self-hosted bundle pipeline
(`lib/build.oak` and friends) and its overlapping engine paths.

## Stages

| # | Name | Input → Output | Lives in | Notes |
|---|------|----------------|----------|-------|
| 1 | **Seed** | source text → token stream | Go tokenizer (`token.go`) / Oak `syntax.parse` front half | the 74M-small-allocs hotspot; Go-side tokenizer is tier-2 work |
| 2 | **Ast** | tokens → AST node schema | `syntax.parse` (engine) / `lib/syntax.oak` + `lib/Virtual.oak` (self-hosted, `vm.parse`) | related Oak AST object nodes; native Go nodes and frontend semantics differ |
| 3 | **Macro** | Ast → Ast (user rewrites) | `lib/syntax-macros.oak` `macroDefs` + `lib/build-imports.oak` `expandModuleMacros`, applied by `Virtual.expand` at bundle time | compile-time; defs stripped after expansion; Rust hygiene is the open item |
| 4 | **Bundle** | module Asts → one bundle tree | `lib/build.oak` `runOak` (import walk, VFS, rename-keyed `formatIdent`) | statically analyzed imports; also collects the doc/docstring-tag surface |
| 5 | **Mir** | bundle Ast → typed SSA regions | `lib/mir.oak` (`analyze`): mutability → types → fusion → regions | finite shape/union approximations; not Plum recursive-type equivalence |
| 6 | **Fold** | Mir → fewer identical functions | `foldIdentical` in optimize.go (AST tier) + `lib/editbinary.oak` `foldAt` (binary tier, bounded scan) — reset loss repaid | the LTO answer; `make selfopt` chains it |
| 7 | **Ground** (backend split) | bundle/Mir → target | `renderJSBundle` (JS), `renderCBundle` (`--c`, C11), `renderBinBundle` (`--bin` bytecode → `EvalBytecode`), JVM/class pipeline | engine eval is Ast→Value directly; backends lower from Bundle/Mir |

## Desired stage contracts, not guarantees

- Define when passes borrow or mutate input and test those contracts.
- Keep outputs inspectable or re-parseable where applicable; AST objects,
  `mir.analyze` and emitted source/bytes are existing starting points.
- Preserve file/position provenance and typed errors where possible, with
  explicit tests; not all stages currently meet a uniform diagnostic contract.

## Where new work attaches

- **Structural/recursive types**: extends Mir pass 2's lattice from the
  eight primitive tycons to named/union/recursive types (Plum Egg/Yogurt
  analog); soundness and integration with optimizations require validation.
- **Comptime eval**: a Macro-stage sibling: value-based overloading runs
  bundle-time evaluation over Ast (Plum's comptime, C++ constexpr analog).
- **Frozen bytecode**: Ground's `--bin` output becomes a Seed-stage input —
  `EvalBytecode` skips stages 1–5 entirely (the frozen-module cache).
- **Parse-once cache**: memoizes stage 1+2 across consumers (hints, gate,
  imports) keyed by path+hash.
- **Quote/quasiquote (P1, shipped)**: `syntax.quote(src)` + `syntax.quasi(tmpl,
  bindings)` in syntax-macros — template ASTs with `unquote(name)` holes
  substituted as literal nodes (comptime.litOf); unbound holes stay inert.
  P2 = grammar-level reader syntax.
- **Result chaining (shipped)**: `errors.andThen`/`errors.mapErr` provide
  explicit result-value composition. They are not Rust `?` syntax or a
  function-level early-return mechanism.
- **Tasks-as-data (shipped via the wasm/runtime line)**: engine-owned
  registries (`___runtime_chans/files/sockets`, `runtime.proc/channels/files/
  sockets` facades, drop/close ops) — spawned units are inspectable records.
- **fn param kinds (`^`/`&`)**: P2 — needs parseParamList grammar + assignment
  semantics in Mir pass 1 (mutability) and Fold; not yet attached.
- **Go tier-2**: see docs/perf-tier2-go-host.md (tokenizer/lock traffic/host
  primitives; ___runtime_* surface now spans files/chans/sockets/jit/wasm).
