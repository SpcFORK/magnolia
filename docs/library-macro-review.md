# Library macro review (in progress)

This is a targeted semantic review, not a claim that every library in the
[filename inventory](library-index.md) has been audited. An initial search
covered the 315 pre-existing top-level Oak modules; textual matches alone do
not establish that a rewrite preserves behavior. In particular, collection
iteration can include strings and objects, accept index callbacks, or observe
mutation; `comprehend` only accepts a list, snapshots it, and evaluates a
filter/projection per selected item. Imports and macro expansion also cost
startup time. Renderer and installer hot paths require measurements as well as
output parity. Remaining libraries still need individual semantic review.

| Reviewed area | Finding and decision |
| --- | --- |
| `data.oak`, `data-ini.oak`, `data-toml.oak`, `data-yaml.oak`, `json.oak` | Existing public parsers accept in-memory data and have their own result contracts. Replacing them with `foreign` would add I/O, a cap, and wrappers. The bounded loader is now available as `data.Config` and `config-files`. |
| `config-files.oak` | Ordinary branching selects one explicit format, `foreign` reads it, `comprehend` handles a snapshot batch, and `guard` + `validate` compose the optional validation path. Documented and tested independently. |
| `web-pipeline.oak` | `fetchJson` parses an HTTP response inside a Thenable and returns its established value/error shape. A synchronous filesystem/VFS `foreign` read is not equivalent to a URL fetch. |
| `ui-sim.oak` | The two timer filters run before callbacks, in a frame-critical ordered pipeline. Avoid a rewrite without tests for scheduled/cancelled timers, mutation and timing benchmarks. |
| `ui-sdk.oak` | Child removal and subtree destruction mutate mirror/core state. Replacing filtering with snapshots may change mutation behavior; preserve ordering and benchmark before changing it. |
| `style-bake.oak` | `_le2`, `_le4`, `_i32le` map bytes then join a string; style serialization is a binary compatibility boundary. Utility parsing also accepts strings; do not substitute list-only comprehension without parity tests. |
| `std.oak`, `comprehensions.oak`, `foreign-files.oak`, `foreign-macros.oak`, `builtin-control*.oak` | Macro implementations and their dependencies should not casually import their own expansions: bootstrap cycles, changed iteration contracts or close-error behavior can result. In particular, `with_resource` does not preserve cleanup return values and cannot ensure cleanup after exceptions. |
| `fs.oak`, `syntaxfmt.oak` | `readFile` can be callback-based and returns bytes or `?`; formatter APIs wrap that in `ok`/error records and may write or run `diff`. Foreign reads cap input and change errors; do not replace them. |
| `selfupdate.oak`, `pack.oak` | Snapshot collection and packaging read arbitrary source/binary/bundle sizes, stage outputs and preserve their own failure handling. A 1 MiB foreign cap would reject valid existing inputs. |
| `applet-manifest.oak`, `jvm-java-input.oak` | Manifest loading resolves and checks local resource paths before reading class/JAR files; Java compilation stages already validated sources and supports multiple files. `foreign(:class/:java)` has a different single-input VM/linking contract. Preserve their checks and staging. |
| `http.oak` | `handleStaticUnsafe` uses asynchronous `readFile` to respond through a callback; synchronous foreign reads have a different control flow, size limit, and error mapping. |
| `worker.oak` | `mapBounded` coordinates concurrent task completion and result order with callbacks. A synchronous comprehension does not implement backpressure or callback completion. |
| `installer-view.oak`, `installer-win-background.oak` | Control filtering occurs in a frame path and buffer construction creates packed byte data. Mechanical comprehension rewrites risk startup/frame regressions; retain existing behavior absent differential performance and output tests. |
| `build-config.oak`, `build-imports.oak`, `Virtual-Bytecode.oak` | Builder/bootstrap internals carry injected callbacks and special import/bytecode semantics. Macro use here requires explicit dependency-cycle and cross-backend tests, not syntactic conversion. |

## Further inspected call sites

This is a record of the named functions examined, not a certification of the
entire listed files. No performance benefit is claimed for replacing their
existing loops or maps.

