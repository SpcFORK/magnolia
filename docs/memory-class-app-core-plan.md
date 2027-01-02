# Memory, classes, and a Magnolia app core: evidence and plan

Status: **staged implementation and design**. The optional lifecycle and
resource scope and event-bus, GUI event, UI subtree and worker latest-lane
adapters exist; the broader proposed runtime, rendering stack and library
integrations do not. See [app-core](app-core.md)
for the implemented contract. The main README is intentionally unchanged.
This plan builds on the existing
[support matrix](support-matrix.md), [cost laboratory](../bench/cost/README.md)
and [optimization closeout](optimization-closeout.md).

## What exists today

- The native executable embeds the `lib` source tree and command sources
  (`lib.go`, `command.go`). There are currently 325 Oak files under `lib/`.
  Embedded file size, RSS, live heap and cumulative allocation are **different
  quantities**: carrying source bytes in a binary is not the same as parsing
  every library into live objects.
- `GUI.oak` eagerly imports many platform, renderer, input and media modules.
  This is a concrete candidate for an import-graph/retained-heap investigation;
  do not assume all GUI users need all of those modules. Import order, module
  singleton state and initialization side effects are observable.
- `cs` is already Magnolia's one class construct. It constructs the result of
  a body, which can be an object, scalar, list or null; a class with parents
  merges parent objects and its own object. Methods can close over constructor
  state. Static members live on the class. Instances are not generally tagged
  class objects: `csof` compares classes/class names, not arbitrary instances.
  See `eval.go`, `bytecode.go` and `test/class.test.oak`.
- Objects are mutable and aliasable; class inheritance, closures, evaluation
  order, computed keys, and objects escaping into generic code constrain layout
  optimizations. Generated Go, C, JavaScript, the native tree walker, and the
  VM have separate implementations and are not generally interchangeable.
- Existing building blocks include `ui-core`'s retained state and DrawList,
  `ui-sdk`'s mirror/operations, `animation`'s bounded deterministic tracks,
  `async-event-bus`, `worker`, `GUI` and several independent asset/rendering
  libraries. They have different lifetimes and capabilities; a new facade
  cannot honestly make them one system without explicit adapters.

## Measuring bloat without confusing the numbers

`tools/measure-memory.py BINARY` runs fresh CLI processes for an empty program,
10,000 retained object rows, equivalent class rows, rows with capturing methods,
and an import-only `GUI` case, on tree and bytecode. It verifies **every**
program's output and process exit and reports:

1. executable file bytes and SHA-256;
2. peak RSS of the measured native process via a small C supervisor and
   `wait4` (Linux/macOS; a host C compiler is required);
3. `MAGSTAT` lifetime allocated bytes and allocation count; and
4. Go `HeapAlloc` when the program returns, **without a forced collection**.

Example:

```sh
go build -o /tmp/magnolia-memory .
python3 tools/measure-memory.py /tmp/magnolia-memory \
  --count 10000 --runs 3 --output /tmp/magnolia-memory.json
python3 -m unittest discover -s test/tooling -p 'test_measure_memory.py' -v
```

The small supervisor forks the measured child *after* it has exec'd; on Linux,
waiting directly on Python's forked child can include the much larger Python
launcher high-water mark. A regression test specifically covers this trap.
RSS includes the native runtime, startup and shared/resident pages; it does
not include descendant-process, browser, driver or GPU memory. Exit `HeapAlloc`
can include unreachable objects awaiting GC; it is **not retained live heap**.
`TotalAlloc` is cumulative churn, not peak memory. These figures include
parsing, initialization, list storage and loop work, not isolated class costs.
The GUI fixture only imports the module; it creates no real window or GPU
context. Runs use `GOMAXPROCS=1`, preserve and record Go GC environment
variables, and do not pin CPU or clear OS caches. Keep raw JSON and binaries
outside Git; compare matching hashes, fixtures, Go version, host and workloads.

### Initial local sample

On one Linux x86-64 host, Go 1.26.0, the unstripped CLI was 17,577,784 bytes
(16.76 MiB; SHA-256
`ae2154261bf4b209dac95b2df376829b10cac97745f95986b7631a8ad3ebe5ea`).
The checkout had a substantial dirty worktree; this identifies the actual
binary, not a clean commit build. The 325 `lib/*.oak`-tree files totaled
4,545,736 logical bytes (about 4.34 MiB), not a measurement of live memory.
Three fresh processes per combination, 10,000 rows where applicable; numbers
below are MiB, median (range):

