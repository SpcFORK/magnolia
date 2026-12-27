# GUI Renderer Performance Optimizations

## Overview

This document describes optimization techniques used in Magnolia's 2D and 3D
GUI renderer. The historical numeric estimates below are illustrative, not
reproducible benchmark results or performance guarantees. Measure the actual
backend and workload before claiming improvement.

## CPU shader-to-GUI profiling

`tools/bench-gui-shader.oak` measures a deterministic 64×40 CPU shader at
resolution 4 over five iterations. Build two revisions and interleave runs:

```sh
/path/to/baseline --no-hints tools/bench-gui-shader.oak
/path/to/current --no-hints tools/bench-gui-shader.oak
/path/to/current profile tools/bench-gui-shader.oak --detail --scope=_fillBufferCell --limit=20
```

On one Linux interpreter host, three paired runs measured shader raster baking
at **50–55 ms/frame before and 32–35 ms/frame after** replacing repeated
pixel lookup and channel helpers with a bounded linear conversion. The
benchmark's *modeled* native validation and horizontal-run planning measured
42–45 ms/frame before and 21–26 ms/frame after removing duplicate validation.
The model performs the same validation/planning steps; it does not call a native
display. Results depend on the machine, frame content and shader. These are
CPU microbenchmarks, not GPU, FPS, GDI, X11, web presentation or startup
measurements. The generic native drawing path still uses rectangle runs.

Raster tests compare sample order, missing pixels, invalid fragment values,
partial cells and packed ARGB output against the former conversion. GUI image
entry points continue to validate dimensions, viewport and every pixel; callers
must not mutate the input list concurrently during validation or drawing.
Native interactive and DPI validation is still needed.

Additional reproducible CPU workloads are `tools/bench-shader-buffer.oak` and
`tools/bench-shader-noise.oak`. On the same Linux host, three interleaved runs
of five resolution-4 buffer renders were 61–71 ms before vs 30–48 ms after the
clipped-cell fast path; negative origins retain the old checked path. For 4,000
noise calls, reusing fractional parts measured 192–237 ms before vs 175–211 ms
after; 500 fbm calls measured 108–136 ms vs 94–106 ms. Checksums matched.
Results are noisy, workload-specific CPU interpreter measurements, not native
presentation or GPU timing. Reference tests cover buffer edges and negative
coordinates plus noise/fbm parity in interpreter and bytecode modes.
See [profiling.md](profiling.md) for detailed profiler overhead and boundaries.

## Optimizations Applied

### 1. Projection Parameter Caching (gui-raster.oak)

**Problem:** Camera and window projection constants were recomputed for every vertex during projection operations, resulting in redundant trigonometry and arithmetic.

**Solution:** Pre-compute projection parameters once per mesh draw, then use a fast projection helper function for all vertices.

