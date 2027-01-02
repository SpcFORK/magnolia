# Retained UI SDK (`ui-sdk`)

Start with the [GUI/UI guide](gui-ui-guide.md) and the runnable
[headless example](../samples/ui-guide.oak). `ui-sdk` constructs a retained
`ui-core` tree and maintains an application-side mirror; it does not create a
window or dispatch input by itself.

```oak
ui := import('ui-sdk')
surface := import('ui-surface')
app := ui.createApp({ width: 320, height: 180 })
box := ui.View(app, surface.ROOT_ID, 'flex flex-col p-4 bg-slate-50')
label := ui.Text(app, box, 'Ready', 'text-base text-slate-900')
ui.setText(app, label, 'Working')
drawList := ui.frame(app)
```

- `createApp(options)` creates the core, a style table, and a root mirror;
  options include `width`, `height`, and an optional `styles` table.
- `View(app, parentId, classString, opts?)` and
  `Text(app, parentId, text, classString, opts?)` create nodes and return IDs.
  They return an error object if insertion fails, and discard the uninserted
  node instead of adding it to the mirror. An optional `opts.style` object
  applies individual core properties. Class
  strings use the bounded `style-bake` grammar, not general CSS.
- `setText`, `setClass`, and `destroy` update the SDK mirror and core.
  `mirrorNode(app, id)` reads the mirror. Do not assume direct `ui-core`
  mutations update the mirror.
- `frame(app)` advances one fixed 1/60-second tick and returns a full DrawList.
  `frameOverlay(app)` returns a no-clear overlay after the same tick. Do not
  call both to render one logical tick unless two ticks are intended.
- `hitTest(app, x, y)` returns the topmost painted node ID or `0`; `setFocus`
  and `setActive` set IDs. Event routing and widget semantics remain the app's
  responsibility. Child text may be the hit target, not its parent.
- `animate(app, id, prop, to, duration, easing)` and `cancelAnim(app, id, prop)`
  return result objects. Supported numeric properties, timing, limits and a
  complete composition example are in the [GUI/UI guide](gui-ui-guide.md).
- `image` exposes the immediate projected-image adapter. It is not a retained
  image DrawList opcode; see [projected images](projected-image.md).

Use [gui-drawlist](gui-drawlist.md) to present a list inside a GUI frame. The
layout is a flex subset; text metrics are approximate. Alpha composition,
clipping, keyboard navigation and accessibility have limitations described in
the guide. `ui-sdk` is not a full browser DOM or CSS engine.
