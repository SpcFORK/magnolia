# Managed nested GUI windows: current boundary

`gui-window-nest` and the `GUI` child-window wrappers provide an experimental,
host-independent **managed tree**, not native child windows or embedded UI
viewports. A parent can own children with parent-relative bounds, visibility,
z-order, and individual event buses. Children can own descendants.

```oak
gui := import('GUI')
// parent := an open GUI window
// panel := gui.createChildWindow(parent, { x: 10, y: 20, width: 160, height: 90 })
// button := gui.createChildWindow(panel, { x: 4, y: 4, width: 50, height: 24 })
// gui.onChild(button, :click, fn(e) print(string([e.x, e.y])))
// gui.routeChildInput(parent, :click, { x: 20, y: 30 })
// gui.destroyAllChildren(parent) // explicitly when shutting down
```

Creation requires an open `:ok` parent. `childWindowAt` selects the topmost
visible direct child within the parent bounds in parent-local, half-open
coordinates; higher z is on top,
and later insertion wins equal-z ties. Bringing to front/sending to back changes
z. `childToParentCoords` and `childToLocalCoords` convert between a child and
its direct parent. `childToWorldCoords` converts child-local coordinates to
root-window client coordinates. Reparenting requires the same backend and
rejects closed nodes and cycles before modifying either tree.

`routeChildInput` must be called explicitly with a pointer event whose `x` and
`y` are local to the supplied parent. It finds the deepest visible child under
the point and emits on its event bus. If no listener receives it and the
child's `bubbleInput` is true, it bubbles to the parent in that recipient's
local coordinates. Each recipient gets a shallow copy; the supplied payload is
not mutated. The synchronous event bus reports a **listener count**, not a
handler return value; `false` from a handler does not request bubbling. The
result is the count at the recipient where delivery stopped. Keyboard focus,
pointer capture, automatic platform event forwarding and input for child
content extending outside its parent are not implemented; hit testing is
parent-clipped even when the legacy `clipped` option is false.

`destroyChildWindow` explicitly destroys a subtree and detaches it;
`destroyAllChildren` explicitly destroys a parent's descendants. Closing a
native parent does **not** yet automatically invoke either. Call them before
closing the parent.

## Rendering limitation

Child surfaces are not yet wired to `gui-canvas`'s surface/parent registry and
are not automatically painted, clipped or composited on Windows, Linux, or Web.
`compositeChildWindows` and `compositeAllRecursive` return an error when there
are children instead of reporting a successful no-op. Do not draw directly to
these managed children as if they were native windows. The tests exercise tree,
z-order, coordinate conversion, explicit input and lifecycle without a display;
they do not establish platform rendering, accessibility or screen-reader support.

For a retained-UI node hosting a clipped graph as a separate host overlay, see
[ui-viewport.md](ui-viewport.md). A future integration needs explicit layout
synchronization, one authoritative coordinate system and event router, child
surface ownership, clipping, paint order, focus and host lifecycle. None of
those connections should assume that nested child composition already works.
