# UI-hosted 2D viewport (initial host overlay)

`ui-viewport` connects a retained `ui-core` node's layout to an existing GUI
renderer without placing callbacks or handles in the versioned surface ABI.
The application owns the node and renderer. This initial bridge draws a host
**overlay after** UI presentation; it is not yet part of retained paint order.
Later UI siblings and descendants cannot appear over this overlay automatically.

```oak
viewport := import('ui-viewport')
drawlist := import('gui-drawlist')
gui := import('GUI')
// plot := uiSdk.View(app, parent, '', { style: { width: 220, height: 90 } })
// Inside an active frame, after syncing the UI core's size with the window:
// dl := uiSdk.frame(app)
// metrics := viewport.metrics(app.core, plot)
// shown := drawlist.presentGUI(gui, window, dl)
// if shown.type = :ok -> shown <- viewport.drawGUI(gui, window, metrics,
//   fn(w, x, y, width, height) gui.drawLineGraph(w, x, y, width, height,
//       [12, 18, 14, 19, 15], { showPoints: false, showLabels: false }))
// Check shown.type and report errors.
```

`metrics(core, nodeId)` updates dirty layout and returns a node rectangle and
its intersection with the UI window and hidden-overflow ancestors, in integer
logical coordinates with half-open right/bottom edges. Hidden, zero-sized and
fully clipped nodes have `visible?: false`. Detached and stale node IDs return
an error. Sync core dimensions and layout invalidation when the window changes.

`pointer(metrics, x, y)` converts **already logical** coordinates to local
coordinates and indicates whether they lie in the visible clip. If input is
physical pixels, convert it first with the appropriate `gui-resolution` host
mapping. This helper does not perform event routing, sibling occlusion, focus,
pointer capture, DPI detection or camera unprojection.

`drawGUI(gui, window, metrics, callback)` pushes the intersected clip and
calls `callback(window, x, y, width, height)` with coordinates relative to the
mask's translated origin. Use the callback's x/y as the viewport's origin;
these can be negative when an ancestor clips the viewport. A hidden viewport
is skipped. Normal callback error results are returned after attempting to pop
the mask. The caller must invoke it on the GUI thread and outside any unrelated
active mask; exceptions thrown by callbacks are not caught. Use the return
value from each stage. For Windows, an active frame is required.

The bridge currently supports the Windows mask path and the web command queue.
Linux masks do not provide actual clipping, so visible Linux viewports return an
error without invoking the callback. Web requires a host that honors the queued
clip and translation commands. Browser pixels and native rendering have not
been verified by these headless tests. The bridge does not implement 3D viewport
projection, screen-reader semantics, retained layering or automatic input.

Run `samples/ui-viewport-demo.oak` for a resizable graph and
`samples/ui-viewport-bench.oak` for bounded headless timing. The latter measures
command generation only; see [gui-performance.md](gui-performance.md).

For the separate managed child-window tree and its current rendering limits,
see [gui-window-nest.md](gui-window-nest.md). It is not automatically linked to
viewport layout, input, clipping or lifetime.
