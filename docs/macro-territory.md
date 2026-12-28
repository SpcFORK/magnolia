# Built-in macro territory: scoped candidates

This is a design survey, not an announcement of implemented forms or a full
library audit. The proposed spellings below do **not** work today. The current
contracts are in [comprehensions](comprehensions.md), [built-in macros](builtin-macros.md)
and [foreign inputs](foreign-imports.md). The goal is to find capabilities
that benefit from binders, selective evaluation, or literal validation—not to
reserve names for functions or claim that syntax rewrites are faster.

## Starting point and guardrails

`comprehend` now covers list projection, indexed projection, strict zip,
flat-map, reduce and scan, plus byte-buffer projection and low-level expression
forms. List and buffer transforms eagerly snapshot inputs. Reduce and scan do
not stop on error values; filters select literal `true` only. The six other
control/data built-ins and `foreign` have their own distinct contracts.

Prefer a new `comprehend` mode over another bare macro name when it naturally
fits: bare names are reserved syntactically even when a local function has the
same name. `mc` and registered macros can override built-ins, but expansion is
not scope-aware or fully hygienic. Before adding any form, show the observable
behavior it adds over ordinary Oak and its existing library functions. A
runtime helper can be useful without being a macro.

## Ranked candidates

### 1. Short-circuiting list queries

**Proposed:** `comprehend(:some, item, source, predicate)`, `:every` with the
same shape, and `comprehend(:find_index, index, item, source, predicate)`.

Candidate contract: evaluate the source once; reject a non-list with a
`:comprehension` error; shallow-snapshot it; test from left to right and stop
calling the predicate as soon as the answer is known. Only `true` matches.
For empty input, `:some` is `false`, `:every` is `true`, and `:find_index` is
`-1`. The index is the original zero-based index. An index result avoids
conflating “not found” with a found `?` or `_`. Runtime exceptions propagate;
an error object returned by the predicate is not `true` unless a separate
error-aware form is explicitly designed.

The callback short-circuits, but snapshotting still reads the full input before
the first callback; this is not a streaming or allocation-free query. Existing
`std.find`, `std.some` and `std.every` already provide query functions, so the
reason to add these would be scoped syntax, snapshot semantics and a defined
stop point, not the existence of the operation itself. `std.find` returns an
index and observes its input during traversal; `std.some` and `std.every` use
`std.reduce`, which continues traversing the iterable. `gui-form.formHitRectKey`
is a possible later consumer, but currently has its own miss result and reads
the live list. Do not mechanically replace it or promise a GUI speedup.

### 2. Buffer queries and folds

**Proposed:** indexed `:buffer_find_index`, `:buffer_some`, `:buffer_every`,
and `:buffer_reduce` / `:buffer_scan`, mirroring the list contracts with bytes
in `0..255`. The indexed query spelling and whether indexed fold binders are
needed require a small API decision before implementation. Use distinct
identifier binders, single evaluation of source and initial expression, and
explicit empty/miss behavior.

These fill a real gap: current `:buffer` and `:buffer_indexed` always produce
a new buffer and store snapshots and projected values in temporary lists;
`:reduce` and `:scan` currently accept lists, not managed buffers. A query or
fold could avoid building a projected output, while a scan still necessarily
allocates an output sequence. If snapshot semantics are retained, it still
allocates and reads the whole input first; do not label it zero-copy, streaming,
or a memory optimization without measurement. A separate live/streaming
contract would need explicit mutation and concurrency rules.

Existing binary consumers are not all managed-buffer consumers: `bytes.oak`
encodes to integer lists and reads binary strings; `style-bake.encodeTable`
and `decodeTable` use their own serialized byte-string format. A migration
would need explicit representation conversion, exact-byte differential tests,
and an allocation benchmark; do not silently change these APIs. Generated C
buffer access lacks the native interpreter's checking, so validate source type,
length and indices before reading on every backend; do not test invalid native
memory accesses on an unchecked backend.

### 3. Explicit first-error traversal

**Proposed:** a `:try_map` and, only if needed, `:try_reduce` accepting a
well-defined `:ok`/`:error` result protocol. A successful map would return an
`:ok` containing a list; the first error would be returned unchanged and no
later callback would run. Source evaluation, snapshot timing, literal-true
filtering if offered, invalid result shapes, empty input and runtime exceptions
must be specified before implementation. In particular, test `?` and `_`
payloads: Oak object-property assignment can remove an `_` value. Do not assume
that every existing result wrapper can faithfully represent it.

