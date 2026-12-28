# Presenting retained DrawLists (`gui-drawlist`)

`gui-drawlist` translates a UI core DrawList into drawing callbacks. It does
not create a window or drive a frame loop. A complete headless pipeline is in
[samples/ui-guide.oak](../samples/ui-guide.oak).

`presentGUI(gui, window, list)` adapts the GUI facade. On Windows, call it
between a successful `gui.beginFrame` and `gui.endFrame`; on web it queues
commands for a host. It rejects colors with non-opaque alpha. Scissors need
backend clipping: Windows and the web command queue supply callbacks, but
Linux lacks equivalent clipping. Rounded fills and styled text depend on the
provided GUI callbacks; borders are approximated with rectangles.

`present(deps, window, list)` allows a custom adapter. Required callbacks are
`fillRect(window,x,y,w,h,color)` for clears and rectangles and `drawText` or
`drawTextStyled` for glyphs. Scissors require both `pushClip` and `popClip`.
The list is checked for supported operations and balanced clips before any
callback. A returned `{type: :error}` stops subsequent drawing and triggers
best-effort clip restoration; callback exceptions are not caught. Some
operations may already have drawn when a later callback fails.

`hash(list)` returns the UI core's deterministic DrawList hash, useful in
regression tests, not as an end-to-end GPU or visual validation.
