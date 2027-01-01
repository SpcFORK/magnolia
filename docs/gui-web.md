# gui-web

Canvas/WebGL middleware helpers for web and JS runtimes. Implements a command queue model that records drawing and WebGL calls into `window.messages`.

Key exports

- `createCanvas(window, id?, options?)` — configure canvas metadata
- `fillRect` and `drawText` — emit the regular web frame commands using GUI-compatible signatures
- `createBrowserHost(engine)` — return the JavaScript browser API for an explicit module export; `installBrowserHost(engine)` remains available for classic-script hosts that deliberately want a global
- `initWebGL(window, contextName?, attrs?)` — initialize WebGL middleware
- `webglCreateShader`, `webglCreateProgram`, `webglUseProgram`, `webglDrawArrays`, `webglFlush` — command-recording shims

Notes

- The web backend does not call native host APIs directly; it records operations for a host bridge to execute.
- [web-sim](web-sim.md) provides a deterministic mock host for command, input,
  resource and native Wasm integration tests; it does not render a browser.

## Explicit local invalidation after context loss

`GUI.invalidateWebGLResources(window)` (also exported by `gui-web`) is an
opt-in bookkeeping operation for a host that has detected an actual WebGL
context loss. It discards the window's pending local message/command queues,
shader/program/buffer records, active program and shader-program cache. It
returns `{type: :ok, droppedMessages: N}` and keeps the next resource ID
monotonic, so a later render records new IDs instead of reusing invalidated
ones. Other windows are unaffected. It returns an error for non-web backends.

This operation intentionally drops **all pending messages**, including canvas
commands, and does not revoke callbacks already delivered to `webBridge`, clear
queues held by the host, delete GPU objects or report a restored context. The
host must stop submissions, discard or fence its own stale work, handle the
browser context-loss and restoration events, reinitialize the actual context,
and call for a redraw only after restoration. Old externally held program or
shader objects are not made safe to use. This is not an automatic browser event
handler, acknowledgment protocol, GPU resource manager, or a guarantee of
recovery. `test/conformance/webgl_context_invalidation.oak` checks local
invalidation and subsequent command regeneration with a mock window; it does
not create or execute a browser WebGL context.

## Browser presentation

[`web-browser`](web-browser.md) uses `gui-web` frame commands for the Canvas
preview. `fillRect`, `drawLine`, and `drawText` also provide shared command
entry points for producers such as the bounded Java applet host; `drawText`
accepts an optional font. Its generated JS library also presents HTML inside a sandboxed host
iframe; that is a host-browser rendering path, not a native Magnolia DOM/CSS/JS
engine. `web-sim` remains a deterministic command/transport host.
