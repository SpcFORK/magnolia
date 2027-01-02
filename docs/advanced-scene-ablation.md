# Advanced app, GUI and shader scene: samples and ablations

These are bounded vertical slices, not an engine benchmark or a claim that a
window, GPU or browser host has been tested. From the repository root:

```sh
go build -o ./magnolia .
./magnolia --no-hints samples/advanced-scene-headless.oak
./magnolia --no-hints samples/advanced-scene-web-bridge.oak
./magnolia --no-hints samples/advanced-macro-timeline.oak
python3 tools/ablate-advanced-scene.py --magnolia ./magnolia
# Optional, needs a supported native display; close the window to finish:
./magnolia --no-hints samples/advanced-scene-window.oak
```

- **Headless scene:** a scoped `app`, retained text, event subscription, bounded
  simulation world and fixed-step clock are driven through five ordered input
  rounds. It bakes two tiny CPU shader panels once, composites a marker,
  records a GUI 2D rectangle and presents the retained overlay to a command
  sink. It uses the built-in `validate`, `guard`, `with_resource`,
  `state_machine`, `match` and `comprehend(:array, ...)` macros. It verifies
  normal-path app/world disposal. The returned shader pixels and GUI commands
  are separate outputs: the sample does not rasterize text into the image.
- **Web bridge:** three rounds draw a baked opaque panel followed by updated
  app text through `GUI.shaderDrawRaster` and `gui-drawlist.presentGUI`. A
  mocked `webFrameBridge` captures the actual ordered commands and pixel data.
  It does not create a browser, canvas or WebGL context.
- **Macro timeline:** `advanced-macro-timeline.oak` combines `:zip`, `:scan`,
  `:array_indexed`, `:find_index`, `:some`, `:reduce`, `validate`, `guard`,
  `with_resource`, `state_machine` and `binary_layout`. It demonstrates a zip
  length error, cleanup after a normal return, and a rejected short packet.
  Its inputs are fixed valid values: `:scan` does not automatically stop on
  error values, and the two-byte example is not a general serialization or
  replay format.
- **Native window:** an optional interactive host presents a cached CPU panel
  and app overlay until the user closes the window. It owns the window through
  the app scope. The layout and panel dimensions are fixed; resizing can make
  the panel no longer fit. It has only been checked for graceful failure with
  no X11 display, not exercised on an actual native window. Render errors ask
  the native loop to close; that close path also needs live-host testing.

## Semantic ablation results

`tools/ablate-advanced-scene.py` copies the sample source to temporary files,
changes one operation at a time, and checks exact expected output in native tree
and bytecode modes. It does not modify the samples. The bridge's deliberate
four-command assertion reports an error when an ablation changes that contract.

| Variant | Observed result | What it demonstrates |
| --- | --- | --- |
| Bridge baseline | Three frames; first commands are `frame_begin`, `image_data`, `text`, `frame_end` | CPU image precedes retained text without a clearing DrawList. |
| `frame()` instead of `frameOverlay()` | First frame inserts a `rect` clear between `image_data` and `text`; the sample stops with `unexpected bridge commands` | A full retained frame clears the host-drawn background. The check records commands, not visible pixels. |
| Omit `shaderDrawRaster` | First frame has `frame_begin`, `text`, `frame_end`; the sample stops with `unexpected bridge commands` | The app/UI overlay does not implicitly create or submit the shader image. |
| Catch-up cap 3 | Six updates, two dropped steps, running positions `[2, 4, 7]` | A long frame explicitly drops excess simulation work. |
| Same inputs, cap 10 | Eight updates, no dropped steps, running positions `[2, 4, 9]` | Changing the cap changes simulated history; this is not an optimization comparison. |

The headless, bridge and macro samples are checked against exact output by
`TestAdvancedSceneSamples` in tree and bytecode modes. At this revision the
headless and bridge samples also matched their native output as generated
JavaScript under Node and generated Go. The macro timeline additionally matched
on generated C. The `app_text_overlay` fixture exercises the new app facade
methods across native, bytecode, JavaScript, Go and generated C. The focused
app, shader and raster suite passed 399 tests in each of native tree and
bytecode modes. Those checks are limited to the exercised inputs, not blanket
backend guarantees.

## Gaps exposed by these slices

1. The retained DrawList has no shader/image resource node or GPU host image
   table. The later [CPU image store](gui-image-store.md) adds bounded copied
   images and explicit revisions, but callers must still bake, update, place
   and draw them before an overlay. There is no automatic theme/resize cache
   invalidation.
2. The app scope does not create a window, schedule frames, convert event time
   into a clock policy, own a renderer/GPU device or recover from panics.
   `frame()` and `frameOverlay()` each advance a separate fixed UI tick.
3. CPU panel/compositing is bounded and opaque; per-pixel alpha, color
   management, GPU shader parity and GPU readback are not established.
4. The mock bridge proves only ordered commands and supplied ARGB values. It
   does not establish browser display, font/layout fidelity, actual input,
   X11/Windows visual correctness, resize behavior, or device-loss recovery.
5. The world remains a position store, not an ECS or physics system; fixed
   updates and input ordering are application-owned. The macro-generated state
   machine is finite and synchronous, and validation is shallow. Macro expansion
   is trusted code, not a sandbox or a full hygiene/type system.
6. Generated C still has known indirect-specialization and global-proof
   divergences; this complex sample is not qualified on C. See
   `magnolia-engine-capability-roadmap.md` and `test/conformance/KNOWN`.

A report-only hints scan completed for `lib/app.oak` and the four samples;
findings remain. In particular, the suggested removal of unused GUI callback
parameters would change callback signatures, and the suggested atom conversions
would change the string-based state-machine contract. The nested error checks
and literal transition tables were not bulk-rewritten or suppressed.

Next useful gates are a retained DrawList image-resource/invalidation contract,
a real browser-host command consumer with screenshot/input tests, native resize and
presentation tests, and reproducible stage measurements. None of these
ablation results is evidence of a speedup or a competitor comparison.
