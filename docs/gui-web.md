# gui-web

Canvas and WebGL helpers for the GUI facade. Browser windows present Canvas 2D and a bounded WebGL command set; recorder-only windows still record commands in `window.messages` without presenting them.

Key exports

- `createCanvas(window, id?, options?)` — configure canvas metadata
- `fillRect` and `drawText` — emit the regular web frame commands using GUI-compatible signatures
- `createBrowserHost(engine)` — return the JavaScript browser API for an explicit module export; `installBrowserHost(engine)` remains available for classic-script hosts that deliberately want a global
- `initWebGL(window, contextName?, attrs?)` — create a browser WebGL context, or configure a recorder
- `webglCreateShader`, `webglCreateProgram`, `webglUseProgram` — compile, link and use shaders
- `webglCreateArrayBuffer(window, values)` and `webglBindAttribute(window, program, name, buffer, size)` — upload up to 65,536 finite floats and bind a float vertex attribute
- `webglClearColor`, `webglViewport`, `webglClear`, `webglDrawArrays`, `webglFlush` — submit and present

Notes

- `GUI` creates a Canvas 2D surface automatically in a browser. WebGL is
  initialized on first use (or explicitly to choose WebGL 2 or context
  attributes), in a separate, detached canvas. A flush copies its current
  output into the Canvas frame at the flush position, so 2D commands before
  and after it remain ordered. This copy has a performance cost; it is not a
  direct swapchain presenter. Browser context, compilation, link and GL errors
  return `:error`. Shader, program and buffer handles belong to their window.
- This is not a complete WebGL binding: uniforms, textures, indices, arbitrary
  buffer updates and automatic context-loss recovery are not yet implemented.
  Native Vulkan/OpenGL and Node presentation are not provided by this path;
  Node `GUI.createWindow` currently returns an error.
- The standalone recorder is not a renderer. Successful recorded operations
  alone do not establish that a host executed or presented them.
- [web-sim](web-sim.md) provides a deterministic mock host for command, input,
  resource and native Wasm integration tests; it does not render a browser.

## Explicit local invalidation after context loss

`GUI.invalidateWebGLResources(window)` clears local queues, resource records
and shader caches. For a browser context it also attempts to delete its WebGL
programs, shaders and buffers and rejects old handles. IDs remain monotonic.
It drops **all pending messages**, including Canvas commands, and cannot retract
work already delivered to a bridge. It does not automatically handle browser
context loss or recreate resources: clients must stop submission and rebuild
their resources after the context is restored. Operations while the context is
lost return an error. A recorder remains a deterministic mock; it does not
exercise a browser context.

## Browser presentation

[`web-browser`](web-browser.md) uses `gui-web` frame commands for the Canvas
preview. `fillRect`, `drawLine`, and `drawText` also provide shared command
entry points for producers such as the bounded Java applet host; `drawText`
accepts an optional font. Its generated JS library also presents HTML inside a sandboxed host
iframe; that is a host-browser rendering path, not a native Magnolia DOM/CSS/JS
engine. `web-sim` remains a deterministic command/transport host.