| Area and functions inspected | Finding and decision |
| --- | --- |
| `data-csv.parse`/`parseWithHeader` | Added `data-csv.loadChecked` (also exposed as `data.CSV.loadChecked`): bounded foreign read, header checks, per-row object comprehension and validation. Existing parser/serializer APIs, configurable options and permissive syntax remain unchanged. The adapter uses default CSV options, rejects duplicate/unsafe headers and reports row-width errors independently. |
| `image-png.decode`, `gui-image.draw`, `gui-pixels.check`, `GUI.drawPackedImageData` | The PNG decoder returns ARGB pixels and permits alpha, whereas the GUI presenter accepts only opaque pixels within its viewport. The `GUI` facade now exposes the `gui-assets` bridge, propagating errors and leaving presenter validation intact. |
| `image-bmp.bmp`, `image-ico.ico`, `image-tga._writePixel`, `image-qoi.qoi` | Encoders accept multiple pixel representations, write headers/padding or update a QOI index and run state in order. A list comprehension or the indexed-only foreign PNG decoder is not a drop-in replacement. |
| `audio-wav.wav`, `audio-aiff._aiffDataChunk`, `audio-au._auDataChunk`, `audio-raw.rawEncode` | These functions encode existing sample arrays into format-specific binary strings; `foreign` is a reader, and its limits and return shape do not preserve these APIs. |
| `audio-dsp.applyWindow`/`pconvolve`, `audio-fft._fftButterflyApply`, `audio-ulaw.pcm16le` | Indexed sample pairing, in-place butterfly updates, bounded parallel scheduling and byte-string validation are different from snapshot list projection. Keep ordering and numerical/byte output unchanged absent benchmarks and parity tests. |
| `ai-text.tokenizeSimple`/`nGrams`, `ai-data.trainTestSplit`, `ai-linalg.matScale`/`outerProduct` | Token slicing, indexed data/label pairing, iterable shapes and allocation costs matter. A guarded `matScale` row-comprehension trial passed selected parity cases but regressed startup and both measured workloads; it was discarded. See [library optimization](library-optimization.md). No public behavior changed. |
| `ai-ml.knn`, `ai-decode.topPFilter`, `ai-optim.sgdStep` | These depend on indices, ordering, or aligned vectors. Indexed list comprehensions now supply an index, but use snapshots and accept only lists. Do not rewrite without preserving the full input contract and measuring numerical workloads. |
| `async-event-bus.EventBus` | Synchronous listeners use a live bucket while removal replaces it; asynchronous dispatch explicitly snapshots and schedules callbacks serially. A blanket comprehension would change dispatch/mutation timing. |
| `gui-graph.graphRange`/`drawGraphAxes`, `gui-form.formHitRectKey`, `gui-events.emitThreadSafe` | These perform indexed reductions, short-circuit hit testing, batched ordered draw calls or thread-queued dispatch. Macro conversion is not an equivalent performance optimization. |
| `gui-accessibility.accRegister`/`accUnregister`, `gui-menus.createAcceleratorTable`, `gui-dialogs._fileDialog` | Registration mutates a live tree; native menu/dialog paths rely on handles, architecture-dependent pointer layouts and lifetimes. The fixed unsigned `binary_layout` macro does not model the Win32 ABI. |
| `state.encode`/`decode`, `errors.allOk`, `collections` comparator helpers | State uses variable-length tagged data, `errors` accepts unwrapped success values, and collection comparators can have user-visible calls. Fixed-width layouts, `guard` and snapshot projections would alter their contracts. |
| `compute.fuse`/`_eval`, `path.clean`, `datetime._parseTZOffset` | Compute has its own fused IR and GPU/CPU dispatch; paths and date parsing operate on strings and tokens. Comprehensions are not a transparent replacement for these interfaces. |
| `p2p._peerSummaries`/`_peerSockets`/`_fanout` | Peer projections happen while holding a mutex; the filter and map are two phases and results feed socket dispatch after unlocking. A snapshot comprehension interleaves phases and adds work inside the lock, so preserve the existing sequence absent differential and concurrency benchmarks. |
| `web-fetch.pending`/`fetch`, `socket`, `websocket` | Callback scheduling and native/JS request semantics are not synchronous foreign file reads. Socket lifecycle and close errors also need their own handling; `with_resource` cannot promise cleanup on runtime exceptions. |
| `email-smtp._dotStuff`/`_readResponse`, `email-pop._readMulti`, `email-imap._readBlock` | SMTP, POP and IMAP parse ordered socket streams and expose distinct response records. Their loops handle protocol framing, terminators and literal lengths; generic foreign file adapters do not preserve those semantics. |
| `jvm-bridge.load`/`link`/`coverage`, `applet-class.Reader`, `jvm-jar-manifest.parse` | The bridge supports multi-class archives and configured linking, while `foreign(:class/:java)` is a narrower single-file/static-method adapter. Class/manifest readers have bounded variable-length fields and ordered errors, which fixed-width `binary_layout` cannot model. |
| `avm1-preloader._scan`, `avm1-root-timeline._apply`, `swf-tag-scan.scan`, `swf-as3-abc-pool.scan` | These maintain ordered byte offsets, bounded budgets, and fail-closed state while parsing variable-format records. Snapshot projections and fixed unsigned layouts would not preserve the parser contracts. |
| `syntax-macros.hasMacroCall`/`expandMacros`, `macro-runtime.expandState`, `build-imports.builtinMacros` | These implement macro preflight and expansion themselves. Self-expansion risks bootstrap cycles and may change declaration precedence, hygiene, or expansion budgets. |
| `gui-thread.CommandQueue` | Drain/flush execute callbacks on the render thread from a channel. A comprehension would not preserve queue scheduling or main-thread ownership. |

