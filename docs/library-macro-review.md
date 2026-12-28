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
| `data.oak`, `data-ini.oak`, `data-toml.oak`, `data-yaml.oak`, `json.oak` | Existing public parsers accept in-memory data and have their own result contracts. Replacing them with `foreign` would add I/O, a cap, and wrappers. Added the separate `config-files` opt-in adapter instead. |
| `config-files.oak` | `match` selects one explicit format, `foreign` reads it, `comprehend` handles a snapshot batch, and `guard` + `validate` compose the optional validation path. Documented and tested independently. |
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
| `data-csv.parse`/`parseWithHeader` | Added the opt-in `csv-files.loadChecked` composition: bounded foreign read, header checks, per-row object comprehension and validation. Existing parser/serializer APIs, configurable options and permissive syntax remain unchanged. The adapter uses default CSV options, rejects duplicate/unsafe headers and reports row-width errors independently. |
| `image-png.decode`, `gui-image.draw`, `gui-pixels.check`, `GUI.drawPackedImageData` | The PNG decoder returns ARGB pixels and permits alpha, whereas the GUI presenter accepts only opaque pixels within its viewport. Added the opt-in `gui-assets` bridge, propagating errors and leaving presenter validation intact. It does not change existing GUI imports. |
| `image-bmp.bmp`, `image-ico.ico`, `image-tga._writePixel`, `image-qoi.qoi` | Encoders accept multiple pixel representations, write headers/padding or update a QOI index and run state in order. A list comprehension or the indexed-only foreign PNG decoder is not a drop-in replacement. |
| `audio-wav.wav`, `audio-aiff._aiffDataChunk`, `audio-au._auDataChunk`, `audio-raw.rawEncode` | These functions encode existing sample arrays into format-specific binary strings; `foreign` is a reader, and its limits and return shape do not preserve these APIs. |
| `audio-dsp.applyWindow`/`pconvolve`, `audio-fft._fftButterflyApply`, `audio-ulaw.pcm16le` | Indexed sample pairing, in-place butterfly updates, bounded parallel scheduling and byte-string validation are different from snapshot list projection. Keep ordering and numerical/byte output unchanged absent benchmarks and parity tests. |
| `ai-text.tokenizeSimple`/`nGrams`, `ai-data.trainTestSplit`, `ai-linalg.matScale`/`outerProduct` | Some loops look like comprehensions, but token slicing, indexed data/label pairing, supported iterable shapes and allocation costs need differential tests. No public behavior changed. |
| `ai-ml.knn`, `ai-decode.topPFilter`, `ai-optim.sgdStep` | These depend on indices, ordering, or aligned vectors; list-only comprehension binders do not supply the callback index. Do not rewrite without preserving those details and measuring numerical workloads. |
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
