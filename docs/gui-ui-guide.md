# Building a GUI with the retained UI

This guide connects the window facade (`GUI`) to the retained UI (`ui-sdk`,
`ui-core`, `ui-surface`) and the DrawList presenter (`gui-drawlist`). For the
full API, see [GUI](gui.md), [UI viewport](ui-viewport.md), and
[rendering performance](gui-performance.md).

## First: run a headless frame

```sh
magnolia --no-hints samples/ui-guide.oak
# frames: 1, commands: 6
magnolia --no-hints -b samples/ui-guide.oak
```

The sample builds an actual retained tree, changes a label, advances a UI
frame and passes its DrawList to a **web command queue**. Its `webFrameBridge`
receives a frame batch. It does not open a native window, run browser Canvas,
or prove pixels appeared; a browser host must interpret those commands.

The essential tree construction is:

```oak
ui := import('ui-sdk')
surface := import('ui-surface')
app := ui.createApp({ width: 320, height: 180 })
root := ui.View(app, surface.ROOT_ID, 'flex flex-col gap-2 p-4 bg-slate-50')
title := ui.Text(app, root, 'Hello, Magnolia', 'text-lg text-slate-900')
count := ui.Text(app, root, 'Count: 0', 'text-base text-slate-700')
ui.setText(app, count, 'Count: 1')
list := ui.frame(app)
```

A `View` or `Text` call returns a node ID, not a widget object. Retain IDs
needed for updates. The SDK mirror records tree structure; the core owns the
layout and drawing state. `ui.frame` advances the simulation by a fixed 1/60
second and emits a full DrawList, including a clear. `ui.frameOverlay` omits
the clear for composition over an existing background. For a custom timestep,
use `ui-core.tick(app.core, dt)` followed by `ui-core.draw` or `drawOverlay`
without also calling `ui.frame` that frame.

## Present on a native window

1. `gui := import('GUI')` and `drawlist := import('gui-drawlist')`.
2. Create a window with `gui.createWindow(title, width, height, options)` and
   check `window.type = :ok` before continuing. Show it with `gui.show(window)`.
3. Create the retained UI tree once, outside the frame callback. Update state
   and nodes in response to input; avoid rebuilding the tree each frame.
4. In the `gui.run(window, onEvent, onFrame)` frame callback, call
   `gui.beginFrame(window)`, check the result, then call
   `drawlist.presentGUI(gui, window, ui.frame(app))`. Check that result and
   always pair a successful begin with `gui.endFrame(window)` on ordinary
   control-flow paths. See [the GUI frame and loop API](gui.md)
   and [the surface demo](../samples/ui-surface-demo.oak).
5. Close the window when finished; close separately owned audio players and
   other resources as well. Keep native GUI calls on the correct GUI thread.

A frame callback for that pattern can look like this (the surrounding program
creates and shows `window`, constructs `app`, and runs the loop):

```oak
fn onFrame(window, dt) {
    started := gui.beginFrame(window)
    if started.type = :ok {
        true -> {
            painted := drawlist.presentGUI(gui, window, ui.frame(app))
            ended := gui.endFrame(window) // also run after a presenter error
            if painted.type = :error -> print('UI draw failed: ' + string(painted))
            if ended.type = :error -> print('Frame end failed: ' + string(ended))
        }
        _ -> print('Frame start failed: ' + string(started))
    }
}
gui.run(window, fn(window, event) ?, onFrame)
```

The `dt` callback parameter is elapsed seconds; `ui.frame` deliberately uses
its fixed timestep instead. `gui.run` drives the native loop; the web backend
returns after an idle turn and needs the host to schedule subsequent turns.
Handle native creation and loop errors, events and shutdown in the surrounding
application; see [the immediate-mode sample](../samples/gui-sample.oak).
The snippet has not been validated on every native platform.

On Windows, `gui.rendererInfo(window)` distinguishes a candidate backend from
one that reported a successful frame. `layer2D: 'gdi'` opts out of GPU probing;
other candidates can fall back. Linux currently uses X11; native macOS window
creation is unsupported. The web facade queues commands for a host. See
[GUI backend details](gui.md) and
[Windows presentation](gui-native-win.md). A successful DrawList conversion
is not proof that the user saw correct pixels.

## Interaction, resize and styles

- `ui.hitTest(app, x, y)` returns a painted node ID. The application must map
  IDs to actions and update focus, active state, labels and application data;
  the retained tree is not an automatic accessible widget toolkit. Use the
  input APIs described in [GUI](gui.md), and translate physical pointer
  coordinates to the UI's logical coordinate space where needed.
- Set core dimensions and invalidate layout when the host size changes; do not
  assume the initial `width` and `height` track a resized window automatically.
  For an embedded drawing region, use `ui-viewport.metrics` and `pointer`;
  read its [clipping and input limitations](ui-viewport.md) first.
- Use `ui.setText`, `ui.setClass`, and `ui.destroy` for the SDK mirror to stay
  in sync. Lower-level `ui-core` mutations bypass parts of that mirror.
  Class strings are a bounded utility grammar, not arbitrary CSS; inspect
  [`style-bake.compileClassString`](style-bake.md) and its result for supported utilities.