## Reassessment after indexed, fold and query forms

The entries below remain **candidates**, not applied replacements or performance
claims. The existing APIs and tests remain authoritative. In particular, `comprehend`
requires a list or managed buffer, eagerly snapshots it, and can change whether
later callbacks run. A matching-looking `std` call may accept other iterables,
observe live mutation or have different empty/error behavior.

| Rank | Specific site and candidate | Compatibility and validation gate |
| --- | --- | --- |
| 1 | [`data-csv._checkHeaders`](../lib/data-csv.oak): trialed `:some` to find the first bad header. | Both a single seen list and a length-bucketed version were reverted after measured regressions; see [measurements](library-optimization.md). The actual-call-site differential fixture covers malformed, duplicate, 256/257-item, identity and backend cases. |
| 2 | [`style-bake.compileClassString`](../lib/style-bake.oak): replace only `split(raw, ' ') |> filter(...)` with `comprehend(:array, p, split(raw, ' '), trim(p) != '', p)`. | `split` produces a fresh list and the predicate is a token test; retain the original untrimmed selected tokens. Keep unknown-token first failure, duplicates, tabs and whitespace behavior. `style-bake` is imported by UI SDK/core and the transpiler, so measure macro/import startup and headless frame performance before changing it. |
| 3 | [`audio-dsp.lowPassFIR`](../lib/audio-dsp.oak): consider `comprehend(:reduce, acc, x, raw, 0, acc + x)` for the sum of the locally produced `raw` list. | Keep the same seed and left-to-right arithmetic; do not alter the sinc or later windowing order. Cover empty/edge sizes, floating-point tolerances and numeric target differences. The snapshot and helper can cost more than the existing reduction, so benchmark audio workloads first. |
| 4 | [`ai-data.quantize`](../lib/ai-data.oak): the map over `scaled.data` could use `:array` with the existing rounding and clamp expression. | Inspect `ai-vec.minMaxScale` output and preserve empty, constant-range, invalid-input and `numLevels` behavior, plus backend numeric behavior. `scaled.data` is produced before this map; still verify no alias or mutation dependence and benchmark the allocation/startup cost. This is primarily syntax, not a new capability. |
| 5 | [`ai-ml.knn`](../lib/ai-ml.oak): `:array_indexed` can express its distance pairs while retaining each original position. | Public `data` currently flows through `std.map`; the new form is list-only and shallow-snapshots. Preserve accepted input types, distance evaluation order, tie ordering and labels. Consider an opt-in list path with the old fallback only after tests; indexed syntax by itself does not justify changing the contract. |
| 6 | [`wat.flatBrTable` and `collectElemForm`](../lib/wat.oak): a trial used `:find_index` after the existing **complete** mapping to find the first error. | Reverted: short in-process samples were inconclusive and fresh-process startup regressed substantially. Mapping and first-error order remain unchanged. A separate fix rejects an empty folded branch table rather than looping indefinitely. |

