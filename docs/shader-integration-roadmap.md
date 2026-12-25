# Shader, UI and performance integration roadmap

This roadmap distinguishes available building blocks from proposed work. It
covers cooperation in both directions: UI and performance infrastructure can
supply shader inputs and scheduling, while shaders can provide reusable visual
and image-processing outputs.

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

## Proposed connections, in order

1. **UI supplies shader bounds, clock and state.** Introduce a versioned retained
   image-resource contract, keeping shader functions and GPU handles outside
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
