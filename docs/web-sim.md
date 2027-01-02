# Simulated web host

`web-sim` is a deterministic, in-process test harness around Magnolia's real
`gui-web`, `web-pipeline` and `web-fetch` code. It captures commands and
`debug.inspect` traces, queues fixture responses and provides manually driven
input and frame callbacks. The optional `web-sim-virtual` adapter evaluates
trusted Oak code with that host in its `Virtual` context; `web-sim-wasm`
optionally attaches Magnolia's native Wasm engine. Neither is a browser.

**Security:** This is not a sandbox. Virtual's standard context exposes host
I/O and other runtime capabilities. Do not execute untrusted Oak. Wasm here
uses Magnolia's experimental native engine, not browser `WebAssembly`; do not
use this harness as a security boundary for untrusted modules either.

## Example

```oak
sim := import('web-sim')
pipelineLib := import('web-pipeline')
host := sim.create()
host.route('/shader', {
 type: :resp, resp: { status: 200, headers: {}, body: 'shader text' }
})
pipeline := pipelineLib.WebPipeline(host.window, { transport: host.request })
text := pipeline.fetchText('/shader')
// text.value is ? until a simulated host turn is delivered.
host.pump()
print(text.value) // shader text
pipeline.destroy()
host.close()
```

`routeText(url, body, contentType)` registers a status-200 fixture with a
`content-type` header. All three arguments must be strings. It uses the same
queued transport as `route`; a closed host rejects it. For example, pass a
successful `data-html.serialize(page).value` as the body and `text/html` as
the content type. It does not parse, sanitize, display, or execute the page.

`route(url, envelope)` associates a URL string with a web-fetch-compatible
response envelope (`:resp` with `resp.status`, `headers`, `body`, or `:error`).
`request(requestObject)` returns a real `web-fetch.pending` Thenable; it never
calls the network. Routes are selected by URL, not method or headers, and
resolved when pumped, so a later route change affects queued requests. A missing
route resolves as `:error`. HTTP status interpretation is still the pipeline's
own behavior: a 404 `:resp` is not automatically converted to an error.
`pump()` handles the queue present on entry in FIFO order; requests enqueued by
a callback require another explicit pump. At most 1,024 requests may be queued.
`close()` resolves queued requests as errors, and prevents new requests, events
and ticks. If close occurs in a pump callback, remaining batch items resolve as
errors. Its `cancelled` count covers the separately queued items, not the
remaining items already detached into a running pump.

`host.window` is a `gui-web.createWindowState` with operation and frame bridge
callbacks. `host.operations` and `host.frames` store the actual delivered
objects; the lists are shallow and callers must not mutate stored objects if
using them as snapshots. `host.trace` records `[kind, text]` at delivery using
`debug.inspect`; those strings do not change if the objects are mutated later.
It is intended for small acyclic test data: logging and captured history are not
bounded and inspection is not safe for arbitrary cyclic values. No Canvas,
DOM, renderer, rasterized fonts, device pixel ratio or GPU is simulated.

`host.event({type: :keydown, ...})` sends an event through
`gui-web.dispatchEvent`; drain it with `gui-web.pollEvents`, or consume one
through `GUI.poll`. Known input has a separate FIFO from frame commands, so
`beginFrame` does not discard it. The queue holds at most 1,024 pending events;
additional input returns an error without dropping existing events. `GUI.run`
dispatches at most 64 events from its initial batch per call. The simulator
still requires its caller to drive subsequent turns; it is not an automatic
browser host. For a callback installed via
`gui-web.runFrameLoop` or `pipeline.runFrameLoop`, `host.tick(dt)` invokes one
frame manually, with a delta in seconds between 0 and 86400. There is no wall
clock, browser event loop, animation-frame scheduler or automatic input delivery.

## Virtual and native Wasm adapters

```oak
host := import('web-sim').create()
import('web-sim-virtual').attach(host)
import('web-sim-wasm').attach(host)
// webHost is injected in Virtual; other standard host capabilities remain.
result := host.execute('webHost.event({ type: :keydown, key: \'A\' }).type')
// host.wasm exposes compile, instantiate, call, memRead, memWrite, freeInstance
// and free. The caller owns every returned handle and must free it.
```

Wasm functions delegate to `lib/wasm.oak`. The engine and supported Wasm
features are those of the running Magnolia build; this adapter does not supply
browser imports, WASI, generated Oak VM compatibility, or a JS WebAssembly
implementation. A generated Go bundle returns unavailable errors for native
Wasm host bindings. Handle errors and free instances before modules. The
adapter does not track or free handles automatically.

`WebPipeline` now accepts an optional `transport` in its options. It receives
`{method, url, headers, body}` and must return a web-fetch-compatible Thenable;
without it the existing real fetch path is unchanged. Pipeline `loadShader` and
`loadProgram` propagate the options to their resource loads. Passing explicit
per-call load options replaces, rather than merges with, the pipeline defaults.

## Validation

```sh
go build -o ./magnolia .
for mode in -n -b; do
  ./magnolia --no-hints "$mode" test/main.oak web-sim
  ./magnolia --no-hints "$mode" test/web-pipeline.integration.oak
  ./magnolia --no-hints "$mode" test/web-sim-wasm.integration.oak
 done
node test/web-sim-wasm-node.js
```

The original 18-check core suite passed in native tree, bytecode, generated
JavaScript under Node and generated Go. The expanded 22-check suite was run
in native and bytecode; the compact `web_sim_bridge` fixture, including a
generated HTML route, also matched across those four modes. These tests cover
actual simulated GUI image/text batches, queued input, manual ticks, async
fixture and missing-route delivery, nested Thenables,
context destruction before shader completion, close/cancellation, and Virtual
injection. The 13-check native Wasm integration delivers the shared
`test/fixtures/web-sim-import.wasm` through the pipeline's simulated fixture
transport, compiles it, calls an imported host function, invokes it via Virtual,
checks persistent memory and rejects missing imports, invalid bytes and
out-of-bounds access. It frees both handles. The independent Node
check instantiates the *same binary* using JavaScript's real `WebAssembly`,
checks the corresponding operations and prints the same result line; CI
compares that line to both native execution modes. This is a small differential
case, not Wasm conformance or proof the engines agree generally.

It does not execute Magnolia-generated Oak WAT, use a browser, demonstrate real
networking or sockets, compile real GLSL, present pixels, or validate a browser
WebAssembly API. Captured WebGL commands only exercise Magnolia bookkeeping.

## Text browser composition

[`web-browser`](web-browser.md) can use `host.request` for deterministic
page fixtures, build a headless DrawList, and present through the GUI web frame
bridge. `samples/browser-sim.oak` demonstrates this path. Its native path is a bounded source-tree/text/PNG preview, not a
standards DOM, CSS layout or JavaScript executor. The gui-web host can delegate
actual DOM/CSS/JS/image presentation to an isolated host-browser iframe.