This is distinct from current `:flat_map`, which stops on a non-list
projection, and current folds, which treat an error object as an accumulator.
It is also distinct from `errors.allOk`: that function accepts ordinary
non-error values and returns `{ok: true}` on success rather than an `:ok`
wrapper. `csv-files.loadChecked` and multi-stage validation are candidate
opt-in compositions; inspect their existing error identity, row ordering and
side effects before substitution. `guard` already handles one explicit result;
this proposal would add bounded per-item traversal, not implicit return from
the enclosing function or exception handling.

### 4. Bounded ranges, windows and chunks

**Proposed:** an indexed range source or a bounded `:range` comprehension,
with integer start/end/step evaluated once, half-open bounds, a rejected zero
step and an explicit iteration/allocation cap. A later window/chunk form could
specify width, stride and whether incomplete trailing windows are returned.
These must be designed separately from the existing `:repeat`, which creates
an index list and has no implicit break, and from claiming general streaming.

`std.range`, `std.window`, `std.chunk`, `ai-data.batchify` and
`ai-ml.rollingMean` already perform related jobs. Their behavior for invalid
sizes, live mutations, incomplete windows, numeric precision and allocation
must not be assumed equivalent. A macro is justified only if it adds scoped
bindings, explicit bounded validation or selective evaluation; otherwise
improve an ordinary library function. Preserve floating-point evaluation order
for any numerical rewrite, and benchmark separately from correctness.

### 5. Small, fixed-width binary layouts

Extend the existing `binary_layout`, rather than introduce another bare name,
only after separate validation of signed 8/16/32-bit fields and explicit byte
order. Keep layout size bounded at expansion time and checked at runtime;
reject out-of-range values rather than silently changing the present encoder's
contract. Test exact byte strings, truncation, extra bytes, negative boundaries,
both endiannesses and JS integer precision. Compare against `bytes.oak` and
existing format fixtures before proposing a migration.

Variable-length packets, offsets derived from untrusted data, alignment,
native pointers and platform ABI structures are separate projects. A layout
macro alone does not make them safe; it must not replace the Windows GUI's
architecture-specific native structures. Existing `foreign(:bytes, ...)`
reads a bounded byte string at runtime, not a managed buffer or a zero-copy
view, and is not a sandbox.

## Deferred: broad syntax and automatic rewriting

* A generic lazy pipeline or arbitrary iterable protocol requires a clear
  ownership, cancellation, mutation, resource-lifetime and backend story. It
  is not implied by snapshots or `with_resource`, which cannot guarantee
  cleanup on runtime exceptions.
* A general pattern-matching or exhaustive type system is beyond `match` and
  `:case`; a finite literal decision compiler is a narrower research target.
* Don't rewrite parsers, render loops, async workers, socket code, FFI or
  `std`/macro bootstrap internals merely because their loops resemble a
  comprehension. Their return conventions, live data, thread ownership,
  startup cost and import cycles can differ. See the [targeted review](library-macro-review.md).
* Scope-aware expansion, hygiene and diagnostics are enabling work: bare-name
  collisions and generated source locations affect every new macro. Any
  improvement needs compatibility and nested-expansion tests; no full hygiene
  or source-map guarantee exists today.

## Acceptance gates for an implementation

1. Specify each mode's grammar, binders, argument evaluation order, supported
   source types, snapshot/mutation behavior, empty results, error protocol,
   short-circuit point, and allocation. Bound expansion-time literal inputs.
2. Test expansion errors, collisions and nested forms; source and callbacks
   with side effects; empty and invalid inputs; `?`, `_`, mutable objects and
   first-error identity. Verify no later callbacks after a documented stop.
3. Compare interpreter, direct bytecode, generated MGB, Virtual tree-walk,
   Virtual bytecode and standalone bytecode with required globals, plus Node,
   generated Go and generated C where supported. Check JS in the browser-like
   VM and separately in a real browser when available; a Node VM is not a
   browser, canvas, or GPU test. WASM/Virtual and JS integer limits differ
   from MGB/native; test each target rather than assuming parity.
4. Keep new APIs additive. Before changing a library call site, run behavior
   differential tests for its actual input domain and benchmark representative
   startup, memory and hot-path workloads. Do not infer a speedup from syntax.

**Recommended next slice:** specify and implement the list short-circuit
queries and managed-buffer counterparts, with cross-backend mutation and
short-circuit fixtures. Then choose a single explicit result protocol for
error-aware traversal before adding `:try_*` forms.
