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
- The same packed-image planning is used by `applet-gui` for bounded applet
  raster images. An experimental Windows DIB path failed a native parity check
  and was not retained; the established row-run renderer remains in use.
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
/tmp/magnolia --no-hints bench/bench-gui-render.oak
/tmp/magnolia --no-hints bench/bench-shader-buffer.oak
```

The first benchmark measures Oak command generation and run planning, **not**
a browser, native API, GPU, frame rate, or startup. Compare binaries built
from each revision on the same idle machine, using repeated interleaved runs.
Correctness tests compare commands, run geometry, and WebGL command state in
both Oak execution modes. Real desktop/DPI and browser visual checks remain
necessary.

## Bounded compositor fast paths (2026-11-26)

`gui-image-composite.composite` now copies without per-pixel clipping for
fully offscreen or zero-opacity input, and copies a canonicalized foreground
pixel instead of doing three channel blends at full opacity. Input validation
and separate output ownership remain in place. The independent differential
fixture exercises 336 combinations of offsets (including large values),
opacities and signed/wide opaque inputs in both tree and bytecode modes. It
also checks ownership and invalid foreground rejection even when offscreen.
The existing cross-backend fixture checks representative output; this work does
not add pixel alpha or change the documented size cap.

On Linux x86-64, Intel Xeon 2.60 GHz, Go 1.26.0, `GOMAXPROCS=1`, five
alternating fresh-process samples per mode of `bench/gui-composite.oak` (three
128×128 full-opacity overlays; includes startup, imports, validation and output
checks), measured wall time was:

| Mode | Before median (range), ms | After median (range), ms | Median ratio |
| --- | ---: | ---: | ---: |
| Tree | 2509.8 (2308.6–3586.2) | 1557.1 (1506.9–1886.6) | 1.61× |
| Bytecode | 2242.4 (2232.2–2391.0) | 1498.7 (1388.2–1599.4) | 1.50× |

The range is noisy, particularly in tree mode. This measures one opaque CPU
workload, not other opacity levels, real presentation, GPU work, 3D rendering,
or competitor performance. Raw samples are in ignored
`tmp/gui-composite-benchmark.json`; the before and after binaries were built
from an uncommitted worktree and are also ignored, so exact reproduction later
is not guaranteed. Their SHA-256 hashes were
`cfe87f327d62b79438629e8370a6872e57ae8aac54806938a7d27400bb019724` and
`78e90a0b446ca16eba250017364190bb2a00d283f5aa446a6b24bfcd2d47e895`.
For a new comparison build two versions and run
`python3 bench/bench-gui-composite.py --before PATH --after PATH --runs 5`
on an otherwise idle host.

The broader staged design and qualification gates are in
`gui-2d-3d-pipeline-plan.md`.
