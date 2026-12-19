# The Magnolia IR pipeline — named stages

Plum (Marcel Garus) names every compiler stage — Ilt→Ast→Egg→Yogurt→Waffle→
Ground — so each transformation is legible, testable, and citable. Magnolia
already HAS the stages; they only lacked names. This document fixes the
vocabulary for the self-hosted bundle pipeline (lib/build.oak and friends),
matching the engine's own parse→eval path where they overlap.

## Stages

| # | Name | Input → Output | Lives in | Notes |
|---|------|----------------|----------|-------|
| 1 | **Seed** | source text → token stream | Go tokenizer (`token.go`) / Oak `syntax.parse` front half | the 74M-small-allocs hotspot; Go-side tokenizer is tier-2 work |
| 2 | **Ast** | tokens → AST node schema | `syntax.parse` (engine) / `lib/syntax.oak` + `lib/Virtual.oak` (self-hosted, `vm.parse`) | one node schema everywhere: `:function/:block/:binary/:assignment/:identifier/:fnCall/:ifExpr/:ifBranch/:propertyAccess/:list/:object/:int/:float/:bool/:string/:atom/:null` |
| 3 | **Macro** | Ast → Ast (user rewrites) | `lib/syntax-macros.oak` `macroDefs` + `lib/build-imports.oak` `expandModuleMacros`, applied by `Virtual.expand` at bundle time | compile-time; defs stripped after expansion; Rust hygiene is the open item |
| 4 | **Bundle** | module Asts → one bundle tree | `lib/build.oak` `runOak` (import walk, VFS, rename-keyed `formatIdent`) | statically analyzed imports; also collects the doc/docstring-tag surface |
| 5 | **Mir** | bundle Ast → typed SSA regions | `lib/mir.oak` (`analyze`): mutability → types → fusion → regions | the SubrtOpt evidence base; typed slots come from the Plum structural-types steal |
| 6 | **Fold** | Mir → fewer identical functions | `foldIdentical` in optimize.go (AST tier) + `lib/editbinary.oak` `foldAt` (binary tier, bounded scan) — reset loss repaid | the LTO answer; `make selfopt` chains it |
| 7 | **Ground** (backend split) | bundle/Mir → target | `renderJSBundle` (JS), `renderCBundle` (`--c`, C11), `renderBinBundle` (`--bin` bytecode → `EvalBytecode`), JVM/class pipeline | engine eval is Ast→Value directly; backends lower from Bundle/Mir |

## Rules the names enforce

- Every stage is **read-only over its input** (Mir passes already are; Macro
  returns new nodes or source text).
- A stage's output must be **re-parseable or inspectable** — Ast is data
  (Virtual AST-as-data), Mir exports `analyze`, Ground emits text/bytes.
- Diagnostics carry `(file, pos)` from the earliest stage that can see the
  problem, and every error VALUE carries a typed `kind` (see errorkind.go,
  lib/errors.oak).

## Where new work attaches

- **Structural/recursive types**: extends Mir pass 2's lattice from the
  eight primitive tycons to named/union/recursive types (Plum Egg/Yogurt
  analog) — feeds typed SubrtOpt slots and Rust-grade match.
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
- **?-propagation (shipped)**: `errors.andThen`/`errors.mapErr` — Rust `expr?`
  early-return semantics over the typed-error value protocol (short-circuit
  chains with `|>`, re-kind on bubble). No Rust backend exists; this is the
  language-level equivalent.
- **Tasks-as-data (shipped via the wasm/runtime line)**: engine-owned
  registries (`___runtime_chans/files/sockets`, `runtime.proc/channels/files/
  sockets` facades, drop/close ops) — spawned units are inspectable records.
- **fn param kinds (`^`/`&`)**: P2 — needs parseParamList grammar + assignment
  semantics in Mir pass 1 (mutability) and Fold; not yet attached.
- **Go tier-2**: see docs/perf-tier2-go-host.md (tokenizer/lock traffic/host
  primitives; ___runtime_* surface now spans files/chans/sockets/jit/wasm).