**File:** [lib/gui-raster.oak](../lib/gui-raster.oak#L164-L213)

**Functions:**
- `_projectionParams(window, camera)` - Computes FoV focal length, half-width/height, and mode once
- `_projectPointFast(p, params)` - Projects a single point using pre-computed parameters

**Impact:** Reduces per-vertex work from ~7 math operations to ~3-4.

**Example code path:**
```oak
// Before: recompute focal length for each vertex
fn projectVertices(deps, window, verts, camera) {
  fn sub(i, out) if i {
    len(verts) -> out
    _ -> sub(i + 1, out << deps.projectPoint(window, verts.(i), camera))
  }
  sub(0, [])
}

// After: pre-compute once, use fast path
fn projectVertices(deps, window, verts, camera) {
  params := _projectionParams(window, camera)
  fn sub(i, out) if i {
    len(verts) -> out
    _ -> sub(i + 1, out << _projectPointFast(verts.(i), params))
  }
  sub(0, [])
}
```

---

### 2. Deferred Lighting Computation (gui-raster.oak)

**Problem:** Face shading (light calculation) was performed for all faces before backface culling, causing wasted work on invisible geometry.

**Solution:** Defer shade-color computation until after culling checks, so culled faces never execute the lighting math.

**File:** [lib/gui-raster.oak](../lib/gui-raster.oak#L282-L310)

**Impact:** Skips lighting work for ~50% of faces (typical backface culling rate), reducing per-face overhead by 1–2 math operations per visible face.

**Code pattern:**
```oak
// Before: shade before checking visibility
litColor := _shadeColor(deps, faceColor, faceShade(pa3, pb3, pc3))
triA := _buildTriangle(pa, pb, pc, depth, litColor)
if _shouldCullTriangle?(backfaceCulling, pa, pb, pc, window) {
  true -> acc  // discards computed litColor
  _ -> acc << triA
}

// After: shade only for non-culled faces
if _shouldCullTriangle?(backfaceCulling, pa, pb, pc, window) {
  true -> acc
  _ -> {
    litColor := _shadeColor(deps, faceColor, faceShade(pa3, pb3, pc3))
    acc << _buildTriangle(pa, pb, pc, depth, litColor)
  }
}
```

---

### 3. Renderer Mesh Caching (gui-render.oak)

**Problem:** `renderGrid()`, `renderAxes()`, and related functions were reconstructing mesh objects every frame when called with the same parameters.

**Solution:** Cache built meshes inside the Renderer3D closure keyed by parameter values.

**File:** [lib/gui-render.oak](../lib/gui-render.oak#L25-L75)

**Cached objects:**
- `cubeMeshCache` - Cube meshes by size
- `gridMeshCache` - Grid meshes by (size, step) tuple
- `axesMeshCache` - Axes meshes by length
- Color constants (`axisColorX`, `axisColorY`, `axisColorZ`) - Pre-computed and reused

**Impact:** Eliminates per-frame allocations and vertex/edge list construction for repeated mesh calls. Typical savings: 5–50 KB memory churn per frame on heavy grid/axes rendering.

**Example:**
```oak
// Before: reconstruct every call
renderGrid: fn(size, step, transform, color) 
  deps.drawMeshWireframe(window, deps.GridMesh(size, step), transform, camera, _default(color, lineColor))

// After: cache by (size, step) key
fn gridMesh(size, step) {
  key := string(resolvedSize) + '|' + string(resolvedStep)
  if cached := gridMeshCache.(key) {
    ? -> {
      created := deps.GridMesh(resolvedSize, resolvedStep)
      gridMeshCache.(key) <- created
      created
    }
    _ -> cached
  }
}
renderGrid: fn(size, step, transform, color) deps.drawMeshWireframe(window, gridMesh(size, step), transform, camera, _default(color, lineColor))
```

---

### 4. Circle Outline Trig Optimization (gui-2d.oak)

**Problem:** Drawing circle outlines called `sin()` and `cos()` for each segment, causing redundant per-segment trigonometry.

**Solution:** Pre-compute step rotation (cos/sin of angular increment once), then apply incremental 2D rotation matrix for each segment.

**File:** [lib/gui-2d.oak](../lib/gui-2d.oak#L167-L196)

**Functions:**
- `_drawCircleOutlineSub(deps, window, cx, cy, x, y, cr, sr, segs, i, color)` - Rotates accumulated (x,y) incrementally using pre-computed (cr, sr)

**Impact:** Replaces ~2 trig calls per segment with 1 matrix multiply (4 multiplications + 2 additions). For a 96-segment circle, saves ~192 trig operations per circle.

**Code pattern:**
```oak
// Before: trig per segment
fn _drawCircleOutlineSub(deps, window, cx, cy, r, segs, i, color) if i {
  segs -> {type: :ok}
  _ -> {
    a0 := (i * 360) / segs
    a1 := ((i + 1) * 360) / segs
    p0 := Vec2(cx + cos(_degToRad(a0)) * r, cy + sin(_degToRad(a0)) * r)
    p1 := Vec2(cx + cos(_degToRad(a1)) * r, cy + sin(_degToRad(a1)) * r)
    deps.drawLine(window, int(p0.x), int(p0.y), int(p1.x), int(p1.y), color)
    _drawCircleOutlineSub(deps, window, cx, cy, r, segs, i + 1, color)
  }
}

// After: incremental rotation
fn _drawCircleOutlineSub(deps, window, cx, cy, x, y, cr, sr, segs, i, color) if i {
  segs -> {type: :ok}
  _ -> {
    nx := x * cr - y * sr
    ny := x * sr + y * cr
    deps.drawLine(window, int(cx + x), int(cy + y), int(cx + nx), int(cy + ny), color)
    _drawCircleOutlineSub(deps, window, cx, cy, nx, ny, cr, sr, segs, i + 1, color)
  }
}

// Called once with pre-computed step rotation:
step := _degToRad(360 / segs)
_drawCircleOutlineSub(deps, window, cx, cy, r, 0, cos(step), sin(step), segs, 0, color)
```

---

## Performance Benchmarking

A performance benchmark sample is included at [samples/gui-perf.oak](../samples/gui-perf.oak).

### Running the benchmark:

```bash
./magnolia --no-hints samples/gui-perf.oak
```

The benchmark renders:
- **3D elements:** Rotating cube, grid, and axes
- **2D elements:** Animated circle grid patterns
- **Output:** Frame timings (ms/frame) and FPS printed to console every 1 second

### Measuring improvements:

1. **Before optimization:** Run with original libraries and note steady-state FPS
2. **After optimization:** Run with optimized libraries and compare FPS
3. Compare timings on the same machine and backend; no particular FPS gain is guaranteed.

### Profiling guidance:

For deeper analysis, use platform-specific tools:
- **Windows:** GPU Performance Viewer, Intel GPA
- **Linux:** perf, Callgrind (for CPU profiling)
- **General:** Frame timing histograms to identify frame-to-frame variance

---

## Best Practices for GUI Code

When writing GUI applications with Magnolia, follow these patterns to maximize performance:

### 1. Reuse Renderer3D instances

```oak
// Good: single renderer per window
renderer := gui.Renderer3D(window, options)
gui.run(window, fn(w, e) ? -> 0, fn(w, dt) {
  renderer.clear()
  renderer.renderCube(...)
  renderer.renderGrid(...)
  gui.endFrame(w)
})

// Avoid: creating new renderers per frame
gui.run(window, fn(w, e) ? -> 0, fn(w, dt) {
  r := gui.Renderer3D(w, opts)  // ❌ reallocates every frame
  ...
})
```

### 2. Cache mesh parameters

```oak
// Good: consistent parameters get cached
gui.run(window, fn(w, e) ? -> 0, fn(w, dt) {
  renderer.renderGrid(10, 1, transform, color)  // ✓ cached by (10, 1)
  renderer.renderGrid(10, 1, transform2, color) // ✓ reuses cached mesh
  ...
})

// Avoid: varying parameters prevent caching
gui.run(window, fn(w, e) ? -> 0, fn(w, dt) {
  sz := sin(time) * 20  // varying size
  renderer.renderGrid(sz, 1, transform, color)  // ❌ new cache key each frame
  ...
})
```

### 3. Batch similar operations

```oak
// Good: draw all circles together
gui.run(window, fn(w, e) ? -> 0, fn(w, dt) {
  fn drawCircleGrid(x, y, cols, rows, r, color) {
    // ... loop and draw circles
  }
  drawCircleGrid(50, 50, 4, 3, 20, color1)
  drawCircleGrid(350, 50, 4, 3, 20, color2)
  ...
})
```

### 4. Minimize 3D mesh complexity

```oak
// Good: reasonable polygon counts
renderer.renderCube(2, transform, color)      // 12 edges
renderer.renderGrid(10, 1, transform, color) // ~40 edges

// Avoid: excessive mesh detail
vx := range(1000) |> map(fn(i) ...)  // ❌1000+ vertices per frame
renderer.renderMesh({ vertices: vx, edges: [...] }, transform, color)
```

### 5. Leverage backface culling

```oak
// Enable backface culling (default: true) to skip lighting work
camera := {
  z: 5
  fov: 90
  mode: 'perspective'
  backfaceCulling: true  // ✓ skips ~50% of face shading
}
renderer := gui.Renderer3D(window, { camera: camera, ... })
```

---

## Performance expectations

There are no verified cross-platform speedup figures for the current renderer.
Results depend on scene complexity, allocation patterns, backend, hardware and
presentation cost. Measure the same workload on the same host before and after
a change; frame-time percentiles and memory use are more informative than an
estimated FPS gain.

---

## UI viewport command-generation benchmark

Run `./magnolia --no-hints samples/ui-viewport-bench.oak 30` to exercise a
retained UI frame and graph viewport through the web command queue. It reports
mean UI frame/metrics time, GUI command-generation time, and commands per frame
after five warmup frames. Layout is mostly clean after warmup. This is a small,
CPU-side measurement, **not** browser execution, native rendering, GPU timing,
present latency, FPS, or a before/after speedup. Use actual-host frame-time
percentiles, allocation counts and equivalent workloads for end-to-end claims.

`gui-form.formFrameTimerState` / `formFrameTimerTick` provide existing live
frame samples; `gui-render` has mesh caches, and `gui-raster` has projection
and culling paths. They are distinct modules, not a `gui-performance` library.
The current retained UI `layoutDirty?` flag can avoid redundant layout, but it
does not provide dirty-region rendering or viewport image caching.

The experimental `Renderer3D` instance cache stores markers, not reusable
transformed meshes, and does not establish a speedup. Transform hashes are
recomputed for mutable transforms. `flushQueueParallel` currently falls back to
ordered caller-thread drawing: it does not run work in parallel. Async mesh
factories no longer access the renderer's shared mesh cache, but their own
callbacks and captured data must be thread-safe. The renderer and GUI calls
remain single-thread owned. The benchmark sample's experimental mode does not
establish correctness or speedup.

## Future Optimization Opportunities

Potential improvements for future work:

1. **Vertex buffer pooling:** Reuse vertex arrays across frames to reduce allocation churn
2. **Batch rendering:** Deduplicate projection/transform work across multiple objects
3. **LOD (Level of Detail):** Reduce mesh complexity at distance
4. **Spatial culling:** Skip rendering objects outside view frustum
5. **GPU acceleration:** Offload transforms/projection to GPU on web backend
6. **Instancing:** Render many copies of same mesh with different transforms

---

## References

- [gui-raster.oak](../lib/gui-raster.oak) — Scanline fill, projection, culling
- [gui-render.oak](../lib/gui-render.oak) — High-level 3D renderer API
- [gui-2d.oak](../lib/gui-2d.oak) — 2D drawing primitives
- [gui-3dmath.oak](../lib/gui-3dmath.oak) — 3D math helpers
- [gui-perf.oak](../samples/gui-perf.oak) — Benchmark sample

### Background data preparation

The `worker` module provides bounded batch scheduling and a latest-only lane
for potentially expensive graph, mesh or image preparation. These limit
queued work, not computation time or all memory use. See
[workers-gui-web.md](workers-gui-web.md) for API contracts, including the
opt-in caller-thread pump needed for native `GUI.run`. GUI state and presentation
remain on the owning host. No GUI or browser rendering speedup has been
measured for these schedulers.
