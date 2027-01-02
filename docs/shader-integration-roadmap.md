# Shader, UI and performance integration roadmap

This roadmap distinguishes available building blocks from proposed work. It
covers cooperation in both directions: UI and performance infrastructure can
supply shader inputs and scheduling, while shaders can provide reusable visual
and image-processing outputs. The [advanced scene ablation](advanced-scene-ablation.md)
provides runnable app, CPU shader and GUI-bridge examples and explicit gaps.

## Existing building blocks

- `ui-core` owns a retained tree, layout boxes and a dirty-layout flag;
  `ui-sim.virtualNow` supplies deterministic virtual seconds. `ui-sim` does
  not yet place shader images in its DrawList.
- `gui-shader` has CPU fragments, uniforms, resolution-sized sampling cells,
  color/noise/SDF helpers, buffers and parallel sample-row rendering. The
  parallel callbacks must be thread-safe. Its WebGL path requires a host bridge
  and is experimental.
- `gui-shader-raster.bake` accepts a fixed time and produces a bounded opaque
  image for `GUI.shaderDrawRaster` or an encoder. `image-ppm` can export it;
  assets can be embedded through the existing VFS/pack path. This is not yet a
  retained UI image node, a shared cache, or a GPU upload.
- `gui-form.formFrameTimerState` and `formFrameTimerTick` measure frame timing.
  `gui-thread` has queues and worker scheduling; shader parallel rendering
  currently uses its own sample-row path. `docs/gui-performance.md` describes
  renderer optimizations; it is not a `gui-performance` library.

## Module-by-module review

The following describes call sites, not just imports or facade re-exports. It
is not a claim that every helper or host backend is integrated.

| Module | Actual use | Remaining gap |
| --- | --- | --- |
| `gui-shader` | CPU fragment dispatch/buffer sampling and WebGL command dispatch; `installer-view` uses packed colors and blending, `gui-video` creates shader buffers and converts them to/from video frames. `gui-render-core` imports it but has no direct call site. | Presentation, lifetime and real GPU behavior depend on the host; parallel callbacks and native windows remain unqualified. |
| `gui-shader-math` | Used by color/noise/SDF and now the GUI panel material. Its projected mapping delegates to `image-plane`; `test/projected-image.integration.oak` samples it from a CPU fragment and compares an image projection. | Broad vector/easing helpers are not automatically applied to UI; helper exposure is not a renderer. |
| `gui-shader-color` | `ambient-flow` packs its particle pixels; `installer-view` blends through the shader facade; the panel material blends its gradient and edges. | Packed shader RGB differs from GUI ARGB; no color-space management. |
| `gui-shader-noise` | The panel material samples spatial value noise for optional grain. SDF Voronoi also uses hashes. | Parallel grids and CPU/GPU numeric equivalence have not been qualified on real hosts. |
| `gui-shader-sdf` | The panel material actually uses a rounded-box distance and smooth fill to produce its pixels; Voronoi/pattern helpers remain callable. | This is a baked opaque bitmap, not a vector path renderer, alpha mask, or retained UI primitive. |
| `gui-shader-codegen` | `gui-shader.render` calls its WebGL submit/draw functions for web shaders; it also assembles source and invokes external compilers when explicitly requested. | Commands/source are not proof of compiled or displayed GPU output; the panel has no corresponding GPU implementation. |
| `gui-shader-projected` | The facade returns its GLSL/HLSL helper strings; the projected-image integration checks those strings exist. CPU projection uses `image-plane` instead. | No application currently compiles or executes these generated projected helpers; source parity and GPU projection need validation. |
| `gui-shader-raster` | `GUI.shaderBakeRaster` and `shaderDrawRaster` bake/present bounded opaque images; the new panel goes through this path. Composition delegates to `gui-image-composite`. | No retained image resources, alpha blending, GPU upload or automatic caching. |

`GUI.shaderPanelRaster(width, height, opts)` adds a concrete bounded CPU
material: a rounded panel, two-color vertical gradient, optional fixed spatial
grain and opaque background. `opts` contains packed shader RGB `top`, `bottom`,
`background`, `radius` in pixels and `grain` from 0 to 1. It returns an owned
ARGB raster for `GUI.shaderDrawRaster` or `shaderCompositeRaster`, at resolution
1, without registering a shader or relying on a clock. The existing raster
limits apply (4096 per dimension and 81,920 pixels). This is a headless CPU
building block, not evidence of a live window, GPU use or tgfx parity. Noise
uses floating-point transcendental functions; cross-platform bit-identical
grain pixels are not promised. Callers should bake on changes rather than
assume an implicit cache.

