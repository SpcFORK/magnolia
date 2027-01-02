# Web runtime and GUI consolidation design

**Status: implementation in progress, not a complete support claim.** The
scope is the Magnolia JavaScript runtime and its browser, worker, GUI,
networking, simulation and build boundaries. This document identifies the
existing behavior separately from the proposed contract. The goal is a small,
coherent default system, not another application-supplied host or a second
opt-in GUI stack.

## Current architecture and evidence

- `GUI.oak` is a large facade with eager imports for platform backends, drawing,
  shaders, media, widgets and other services. On JS it selects `:web` and
  constructs logical state with `gui-web.createWindowState`. One exploratory
  generated JS build of a small GUI input test imported 134 modules and emitted
  about 3.0 MB of JavaScript. This is a size observation, not a controlled
  baseline or a justification to remove exports with observable effects.
- `gui-web.oak` retains the deterministic command recorder and now also
  presents supported frames on a browser-owned Canvas 2D surface. `GUI.run`
  schedules subsequent turns with animation frames; known input uses a
  separate bounded FIFO. A bounded WebGL 1/2 path now executes on a detached
  browser context and composites snapshots into Canvas; it is not a full WebGL
  binding or a direct swapchain. Node window presentation is still missing and
  fails explicitly.
- Node on Linux can call a typed subset of `linux.x11` directly when its build
  exposes the experimental built-in `node:ffi` (introduced in Node 26.1; some
  versions require a runtime flag). Calls use explicit C signatures and reject
  unsupported functions. This is system-call groundwork, not a Node GUI:
  `GUI` still selects its web backend, and Windows, native event scheduling,
  actual window rendering/input and an older-Node implementation remain open.
  The current test environment has no X display; Xlib initialization and
  `XParseGeometry` were exercised, not a visible window.
- `samples/web-worker-graph` demonstrates an actual worker and Canvas, but its
  HTML implements its own scheduler and a renderer for only rect and line.
  It demonstrates neither a general GUI host nor automatic input. The independent
  browser-host API in `runtime-js.oak` serves `web-browser`, including its
  iframe and preview paths; it is not the default `GUI` window backend.
- `web-pipeline` composes fetch, sockets and `gui-web`. The real-browser
  `gui-web` path compiles shaders and links programs; pipeline integration and
  error propagation have not yet been demonstrated end to end. Recording in a
  mock remains no evidence of rendering. `web-fetch` uses a custom
  thenable whose callbacks may execute synchronously after resolution.
- `runtime-js.oak` contains the JavaScript value model, builtins, I/O, context
  detection, worker transport and browser-host code. `web-runtime` uses an
  engine sentinel; the JS runtime now distinguishes Node from common browser
  process shims using Node identification fields. This still does not establish
  that a DOM or a canvas is available in a worker or worklet.
  `worker` already supplies named tasks and data transport across contexts;
  GUI handoff is currently explicit/manual. Workers cannot directly use a
  page-owned DOM or canvas.
- `web-sim` is a deterministic command/fixture harness, not a browser or a
  security sandbox. A Chromium smoke test now exercises the default `GUI`
  presentation and lifecycle, but does not prove full parity. The JS runtime
  shaker only shakes the runtime prelude; it does not prove whole-module or
  facade export elimination.

## First migration slice

Known `gui-web.dispatchEvent` input now uses a separate FIFO, capped at 1,024
pending events; overflow returns an error rather than discarding transitions.
`GUI.poll` consumes one event as `{type: :dispatch, event: originalEvent}`;
`GUI.run` dispatches at most 64 events from the batch present at entry. The
existing typed key subscribers recognize these web event envelopes. The narrow
`pollBoundedInput` adapter accepts numeric and single-byte ASCII browser keys
and selected mouse records, not arbitrary browser keyboard input. The browser
host schedules turns and provides keyboard, pointer and wheel input. Mouse and
resize subscribers use shared design-resolution conversion; other native-specific
subscribers still need adapters. Reentrant browser `GUI.run` calls are rejected;
the event bus still dispatches a listener snapshot.

