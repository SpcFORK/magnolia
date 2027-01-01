# App core: lifecycle and resource scopes

## Application facade

`app` connects the scope to Magnolia's event bus, retained UI, GUI event
registry and worker-lane adapter. For example:

```oak
app := import('app').create({ width: 640, height: 480 })
view := app.view(?, '', {})
label := app.text(view.id, 'Hello Magnolia', '', {})
sub := app.on(:tick, fn(value) print(string(value)))
app.mount()
app.activate()
app.emit(:tick, 1)
app.setText(label.id, 'Updated')
drawList := app.frameOverlay() // {type: :ok, value: ...}; the host must present it
app.dispose()
```

`view` and `text` return `{type: :ok, id, token}`; each reserves an ownership
slot before creating a node, and `release(token)` destroys that node's subtree.
Children have their own tokens: releasing a parent removes its descendants but
those tokens still occupy slots until released or disposed. `on` returns a
scope token; `emit` is synchronous and returns the listener count in `value`.
`onWindow` connects a window's existing GUI event registry and `ownLatest`
closes an existing worker.latest lane during cleanup. `ownNode` can adopt an
existing UI subtree. `ownShader(shaderModule, shader)` unregisters an existing
shader on release or disposal; pass `import('gui-shader')` as the module to
avoid loading graphics in headless applications. Do not own the same shader
multiple times, and release any separate GPU/host resources yourself.
`child(options)` creates a child with its own event bus,
UI and lifecycle, returning `{type: :ok, app, token}`; releasing the token or
disposing the parent disposes the child. Other lifecycle transitions are not
propagated. `use(installer)` reserves a scope slot, calls the synchronous
installer with the app facade, and owns the cleanup function it returns. Other
resources the installer registers on the app remain separately app-owned;
plugin cleanup must release them if removing the plugin should remove them
before app disposal. If the installer disposes the app before returning, the
returned cleanup is called immediately. An installer that fails abruptly or returns something other than a
cleanup function must itself undo any side effects it already performed; the
scope cannot infer them. Plugins are trusted code, not sandboxes.

`setText(id, value)` updates an existing text node and returns `:ok` with the
id, or `:error` for a disposed app, stale/non-text id, or non-string value.
It can update any currently live text node in this app's UI, including one
created via the exposed UI escape hatch; it does not transfer ownership.
`frame()` and `frameOverlay()` each advance the retained UI by one fixed tick
when mounted, active or suspended. The former includes a clear; the latter omits
it for composition over a host-drawn background. Calling both advances two
ticks. Neither opens a window or presents the resulting DrawList; use
`gui-drawlist` within the host's frame. Check errors before using IDs or tokens.
The exposed `ui` and `bus` fields
are escape hatches to their existing APIs: direct operations can bypass facade
ownership and lifecycle checks. As with `app-core`, use a single execution lane;
disposal doesn't terminate workers, close windows, cancel in-flight work, or
recover from runtime panics. Plugins execute trusted code; this is not
Wujie-compatible isolation or a remote-module loader.

`app_text_overlay` checks update errors, stale nodes, lifecycle states and clear
versus overlay on the five selected backends. Runnable multi-round examples and
headless ablations are in [advanced scene ablation](advanced-scene-ablation.md).

The app facade fixture passes tree, bytecode, JavaScript, Go and generated C
locally. A computed-object-key bug in C previously prevented the UI root
mirror from being found; the fixture now exercises that path. This is selected
conformance coverage, not a guarantee for every app operation. GUI event
coverage is headless and does not establish native window or GPU support.

## Scope primitives

`app-core` is an optional, headless Magnolia-owned library. This first slice
manages synchronous lifecycle states and cleanup callbacks; it does **not**
create windows, schedule frames, provide plugins or isolate untrusted code.
Existing libraries and entrypoints continue to work without it.

```oak
core := import('app-core')
events := import('app-core-events')
bus := import('async/event-bus').create()

app := core.create()
subscription := events.subscribe(app, bus, :tick, fn(value) print(string(value)))
app.mount()
app.activate()
bus.emitSync(:tick, 7)
app.suspend()
app.unmount()
closed := app.dispose() // removes the subscription
```

Check the returned `type` before relying on an operation. Successes from
`mount`, `activate`, `suspend`, `unmount`, `own` and `release` have the form
`{type: :ok, value: ...}`; invalid calls return `{type: :error, message: ...}`.
`state()` returns the current state, and `size()` returns the active owned
resource count. No lifecycle hooks run in this version.