| Fixture | Engine | Peak RSS | Lifetime allocated |
|---|---|---:|---:|
| empty | tree | 10.9 (10.9–10.9) | 1.8 (1.8–1.9) |
| empty | bytecode | 10.8 (10.8–10.9) | 2.9 (2.9–2.9) |
| objects | tree | 19.5 (18.6–19.8) | 13.4 (13.4–13.4) |
| objects | bytecode | 15.1 (15.0–15.1) | 6.8 (6.8–6.8) |
| classes | tree | 20.4 (19.9–21.0) | 18.9 (18.9–18.9) |
| classes | bytecode | 15.1 (15.0–15.2) | 6.8 (6.8–6.8) |
| class methods | tree | 24.6 (23.8–26.3) | 20.2 (20.2–20.2) |
| class methods | bytecode | 16.4 (16.4–16.6) | 8.0 (8.0–8.0) |
| GUI import only | tree | 103.0 (93.9–103.6) | 201.3 (201.3–201.3) |
| GUI import only | bytecode | 97.9 (96.1–98.7) | 202.4 (202.4–202.4) |

The class and object cases produce the same selected field values, but this
is not proof they are equivalent for all uses. In this workload, tree-walker
class construction and captured methods increase allocation, while bytecode
plain classes are close to objects; this suggests profiling those paths rather
than assuming a universal per-instance cost. The GUI import is the clearest
startup/memory lead in this small sample, not evidence about a live GUI frame.
No latency comparison or general memory ceiling is established. The raw report
was written to ignored `tmp/memory-baseline-corrected.json`; regenerate it if
the temporary workspace is gone. `GOGC`, `GOMEMLIMIT`, and `GODEBUG` were unset.

For useful memory budgets, add a separate retained-heap experiment holding the
same root graph across a forced GC, a heap profile with allocation sampling,
idle/windowed application RSS, GPU allocations, browser heap, and repeated
mount/unmount soak tests. Report the median **and range**, input sizes, peak,
retained, cumulative bytes, object counts, time, platform, and correctness
oracles. Measure default and stripped builds separately. Avoid timing claims
while other jobs run, and do not use `-s -w` size reductions as a substitute
for runtime or retained-memory measurements.

## External review: transferable ideas, not imported implementations

The following are upstream observations at pinned revisions. No upstream
source or dependencies were copied into Magnolia in this work. README
performance/coverage claims are upstream claims, not independently verified.
Licenses and their bundled third-party notices must be reviewed before copying
code, assets, formats, or binaries.