The initial CSV trial used a single linear `seen` list, with this predicate shape:

```oak
seen := []
bad := comprehend(:some, name, headers,
    if type(name) != :string | name = '' | name = '__proto__' | std.contains?(seen, name) {
        true -> true
        _ -> { seen << name, false }
    })
```

This is only the inner search after the existing header type/length check; the
existing error and success wrappers must remain. A small local prototype
compared this search plus its wrappers against the then-current `_checkHeaders` for
nine header cases, and compared the style-token filter for four strings. The
comparisons passed in the native interpreter, direct bytecode, MGB, Node and a
browser-like Node VM. This is not a proof for concurrent mutation, full API
behavior, a real browser, other platforms or performance. The style trial and
both CSV versions were not retained; the actual-call-site CSV fixture and
benchmark remain for future work.

### Explicit non-replacements

* `audio-dsp.applyWindow` indexes `window` according to the length of `samples`;
  strict `:zip` rejects unequal lengths instead. Do not silently change it.
* `gui-form.formHitRectKey` returns the matching key (or its existing miss
  value), whereas `:find_index` returns an index. Its current loop reads the
  live list. Converting it would also add a snapshot in an interaction path.
* `ui-sim` and `ui-core` run ordered timer or layout phases over live state;
  fusing their separate filters can change callback timing and mutation. Keep
  their existing behavior until explicitly tested and benchmarked.
* `installer-win-background` uses a binary string and native Win32 pointers,
  not a managed buffer. Replacing `bits(...)` with `:buffer_new` would change
  the representation, address/lifetime assumptions and ABI; do not do so.
* `std`, `comprehensions`, parser/macro bootstrap and other self-hosting paths
  must not casually import their own expansions. Generated comprehensions
  invoke `comprehensions` helpers and can introduce dependency cycles.

Before any migration, add a differential fixture for the **actual call site**,
not just a synthetic equivalent; cover returned identity and error/side-effect
order, supported non-list inputs, empty/invalid cases, mutation and target
backends. Benchmark both fresh-process startup and representative hot paths.
The WAT, CSV, style, audio and quantization trials were reverted after measurements showed regressions or no compelling gain. A revised CSV header-validation trial using length buckets and `:some` was also reverted; see [library optimization](library-optimization.md) for the tradeoffs.

The PNG bridge is tested with interpreter and bytecode, with a headless web
command and with a self-contained VFS/presenter in selected JS, Go and C
builders and an MGB bundle. This does not prove physical GPU, browser or
native presentation parity.

The configuration fixture now passes native interpreter/bytecode and selected
Oak, JavaScript, Go, C and MGB output tests. MGB v2 does not serialize the
closure-capture flag, so the loader now conservatively creates a heap scope for
every loaded function; the escaped-closure and VFS mutation regressions pass.
This has an allocation/time cost measured in [library optimization](library-optimization.md).
Executing the generated Oak configuration bundle with `-b` still errors.
MGB integer literals outside the signed 32-bit range now use the Go VM's
64-bit constant-pool instruction; the independent WASM/Virtual path retains its
original representation. The `gui-assets` MGB fixture now passes its opaque
pixel comparison. Do not assume general backend parity.

The configuration loader is additive and the `ui-config` example feeds a
validated title into the existing retained-UI SDK; no existing caller is
changed and no speedup is claimed. Follow-up work should review other modules
by behavior, add differential tests for each proposed change, and measure
startup and frame workloads before altering GUI paths.

For the later scoped-value trials, including side-effect checks and measured
costs for all four forms, see [scoped-value trials](scoped-value-trials.md).
Those measurements did not justify a production migration of the tested sites.
The `data.Config.loadManyUntilError` operation instead uses the result-aware
`:try_reduce` form to stop reading at the first error; the existing `loadMany`
continues to return independent results for every path.