| Operation | Allowed before | State after |
|---|---|---|
| `mount()` | `:created`, `:unmounted` | `:mounted` |
| `activate()` | `:mounted`, `:suspended` | `:active` |
| `suspend()` | `:active` | `:suspended` |
| `unmount()` | `:mounted`, `:suspended` | `:unmounted` |
| `dispose()` | any state other than `:disposing` | `:disposed` after normal cleanup |

An active app must suspend before unmounting. Disposing may be requested from
any non-disposing state; it does not synthesize unmount hooks. Unmounting does
not release resources: they belong to the scope until released or disposed.
Disposing an already disposed scope succeeds with `released: 0`; disposal in
progress is an error. Other repeated/invalid transitions return an error without
changing state.

## Ownership

`own(cleanup)` accepts a zero-argument function and returns a token in
`result.value`. `release(token)` detaches and calls it once; `dispose()` runs
all remaining callbacks in reverse registration order. Both mark entries
inactive **before** calling user code, so a reentrant release cannot invoke the
same entry again. A manual release can reenter other scope operations, including
dispose; registration, release and recursive disposal are rejected while a
disposal is in progress. Inactive callbacks are detached immediately and the
entry table is compacted when needed; at most `MAX_RESOURCES` (currently 1024)
callbacks can be active in one scope.

A callback returning an object with `type: :error` is a reported failure.
`release` returns an error with `cause`; `dispose` continues through remaining
callbacks and returns `{type: :error, message, released, failures}` where each
failure contains the resource token and cause. A successful disposal returns
`{type: :ok, released}`. Subsequent disposal is an idempotent no-op; preserve
the first result if cleanup failures matter. This handles error **values** only:
a runtime error/panic or process termination can interrupt cleanup and leave
the state at `:disposing`. No exception recovery, retry, process-exit cleanup,
thread safety or resource-finalization guarantee is implied.

Tokens are monotonically allocated per loaded `app-core` module instance, are
not secret capabilities, and must not be forged or carried across independent
module/runtime instances. Exhaustion produces an error instead of reusing a
token. Use the scope from a **single execution lane**; concurrent calls are not
supported.

## Event bus adapter

`app-core-events.subscribe(scope, bus, event, handler)` is an opt-in bridge to
`async/event-bus`'s `on`/`off` contract. It returns a scope token, usable with
`scope.release(token)`. The adapter reserves a scope slot before calling
`bus.on`, so a full or closed scope does not register a listener or mutate the
bus. It snapshots string/atom event names for later removal.

The wrapper suppresses a listener invoked from an already-captured bus snapshot
after release or disposal. It does **not** cancel an asynchronous bus task or
interrupt a handler already running. It is single-lane and expects the real
bus contract; arbitrary custom `on`/`off` implementations may have additional
side effects or fail abruptly. No once-listener, event queue, scheduler or
cross-thread cancellation contract is added here.

## GUI event adapter

`app-core-gui.subscribe(scope, window, event, handler)` owns a listener in the
same registry used by `GUI.on` and `GUI.off`. It returns a scope token; release
or disposal removes the listener and suppresses a callback that was captured
before removal. A closed or invalid scope does not initialize the window's
lazy event bus. Invalid windows and windows already marked `_nativeClosed` are
rejected. Use an actual GUI window from the same execution lane; callers must
not mutate its internal fields. A handler already running is not interrupted.
This does not own or close the window, cancel queued GUI work, provide thread
marshalling or guarantee cleanup after abrupt failures. Headless tests use a
minimal stand-in window; native window behavior still requires platform tests.

## Worker latest-lane adapter

`app-core-worker.ownLatest(scope, lane)` owns an existing `worker.latest`
lane. Releasing its token or disposing the scope closes the lane, discarding
queued results and suppressing delivery of in-flight results under the lane's
existing contract. If ownership fails, the lane stays open. A returned cleanup
error value is propagated through the scope; abrupt runtime failures are not
recovered. Do not register the same lane twice, and use the scope and lane on
one execution lane. Closing a lane does **not** interrupt running work, join or
terminate a worker, or close its executor or pool. Those integrations remain
open.

## UI subtree adapter

`app-core-ui.ownNode(scope, app, id)` optionally registers an existing
`ui-sdk` node and its descendants for cleanup; it returns the normal scope
ownership result. Releasing its token or disposing the scope calls
`ui-sdk.destroy` on that subtree. The root and unknown nodes are rejected.
The caller must pass an actual `ui-sdk.createApp` result and stop using the
subtree after cleanup. Destroying a node manually before cleanup is tolerated;
its generation-tagged replacement is not removed by the old token.