The tests in `test/gui-web-input.test.oak` cover the facade using a simulated
window. `test/gui-web-queue.test.oak` is a small cross-backend queue test.
`test/gui-browser.integration.oak` and its Chromium harness exercise real canvas
presentation and input; this is focused integration coverage, not full parity.

A small local microbenchmark (`bench/gui-web-input-poll.oak`) measured 30
input dispatch/drains while retaining 300 drawing commands, with setup excluded.
Across three sequential samples per binary, median elapsed time on the tree
interpreter was 78.2 ms before and 0.90 ms after; bytecode was 77.3 ms before
and 4.04 ms after. Both returned 30 events and retained 300 commands. These
are short, workload-specific wall-time samples, not browser, frame-rate or
whole-application measurements.

## Design principles

1. **One application API, platform-owned execution.** An ordinary Magnolia GUI
   application creates a window, registers callbacks, runs and closes it. In a
   browser the Magnolia bundle owns scheduling, input and presentation; no
   application-written JavaScript bridge, manual tick or opt-in is required.
   A normal HTML document and script/module loading remain necessary browser
   infrastructure, not an application-authored GUI host. Native callers keep
   their supported behavior.
2. **Capabilities, not host-name guesses.** Test independently for document,
   2D canvas, WebGL, frame scheduling, timers, worker spawn, fetch and sockets.
   DOM-less Node and workers must not return a successful visible-window result.
   An unavailable required capability returns a structured error; optional
   capabilities must report their actual state, not imply presentation.
3. **One owner per resource.** The context creating a surface owns its event
   queue, renderer, callbacks and teardown. Workers exchange serializable data;
   they do not mutate owner-context windows. Transferred resources require an
   explicit ownership-transfer contract, not implicit sharing.
4. **Effects before shortcuts.** Preserve import-time effects, dynamic access,
   live bindings, callbacks and error behavior. Optimization may remove code
   only with a sound dependency/effect analysis; unknown means retain.
5. **Same contracts in tests and production.** A simulated platform implements
   the same boundary as the browser but makes time and delivery deterministic.
   It must never stand in for evidence of pixels, DOM or GPU execution.

## Intended layering and ownership

The names below describe responsibilities; filenames and private helper names
may change during migration.

| Layer | Responsibility | Must not own |
| --- | --- | --- |
| Core value/runtime | Magnolia semantics, module execution, callback and error machinery | GUI policy, browser-document policy |
| Platform capability boundary | Detect context/capabilities; provide clock, scheduling, surfaces, input, worker and network primitives | Oak application logic or implicit global singletons |
| GUI core/facade | Window lifecycle, callbacks, normalized events, frame contract, rendering status | DOM access, OS handles, worker execution |
| Platform presenters | Translate the shared drawing contract to Canvas 2D or native APIs; report actual outcomes | User scheduling or a second GUI API |
| Workers | Task isolation, bounded handoff, cancellation/closure semantics | Page-owned UI objects |
| Network | Request/socket transport and one documented async completion contract | Window lifecycle and renderer ownership |
| Browser/document engine | Magnolia document parsing/preview and explicit browser-host features | Default GUI bootstrap or foundational runtime semantics |
| Simulation | Controlled clock, event source, network fixtures and recording presenter for the same contracts | Claims of browser/GPU fidelity |

Factor the JS runtime into independently reachable implementation units while
keeping the existing JS value ABI consistent. The builder can assemble only
units actually needed by the dependency graph. This is internal packaging, not
a request for applications to select runtime features. Keep general browser
preview/iframe functionality separate from basic GUI presentation, and keep
security-sensitive policies and their existing tests intact.

## Default GUI lifecycle

A browser `GUI.createWindow` creates or owns a canvas through the runtime;
attach it to a deterministic default container when no embedding target was
specified. Multiple windows must receive separate canvases, event queues,
render state and teardown. Node must also provide real presentation and input
without application-authored JavaScript; that host is not implemented yet.
Until a usable host is available, Node, workers without a supported surface, and
documents without a usable 2D context must return an error, not a record-only
`:ok` window. Explicit embedding may choose an existing target, but is not
needed for the normal application.

