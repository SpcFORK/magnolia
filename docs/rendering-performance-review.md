# Rendering performance review

## Scope and reference

The repository inventory contains 311 top-level Oak libraries (at this review):
68 GUI/backends, 7 retained UI/style, 6 installer, 21 image/media/GPU/compute,
35 embedded-runtime/graphics clients, 51 compiler/build, 29 platform/runtime,
and 94 other libraries. These are name-based inventory groups, not a claim of
311 individual audits. This review followed the rendering and UI paths through
`GUI`, `gui-draw*`, `gui-pixels`, `gui-image`, `gui-shader*`, `gui-web`, native
presenters, `ui-core`, `ui-sdk`, and the installer renderers. The remaining
libraries have not received a detailed correctness or performance review.

[KAPLAY](https://github.com/kaplayjs/kaplay), examined at commit
`b7719cecc4fd590a862cdd8000d16b39d43bbae1`, is a useful reference: it
accumulates compatible geometry and flushes when render state changes, a buffer
fills, or a frame boundary is reached. Magnolia's APIs and CPU/GDI/X11 paths
are different; they do not become a WebGL batch renderer by using this idea.
In particular, arbitrary commands must not be reordered across clipping,
transparency, callbacks, or state changes.

## Changes and remaining opportunities

- `gui-shader.renderBuffer` (also used by `gui-video`) reads already-bounded
  pixels directly rather than repeating a general bounds-checked function call
  for every pixel. Sparse
  pixels are still black, and exact horizontal runs are emitted in order.
- `gui-pixels` plans the same validated, non-overlapping runs without building
  per-row index lists. X11 still groups these disjoint opaque runs by color.
- Windows packed-image rendering submits a single top-down BGRX DIB, retaining
  the existing validated row-run implementation as a fallback. The ARGB input,
  full-image bounds check, opaque-only contract, and run-count metadata remain.
  The same GUI path is used by `applet-gui` for bounded applet raster images.
- WebGL shader programs are cached per context and source, and rebound after
  a different program is selected. Resource creation remains a web command;
  this is not proof of browser compilation, context-loss recovery, or GPU speed.
- Installer shader work and retained overlay/contour caches are described in
  `oak-installer.md`. They do not establish the cause of an installer timeout.

Useful next measurements include the cost of DIB conversion for different image
sizes, native X11 and GDI presentation on real hosts, retained DrawList emission,
3D rasterization, GPU resource/context lifecycle, and browser command transport.
The current WebGL interface does not implement KAPLAY's general geometry batch.
High-color-count X11 images may still create many batches; native alpha
compositing and cross-backend clipping are not guaranteed by the packed-image
API. Optimizing those requires separate semantics and host tests.

## Reproducing portable benchmarks

```sh
go build -o /tmp/magnolia .
/tmp/magnolia --no-hints tools/bench-gui-render.oak
/tmp/magnolia --no-hints tools/bench-shader-buffer.oak
```

The first benchmark measures Oak command generation and run planning, **not**
a browser, native API, GPU, frame rate, or startup. Compare binaries built
from each revision on the same idle machine, using repeated interleaved runs.
Correctness tests compare commands, run geometry, bytes and WebGL command state
in both Oak execution modes. Windows GDI has a separate off-screen memory-DC
pixel comparison; real desktop/DPI and browser visual checks remain necessary.