| Project | Observed design | Magnolia opportunity | Boundary |
|---|---|---|---|
| [Wujie](https://github.com/Tencent/wujie/tree/8932b1709353657bfe3b018219aed58d93e4c8a0): [lifecycle](https://github.com/Tencent/wujie/blob/8932b1709353657bfe3b018219aed58d93e4c8a0/docs/en/guide/lifecycle.md), [sandbox](https://github.com/Tencent/wujie/blob/8932b1709353657bfe3b018219aed58d93e4c8a0/packages/wujie-core/src/sandbox.ts) | Explicit mount/unmount/activation hooks, app-scoped event tracking and cleanup; browser Shadow DOM and iframe composition. | App-scoped lifetime, event registration, cleanup and pluggable host interfaces. | Same-origin iframe and shadow styling are **not** a security boundary against untrusted code. Magnolia's macros/FFI are not sandboxed. Wujie's MIT license includes third-party notices. |
| [libpag](https://github.com/Tencent/libpag/tree/03411f11c3fb4aab5107ef512fe7249cc3162ec3): [API](https://github.com/Tencent/libpag/blob/03411f11c3fb4aab5107ef512fe7249cc3162ec3/include/pag/pag.h) | Editable animation compositions/layers, assets, surfaces and playback; vector/raster combinations and authoring/measurement tooling. | A bounded, editable timeline and composition layer atop Magnolia's existing animation and drawing primitives; deterministic seek and offline inspection. | Existing `animation.oak` is scalar/keyframe work, **not PAG compatibility**, an After Effects exporter, or full graphics/video support. libpag is Apache-2.0 with listed third-party components. |
| [TGFX](https://github.com/Tencent/tgfx/tree/b8ad3f6743c4bf04b25e96589dfef2ad3a8fa1d8): [Surface](https://github.com/Tencent/tgfx/blob/b8ad3f6743c4bf04b25e96589dfef2ad3a8fa1d8/include/tgfx/core/Surface.h), [DisplayList](https://github.com/Tencent/tgfx/blob/b8ad3f6743c4bf04b25e96589dfef2ad3a8fa1d8/include/tgfx/layers/DisplayList.h) | Explicit surface ownership, retained layers, caches, rendering backends and resource/thread constraints. | A small backend-neutral display-list contract, scoped surface ownership, CPU reference rendering, per-resource budgets and observable fallback. | A DrawList abstraction alone is not a GPU renderer, text shaper, or platform support. TGFX is BSD-3-Clause with listed third-party components. |

## One class construct for records and variants

The goal is one user-facing `cs`, not a mandatory second struct or enum
keyword. The **current** construct must keep its existing behavior. Start by
specifying and testing the following as opt-in conventions and analysis,
not retroactively changing all instances:

1. **Record-like classes:** constructor-declared fields, optional defaults and
   validation, explicit serialization schema, and shared methods that can
   operate on an instance without allocating a closure per instance. Dynamic
   fields, deletion, aliasing, mutation and reflection still need a generic
   fallback. Value-copy semantics must be explicit; existing objects alias.
2. **Variant-like classes:** a named family of named cases with stable tags,
   optional payloads, construction helpers, and a `match`/visitor convention.
   An analyzer may warn about missing cases when the family is provably closed;
   dynamic Oak cannot be advertised as exhaustively checked in general. A
   class may return a non-object today, so **do not** silently attach tags to
   all class results or reinterpret `csof` as instance membership.
3. **Method dispatch and inheritance:** distinguish per-instance capture from
   class-shared operations; document parent ordering and collisions; do not
   replace closure capture with `self` unless analysis proves equivalence.
   Provide capability-style composition to avoid inheritance for every reuse.
4. **Fast representations:** profile constructor scopes, maps, closures,
   string-key boxing and parent merges. Prototype fixed-shape slots only under
   proven layout/escape guards with generic deoptimization when fields change,
   identity is observed, values escape or a backend cannot preserve semantics.
   Keep an opt-out/ablation and an oracle. A packed column store is an explicit
   specialized API, not the implicit representation of every class.
5. **Conformance first:** independent tests for identity, wildcard/equality,
   mutation/aliases, missing/deleted fields, computed keys, closure capture,
   parent ordering, static members, scalar-returning constructors, recursion,
   serialization and error/side-effect order. Exercise tree/VM/JS/Go/C and
   optimized/unoptimized builds; compare with explicit oracles, not only each
   other. Cross-platform and real workloads remain separate gates.

`test/conformance/class_value_semantics.oak` now pins selected scalar and
variadic constructors, aliasing, closure capture, dynamic field deletion, parent
merge precedence and `csof` behavior across backends. It is a starting oracle,
not the complete differential suite above. Hints suggested extracting the
inline object from `Record`; it remains inline because that constructor form is
part of the behavior this fixture is intended to cover. The suggested extraction
would change the test shape rather than establish equivalence.

Any new class annotation, layout switch, instance type test or variant API
needs a written compatibility proposal and executable tests before becoming
syntax. There is no claim of a zero-cost class or existing enum exhaustiveness.

## App core architecture (Magnolia-owned)

The first optional `app-core` scope has no GUI import or ambient app singleton;
`app-core-events` and `app-core-ui` are separate, opt-in adapters. Its actual state,
ownership, error and single-lane limits are specified in [app-core](app-core.md).
The following broader capabilities remain design concepts, not an existing API.
Build them through explicit adapters rather than copying Wujie, PAG or TGFX:

- **App context:** caller-provided clock, event/scheduler interface, services,
  diagnostics and budgets. Capabilities are explicit objects, not implicit
  access to host files, network, subprocesses or native pointers.
- **Lifetime scope:** own handles and cleanup callbacks; deterministic reverse
  release order, idempotence, explicit transfer/borrowing, bounded registries,
  and observable cleanup errors. First specify what happens when registration,
  a callback or cleanup fails or re-enters the core. Magnolia error *values*
  and abrupt runtime failures differ; do not promise exception recovery that
  the language cannot provide. Tests must include partial initialization and
  cleanup that itself fails.
- **Lifecycle:** define legal transitions, repeated calls and ordering before
  coding: create → mount → active ↔ suspended → unmount → disposed, plus
  failure/rollback. Hook invocation is synchronous and single-owner initially;
  an adapter must marshal browser/UI-thread work. No unbounded keep-alive.
- **Events and extensions:** scoped subscriptions, stable unsubscribe tokens,
  bounded queues, order/reentrancy semantics, versioned adapter contracts,
  duplicate-name errors, explicit capability requirements, and deterministic
  teardown. Reuse the event bus only where its exact sync/async behavior fits.
- **Render/animation services:** separate a composition/timeline model from
  a surface and presenter. Reuse `animation`, `ui-core`, DrawList and existing
  CPU paths first; add asset/image/scene adapters behind feature detection.
  Cache keys, invalidation, eviction and memory budgets are part of the API.
  No GPU acceleration is claimed until actual target execution is measured.
- **Diagnostics:** expose owned resource counts/bytes, cache hit/eviction,
  frame/timeline costs, requested vs actual backend and unsupported operations.
  Inject a fake clock and fake host for deterministic headless tests.

App scopes are **resource-management boundaries, not security sandboxes**.
Capabilities express intended access; a caller running unrestricted Oak,
`foreign`, macros, FFI or native host code may bypass a facade. Cross-origin
web isolation and OS process isolation require their own threat model.

## Integration map and staged gates

"Integrate all libraries" means inventory every public library and either
provide a justified opt-in adapter or document why it remains a pure/host
library. `python3 tools/inventory-app-libraries.py --output /tmp/library-inventory.json`
produces a deterministic file/size/hash inventory; every entry starts as
`unassessed`. For explicit, source-pinned reviews, add
`--reviews tools/app-core-integration-reviews.json`; changed files become
`stale`, unknown and duplicate entries are rejected, and `partial` identifies
only the described adapter, not complete integration or backend support.
Unreviewed entries remain visible. The manifest is deliberately incomplete;
its `pending` and `unassessed` entries are outstanding work, not compatibility
claims. The tool does not infer support or runtime reachability. This does
**not** mean importing app-core into every file, adding startup cost to pure
math/codecs, breaking existing entrypoints, or claiming unsupported host
functionality.

| Area | First candidate | Gate |
|---|---|---|
| Core/event/worker | scoped subscriptions over `async-event-bus`; worker owner/cancellation adapter | ordering, reentrant delivery, off/dispose, no leaked listeners/messages |
| UI/window/input | `ui-sdk`/`ui-core`, then `GUI` window and listener owners | mirror consistency, close/reopen, injected headless host, actual OS tests |
| Animation/graphics | deterministic animation clock + DrawList/surface adapters | seek/resize/device-loss, bounded caches, CPU pixel oracle |
| Media/assets | image/font/audio/video handles and decoders, one adapter at a time | allocation/size limits, ownership, teardown, malformed input and host support |
| Applets/foreign runtimes | optional host capability adapters for existing JVM/VM tools | strict capability boundaries, resource limits and existing compatibility contracts |
| Pure data/math/compiler | no required app instance; optional diagnostics only | unchanged results, imports, startup and bundle size |
| OS/FFI/network | explicit opt-in host services | real target validation; not safe or sandboxed merely by wrapping |

1. Establish memory baselines, import graph, class differential suite and a
   machine-readable library inventory. A first memory sample and file inventory
   exist; the import graph, complete class suite and budgets remain open.
2. Specify app scope and lifecycle contracts; build a tiny independent core
   and deterministic fake host. The synchronous ownership scope exists with
   selected backend fixtures; host services and broader parity remain open.
3. Integrate event bus and `ui-sdk` behind opt-in adapters; do not change
   public entrypoints. Initial event and UI subtree ownership adapters exist;
   lifecycle soak tests and real-host verification remain open.
4. Add the timeline/display-list model and CPU reference path; test actual
   target adapters before adding accelerated backends or external file formats.
5. Roll through the library inventory in small families; track each adapter,
   unsupported environment, owner, tests and memory effect. Keep old APIs
   working and make feature opt-ins visible.
6. Only then prototype class storage and import-laziness optimizations against
   saved baselines. Require semantic fallback, all relevant backend tests,
   repeatable allocation/retention improvements and representative app runs.

Potential differentiators worth testing—not existing or guaranteed advantages—
are a single observable resource/lifecycle model across desktop/web/headless,
deterministic replay and render inspection, bounded-memory apps, a shared
class/variant notation with optional specialization, and portable composition
with CPU-reference and host-accelerated implementations. Competitive claims
require independent workloads, documented limits and real platform evidence.