`GUI.run(window, onEvent, onFrame)` installs one owner loop. On browsers it
returns control to the event loop and starts scheduling automatically; on
native it preserves the documented native execution behavior. Repeated starts,
run-after-close and callback replacement require explicit, tested semantics;
the proposed default is to reject a second active run rather than create two
loops. Document the asynchronous browser return as an intentional platform
difference, not a promise of synchronous completion. `GUI.poll` remains a
non-blocking single-step API, not a prerequisite to make `run` work.

A browser turn proceeds as follows:

1. Ignore an obsolete callback if the window generation is no longer current.
2. Drain a bounded initial batch of normalized input and worker completions on
   the owner context, in defined arrival order. Events queued by a callback
   are deferred to a later turn. Respect closure after every callback.
3. Dispatch events through the same facade event system and `onEvent` path as
   native. Cache native message state only for native events; web events must
   carry explicit normalized fields. Define an adapter for existing key/mouse
   handlers rather than pretending browser events are Win32 messages.
4. If due, invoke one frame callback with a monotonic, nonnegative, clamped
   delta. `requestAnimationFrame` is the normal visible-window source; support
   timer-driven work where a browser does not deliver animation frames, without
   assuming background tabs have a fixed cadence. Do not busy-wait or recurse
   indefinitely through events.
5. Present the completed frame and schedule at most one next turn if still
   running. Input, completion and frame queues have independent lifetimes.

`close` is idempotent: invalidate scheduled callbacks, detach DOM listeners,
release owned renderer state and DOM elements, and emit closure exactly once.
Existing application-owned worker pools must not silently become window-owned;
attached subscriptions detach on close. Define whether callback exceptions or
present failures stop the loop; the recommended contract is to stop it, record
one terminal structured error, notify the error/closed path, and never report a
successful presentation. Test closure and failures from inside every callback.
Avoid asserting that a frame is visible on screen: a successful Canvas call
confirms host acceptance, not physical display, compositor or GPU completion.

## Input, frames and rendering

Input uses a dedicated FIFO, not the draw-command list. Specify key identity,
physical code, repeat/modifiers, pointer buttons, wheel units, text/IME and
focus/blur separately; do not invent native virtual-key data when unavailable.
Coordinates are converted from CSS pixels and canvas bounds to the GUI logical
coordinate system exactly once, including device pixel ratio and resize.
Define keyboard focus and event-default prevention explicitly. Resize, mouse,
touch and keyboard event ordering must be tested against the selected contract.

Queues require a memory bound and an explicit overload policy. Coalescing may
replace only adjacent equivalent motion/resize updates without crossing key,
button or other ordering barriers. Never silently discard a key-up or button-up;
if a queue cannot accept a non-coalescible transition, signal overflow and stop
the affected loop rather than leave a permanently pressed state. Include event
and worker batches in a per-turn budget so a flood cannot starve frames; the
budget does not bound the runtime of arbitrary application callbacks.

Use one versioned internal drawing contract across GUI primitives, retained
DrawList and simulation. Audit every currently emitted command and color
convention before freezing it: rect, line, text/font/baseline, clips/transforms,
packed ARGB and byte images, alpha, size and resource lifetime. Document GUI's
existing packed RGB ordering separately from ARGB pixels; normalize once at
the boundary. Validate command types and balanced clips before presentation.
Unknown or unsupported operations and invalid images must produce a structured
failure, not an ignored command or fake success. A host exception during replay
may leave partial pixels: reset canvas state, report failure, and do not claim
atomic presentation. Pixel parity for fonts and antialiasing must use defined
tolerances, not assume browser and native rasterizers are identical.

WebGL is a distinct capability and context lifecycle, not a synonym for the
2D presenter. Shader/program creation must return actual compile/link results
and diagnostics from the host; context loss invalidates handles and prevents
use until recovery/recreation. Until implemented and tested, return an
explicit unsupported/unconfirmed result instead of treating recorded commands
as successful GPU work. Preserve the existing simulation recorder as a test
adapter with clearly identified non-GPU results.

## Workers, async and network

