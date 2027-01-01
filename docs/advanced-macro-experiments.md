# Advanced macro experiments

These are stress tests and design directions for Magnolia's experimental
macros—not claims that Magnolia already implements every facility below.
Macros run during source expansion; they are not a sandbox, full static type
system, complete hygiene system, or automatic guarantee of stack safety.

## Implemented example: finite state machine

`samples/macro-state-machine.oak` defines and uses:

```oak
machine := state_machine('closed', ['closed', 'open', 'locked'], [
    ['closed', 'open', 'open']
    ['open', 'close', 'closed']
    ['closed', 'lock', 'locked']
    ['locked', 'unlock', 'closed']
])
next := machine.step(machine.initial, 'open') // 'open'
```

The macro validates literal inputs at expansion time, checks duplicate states
and `(state, event)` pairs, rejects unresolved references, and emits a flat
runtime decision function. An unknown transition returns the original state.
It allows 1–16 states, 0–64 transitions and names of 1–32 lowercase ASCII
letters, digits or underscores. Those restrictions also ensure names inserted
into generated source cannot escape a string literal. This is a finite
sample, not a general state-machine library: it does not infer reachability,
perform minimization, schedule events, or model concurrency.

The example deliberately keeps its `mc` declaration in the same source
module: arbitrary user-defined macros are not currently imported as exports.
`TestAdvancedMacroStateMachine` exercises boundaries, duplicate and malformed
inputs, macro composition, module imports, Virtual tree-walk/bytecode, compiled
Go/C and JS. It builds JS for Node; browser runs are separate validation.

## Scoped forms for macro authors and runtime code

`let_value`, `if_present`, `tap_value` and `recover_result` can be used in
ordinary programs and inside `mc` bodies. They provide one-evaluation bindings,
null-aware branching, explicit side effects and recovery from result values;
see [built-in macros](builtin-macros.md) and `samples/macro-bindings.oak`.
They do not infer types, guarantee hygiene or catch runtime exceptions.

## More challenging candidates

1. **Binary layout compiler.** Generate non-cryptographic packet or file
   encoders/decoders from fixed-width fields, byte order, lengths and version
   tags. Reject overlaps and arithmetic overflow; bounds-check every read and
   write. Test malformed buffers, both byte orders and backend integer limits.
2. **Finite-pattern decision compiler.** Given an explicitly enumerated domain,
   reject overlapping or missing cases and generate a decision tree. Evaluate
   the scrutinee and each guard exactly once; include side-effecting guards,
   nested bindings and a fallback branch in tests. General exhaustiveness
   checking would require information the current macro system does not have.
3. **Dependency-graph workflow generator.** Validate named stages and edges,
   detect cycles at expansion time and emit a deterministic topological runner
   with explicit result/error propagation. Test cycles, diamonds, duplicate
   names, stable ordering and a failing middle stage. Parallelism and retries
   should be explicit runtime policies, not inferred from the graph.
4. **Component schema and entity factory.** Validate component names, required
   fields and dependencies, then generate builders and validators for component
   records. Test missing and duplicate components, defaults, conflicting names,
   and interoperability with an actual ECS. A record alone is not an ECS.
5. **Incremental transformation graph.** Generate invalidation and recompute
   code for a declared acyclic dependency graph. Exercise diamonds, repeated
   updates, equality rules, error propagation and deterministic ordering;
   prevent hidden mutation and unexpected repeated callbacks.
6. **Native-call adapter generator.** Generate narrowly typed wrappers for a
   declared host API with explicit ownership, result checks and cleanup. Test
   against a real native fixture on each supported OS. Pointers and foreign
   calls remain unsafe; a macro cannot establish ABI or memory safety by itself.
7. **Expansion diagnostics and source maps.** Track generated nodes back to
   macro call sites, including nested expansions. Test error locations, nested
   macro stacks and unchanged source. The current source-rendering path can
   lose original positions, so generated traces should not be treated as a
   complete provenance map.

For any candidate, test ordinary interpreter and bytecode, the builder,
Virtual tree-walk and bytecode, and the executable target backends separately.
Compare evaluation order, short-circuit behavior, side effects, scope collisions,
invalid input diagnostics and bounded expansion. Avoid claiming platform parity
from cross-compilation or emitted WAT alone.