The adapter does not create or close windows, dispose the whole UI app, clear
shared style caches, or revoke external references. It does not enforce exclusive
ownership or coordinate concurrent mutation. It imports `ui-sdk` only when the
adapter itself is imported; the headless core remains independent of it.
`ui-sdk.destroy` now deletes mirror entries instead of keeping null-valued
keys for every old node generation. Looking up a destroyed ID still yields `?`,
but enumerating `app.mirror` no longer includes those old keys. In one local
headless 10-cycle probe, the mirror ended with 11 keys before the change and one
(the root) afterward. This is a key-count observation, not a heap or RSS result.

## Validation and scope

`test/app-core.test.oak`, `test/app-core-events.test.oak`,
`test/app-core-gui.test.oak`, `test/app-core-ui.test.oak` and
`test/app-core-worker.test.oak` cover lifecycle, bounds, explicit errors,
reentrancy, event-name mutation and cleanup. Run:

```sh
magnolia test/main.oak app-core app-core-events app-core-ui app-core-gui app-core-worker
magnolia -b test/main.oak app-core app-core-events app-core-ui app-core-gui app-core-worker
tools/conformance.sh -m /path/to/magnolia app_core app_core_events app_core_limit static_property_global app_core_ui app_core_gui
go test ./test/go -run '^(TestAppCoreUnoptimizedBackends|TestAppCoreGUIFacadeHeadless)$' -count=1
```

The conformance fixtures use explicit outputs and exercise selected behavior in
tree, VM, JS, generated Go and C when their toolchains are installed. The Go
integration test also checks selected generated fixtures with `--no-optimize`.
The UI fixture has passed tree, VM, JS, generated Go and generated C locally;
its generated-C build is comparatively slow. The CI smoke includes it. The
GUI event fixture has passed tree, VM, JS, generated Go and C. The
latest-lane adapter has focused tree/VM and JavaScript checks; it has not
been qualified with real concurrent worker hosts.
The event adapter tests also run 300 sequential subscribe/emit/dispose cycles on
one bus, checking delivery and listener counts. This is a bounded lifecycle
regression, not a heap-retention measurement or long-duration soak.
These are not proof of general backend, asynchronous, real-window or platform
parity. Magnolia hints were run on the core, adapters, fixtures and touched UI
and event libraries. A suggested `if` flattening and an intermediate binding
were applied; suggestions that would move a declaration below its use, remove
a positional callback parameter, or change the constructor form were not
applied without a semantics-preserving proof.

Independent generated-C issues remain: a closure can see a stale
value when an outer local is rebound after the closure is created, and repeated
unused `_` parameters can generate duplicate C parameter names. A polymorphic
computed object key's call was omitted from integer-specialization analysis;
that case is now covered by `test/conformance/c_polymorphic_key`. A separate
problem remains: a function called with integer arguments and also passed as a
value can be incorrectly specialized for an indirect string call in generated C.
See `test/c-specialization-escape.integration.oak` for a reproducer; it is not
part of the passing conformance corpus. This adapter
uses shared object fields rather than relying on that rebinding, and the event
bus uses distinct unused parameter names; these are local workarounds, not
general compiler fixes.

The broader staged design and library integration map are in
[memory, class and app-core plan](memory-class-app-core-plan.md). App scopes are
resource-management boundaries, **not security sandboxes**; macros, FFI,
`foreign`, native pointers and host APIs retain their existing authority.

## Shader image compositing

`gui-image-composite.composite(base, foreground, x, y, opacity)` creates a new
bounded opaque ARGB image by placing a foreground image over a base image. It
clips to the base, uses one integer opacity from 0 to 255, rounds channel
blends to the nearest integer, and leaves both inputs unchanged. Images obey
the existing 4096-dimension and 81,920-pixel limits and must contain opaque
ARGB pixels. `gui-shader-raster.composite` and `GUI.shaderCompositeRaster`
expose the same operation; the
result can be presented with `GUI.shaderDrawRaster`. This is CPU compositing,
not per-pixel alpha, color-managed blending, GPU acceleration or tgfx parity.

### One-shot app events

`app.once(event, handler)` subscribes through the owning scope and releases
the listener before calling the handler. Reentrant emissions therefore do not
deliver it again. It returns the same ownership token contract as `app.on`;
release or disposal before the event cancels delivery.