Use Magnolia's existing worker transport and named tasks; do not ship a sample-
specific JavaScript worker. Ensure the browser main owner can receive worker
completions without a hand-written tick. One wakeup schedules the owner loop;
completion callbacks run on the owner, never inside an isolated worker.
Preserve ordering within a source and document ordering across sources. A pool
must have bounded outstanding work and a defined response to full queues,
serialization failure, startup failure, worker exit and close. Callback
settlement must be at most once; uncloneable data must fail explicitly. Do not
claim computation was interrupted when only its result was invalidated. Test
startup, result delivery, cancellation races and close while in flight with a
real browser worker as well as deterministic fakes. Transferable buffers and
OffscreenCanvas are future capabilities, not prerequisites for the default GUI.

Inventory `web-fetch`, `req`, `websocket`, worker callbacks and timers before
choosing a shared async primitive. Their existing synchronous and asynchronous
completion behavior is observable. Any change to callback ordering needs a
compatibility adapter and explicit reentrancy tests; do not quietly change a
resolved thenable into a microtask or claim all runtimes are identical. Network
and socket errors must settle exactly once, clean up listeners and distinguish
abort, closure and transport failure. Browser CORS, CSP, origin and worker URL
restrictions remain host constraints and must be surfaced rather than bypassed.
Do not weaken the existing sandbox/origin checks in browser document features.

## Size and performance strategy

First capture reproducible baselines on the same commit/toolchain and fixtures:
hello world, minimal GUI, worker GUI, network-only and document-browser. Record
parsed module count, uncompressed and gzip JS bytes, bundle wall/CPU time,
peak RSS, browser startup-to-first-frame, frame/input latency, allocation/queue
sizes and worker startup/transfer cost. Separate cold and warm runs and report
medians plus spread; do not treat the exploratory size above as a benchmark.

Then reduce dependency fan-out by separating core window/draw abstractions from
optional services *internally*. Preserve the existing `GUI` public imports via
compatibility exports while the builder performs conservative, effect-aware
reachability over module initialization and exports. Dynamic property access,
reflection, mutable exports, cycles, unknown calls and side effects are roots
unless proven safe. JS-runtime prelude shaking is not a substitute for this
analysis. Each reduction must include optimized/unoptimized execution parity,
side-effect and dynamic-access tests, size and time before/after, and a fallback
that retains code when proof is unavailable. Avoid adding another oversized
facade that merely moves the imports elsewhere. No performance gain is claimed
until measured against the same workload.

## Verification and migration gates

1. **Inventory and contracts:** map all public exports, import-time effects,
   command producers and supported host contexts; capture deterministic and
   browser baselines. Resolve current inconsistencies without declaring parity.
2. **Shared lifecycle and events:** preserve native behavior, isolate input from
   frame data, normalize event routing, define errors and deterministic tests.
   Include reentrancy, overflow, repeated start/close and pending callbacks.
3. **Real default browser backend:** implement built-in Canvas presentation and
   scheduling with no application JS host. A real-browser test loads only the
   built Magnolia application in ordinary HTML, verifies exact bounded image
   pixels, input callbacks, resize and closure, and proves no callbacks occur
   after close. Include multiple windows, failed canvas creation and background
   behavior; use portable tolerances for text/antialiasing.
4. **Worker integration:** use a real worker to compute serializable data,
   update GUI state on the owner, render pixels and close cleanly without a
   manual application pump. Exercise failure and race cases independently.
5. **Network and WebGL:** integrate actual host capability and error results;
   add actual WebGL compile/link failure and context-loss tests where supported.
   Keep deterministic simulated tests separate from browser execution tests.
6. **Consolidation and deletion:** migrate callers and samples, preserve legacy
   APIs through thin adapters with documented deprecations, then remove duplicate
   bridges only after parity tests. Register migrated Oak tests in the
   existing `test/main.oak` suite without losing coverage; retain host-specific
   browser fixtures under `test/`. Measure module/bundle/build/runtime improvements.

Run relevant tests on tree, bytecode and generated JS; use generated Go/native
where the applicable contract exists. Keep existing real-browser and security
coverage, add tests rather than using headless simulations as substitutes, and
keep exact-commit CI/security release gates. CI failures unrelated to this design
remain separate work; changing this architecture must not mask them. This is an
ordered plan with acceptance gates, not a claim that all listed backends,
operations or applications already work.
