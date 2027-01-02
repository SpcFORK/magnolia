# Frontend unification: migration boundary

The goal is **one authoritative, optimized frontend**, not a fast native
frontend plus a separate Oak parser with a fallback. This is not complete.
Tree and bytecode evaluation now share the same Go parse entry point, but that
entry point still uses `token.go`/`parse.go`, while the public `syntax` API and
the builder use `syntax-tokenize.oak`/`syntax-parse.oak`.

A plausible direction is to make a single portable parser implementation the
source of truth and generate or compile it for each supported host, including
Go. Keeping the current Oak implementation as a starting point would preserve
its availability to generated programs, but feasibility, output size,
performance and bootstrap independence must be demonstrated first. Merely
wrapping the old implementations behind one facade would not unify them.

## Contracts a replacement must preserve

* Native execution performs macro preflight and expansion before native AST
  optimization; expansion loads Oak modules that themselves need parsing.
  Bootstrapping therefore cannot depend recursively on parsing itself. Persisted
  macro declarations and failure state must also keep their current behavior.
* `syntax.tokenize` provides comments, newlines, inserted commas, token values
  and byte-oriented positions; the native tokenizer consumes runes and omits
  trivia. Unicode positions, malformed inputs, shebangs and delimiter insertion
  need explicit compatibility coverage. `syntax.parseTokens` also accepts an
  existing, caller-supplied token list; it is not just a source-text wrapper.
* The public Oak AST consists of objects and includes macro declarations. The
  runtime consumes private Go node types and expands macros first. A single
  implementation needs stable output representations or lossless adapters,
  including error and source-position behavior; changing the API to hide
  discrepancies would break tooling.
* Tree and bytecode engines, builder, hints, formatting, macro expansion and
  generated JS/Go/C programs all need to use the same frontend implementation.
  A Go-only replacement or a production fallback to the old Oak parser does not
  satisfy this goal. Bootstrap artifacts must be reproducible and checked for
  drift, without requiring a second parser at normal runtime.

## Next gates

1. Expand the small compatibility samples in `test/go/frontend_consistency_test.go`
   into lossless token, AST, error, macro and position differential fixtures;
   include invalid/partial inputs and Unicode. Current samples test selected
   acceptance and behavior only and do not prove equivalence.
2. Prototype a compiled portable parser artifact, independently bootstrap it,
   and check its public token/AST adapters without changing the default path.
   Measure parse time, allocations and generated size on representative large
   sources, and validate exact behavior on all supported backends.
3. Switch both runtime and tooling to that one implementation only after those
   gates pass. Remove the old production implementation rather than silently
   falling back. Re-run full corpus, macro, hints and build regressions, then
   reassess the automatic-hints cutoff using end-to-end measurements.

No measured end-to-end improvement, complete parity, or unified frontend is
claimed by the preparatory shared native entry point.