```oak
GUI := import('GUI')
// Given a window, bake when the theme or size changes; keep the image.
panel := GUI.shaderPanelRaster(120, 48, {
    background: GUI.shaderPackRGB(18, 24, 30)
    top: GUI.shaderPackRGB(75, 140, 180)
    bottom: GUI.shaderPackRGB(30, 75, 115)
    radius: 8
    grain: 0.15
})
if panel.type = :ok -> GUI.shaderDrawRaster(window, 12, 12, panel)
```

The host is responsible for creating the window and presenting a frame; the
image must fit within its viewport. Retain it only as long as the caller needs.

Magnolia hints were reviewed for the material, GUI facade and new tests. Long
validation conditions were split for readability. The proposed removal of
unused fragment parameters was not applied: the six-argument callback shape is
part of the shader contract. The proposed declaration move was also not applied
because the displayed rewrite placed a binding inside the conditional it feeds.
A separate 30-second hints run on the much larger `codegen-c.oak` timed out;
this is not a completed hints audit.

## Proposed connections, in order

1. **UI supplies shader bounds, clock and state.** The
   [CPU image store](gui-image-store.md) now provides bounded copied images and
   explicit revision invalidation. It is not yet connected to retained nodes
   or GPU resources. Introduce a versioned retained image-resource contract,
   keeping shader functions and GPU handles outside
   serialized DrawLists. A host resource table would map stable IDs to images;
   node layout supplies logical bounds, DPI supplies physical size, and UI
   focus/hover/disabled/theme state supplies explicit uniforms. A host chooses
   `ui-sim.virtualNow` for tests or a frame clock for a live window. Reduced
   motion and high-contrast modes need static, legible alternatives. Specify
   invalidation, lifetime, clipping and pixel format before adding an opcode.

2. **Performance informs scheduling, not correctness.** Add stage counters
   for fragments sampled, cells painted, pixels uploaded, bytes allocated,
   cache hits/misses and dropped or deferred work. Time CPU evaluation, format
   conversion, upload and present separately; the existing form frame timer
   can display whole-frame measurements. A bounded cache can reuse immutable
   output keyed by resource identity/revision, dimensions, resolution, time
   bucket, theme and uniform revision. Mutated uniforms and shader code require
   explicit invalidation; a cache must never infer purity from a function.
   Eviction, memory budgets and ownership must be specified before sharing
   buffers across windows. Static content should not be recomputed each frame.

3. **Parallelism uses the host responsibly.** Benchmark a size threshold before
   offloading CPU tiles to `gui-thread` workers; small images may be faster
   serially. Snapshot uniforms and time, prohibit shared mutable fragment state,
   perform GUI calls on the window thread, and discard stale work by generation
   if a resize or state change supersedes it. Test cancellation and shutdown.
   Adaptive resolution or reduced frame rate should be opt-in and observable;
   UI focus indicators and text must not lose accessibility or correctness.

4. **Shaders enrich other libraries.** Use SDF and color functions for scalable
   icons, gradients and chart color scales; use bounded raster exports for VFS
   assets and image encoders; use noise for procedural textures; consider
   image/video effects only after defining alpha, color space and ownership.
   A chart or media consumer should pass data and an explicit revision rather
   than have the shader reach into mutable UI internals.

5. **Hosts return capabilities and errors.** Negotiate supported clipping,
   image formats, maximum dimensions, GPU availability and upload errors.
   Implement and test the browser command consumer and separately test X11 and
   Windows; retain a CPU fallback instead of silently changing appearance.

## Verification and measurement

- Keep shader evaluation at explicit time for repeatable UI simulation; compare
  pixels as well as DrawList hashes. Cover state changes, resize, clipping,
  alpha rejection, cache invalidation, device loss and worker cancellation.
- Use a deterministic corpus of flat color, gradients, SDF and noise at several
  sizes and sampling resolutions. Measure warm and cold cache separately, with
  fragment cost, conversion, upload and display reported separately. Compare
  serial/parallel output with a fixed clock and thread-safe callbacks.
- Run on actual browser, X11 and Windows hosts, recording backend, dimensions,
  hardware and frame-time percentiles. Do not claim a speedup from a reduction
  in sample count without measuring end-to-end latency and memory.