- DrawList colors are opaque ABGR values from `ui-surface.rgb` / `abgr`;
  `presentGUI` rejects non-opaque colors. GUI `rgba` pre-composes over a
  specified background instead of providing general alpha compositing.
- Text metrics are approximate; font availability varies. Rounded borders,
  clipping, opacity, keyboard navigation, screen readers and high-contrast
  presentation have backend or implementation gaps. Linux masks do not provide
  the same clipping as Windows; web clipping depends on host support. Test on
  real target devices and provide reduced-motion alternatives yourself.

## Updating, hit-testing and animating a tree

Keep the IDs returned by `View` and `Text`; they are not objects. For example,
this continues the headless tree above after at least one frame has performed
layout:

```oak
hit := ui.hitTest(app, 24, 24) // 0 when nothing is hit
if hit = count -> ui.setText(app, count, 'Selected')
ui.setFocus(app, hit)          // app decides which IDs are focusable
ui.setActive(app, hit)
started := ui.animate(app, root, 'translateX', 20, 1, :linear)
if started.type = :error -> print(string(started))
list := ui.frame(app)         // advances one fixed 1/60 s tick
```

The app maps host input to logical coordinates and decides what each ID means;
clicking a text child can return that child's ID instead of its parent. A hit
is not automatic activation, keyboard handling, or accessibility. Use
`ui.cancelAnim(app, id, property)` to stop a track; explicit writes do not
implicitly cancel it. Supported animated numeric properties are `width`,
`height`, `translateX`, `translateY` and `radius`, with finite positive
duration. The current property must resolve to a number. The core supports
`:linear`, `:in`, `:out`, `:inOut` and bounded Bézier easing from
`animation.bezier`; check the returned result. At most 256 tracks are active.
Destroying a node removes its subtree and tracks; node IDs can become stale.

A frame is a data description, not a display surface. `ui.frame` performs one
fixed tick and includes a clear; `ui.frameOverlay` also ticks but omits that
clear. For a variable timestep use `ui-core.tick(app.core, seconds)` once and
then `ui-core.draw(app.core)` (or `drawOverlay`) rather than calling `ui.frame`
as well. Render only after successful `gui.beginFrame`, always end a begun
frame on ordinary return paths, and check presenter errors. An error may happen
after earlier drawing commands have already been issued.

## Pick the right layer

| Task | Starting API | Important boundary |
| --- | --- | --- |
| Window, loop, immediate shapes | [GUI](gui.md), [gui-draw](gui-draw.md) | Native availability and frame lifecycle depend on backend |
| Retained tree and text | [ui-sdk](ui-sdk.md), [ui-core](ui-core.md) | Flex and styles are subsets; input routing belongs to the app |
| Record/present a frame | [ui-surface](ui-surface.md), [gui-drawlist](gui-drawlist.md) | Presenter rejects alpha; clip support differs |
| Window events and input | [gui-events](gui-events.md), [gui-input](gui-input.md) | Message details and host bridges vary by backend |
| Images and projected sprites | [projected-image](projected-image.md), [gui-assets](gui-assets.md) | Bounded opaque GUI path; retained DrawList has no image opcode |
| CPU shaders or shader source | [gui-shader](gui-shader.md) | Generated shader snippets are not proof of GPU execution |
| Sound and video | [gui-audio](gui-audio.md), [gui-video](gui-video.md) | Close players yourself; video drawing has bounded opaque inputs |
| Accessibility and file drops | [gui-accessibility](gui-accessibility.md), [gui-filedrop](gui-filedrop.md) | Metadata/callback support is not a native accessibility or OLE provider |

## Next steps

- [Headless retained UI and simulator example](../samples/ui-surface-demo.oak)
- [UI viewport example](../samples/ui-viewport-demo.oak)
- [Immediate-mode shapes and windows](gui.md)
- [Shader and pixel generation](gui-shader.md)
- [Input, accessibility, and native limits](gui-accessibility.md)
- [Library inventory and documentation links](library-index.md)

## Loading UI configuration

For an opt-in, bounded file/VFS read followed by shallow schema validation,
see [`config-files`](config-files.md) and `samples/ui-config.oak`. The sample
uses the validated title to build a headless retained UI and inspects its draw
commands; it does not render native or browser pixels. Existing parsers and
UI APIs are unchanged. Read the loader limitations before using it with
untrusted inputs or generated bytecode.

## Indexed PNG assets

The [`GUI` indexed-PNG API](gui-assets.md) composes bounded
`foreign(:png)` loading with the existing packed-image presenter. The shared decoder supports indexed and common 8-bit PNG color types, while
the presenter rejects alpha; see
the guide for size and backend limits. `test/gui-assets.integration.oak`
checks a recorded web command, not displayed pixels.

The `samples/ui-guide.oak` headless command-frame example is also built to
JavaScript and exercised under Node and a browser-like VM without Node globals.
This validates command generation only, not a real browser, canvas, WebGL, GPU,
or native display. Validate rendering and interaction on the intended host.
