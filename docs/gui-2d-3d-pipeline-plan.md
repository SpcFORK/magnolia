# Magnolia GUI 2D/3D pipeline: baseline and next steps

This is a staged engineering plan, not a claim of feature or performance parity
with KAPLAY, tgfx/Skia, Godot, or native GPU renderers. Compare against specific
versions and equivalent scenes on actual hosts before making competitive claims.
The existing review in `rendering-performance-review.md` examines KAPLAY's
state-sensitive batching; `shader-integration-roadmap.md` covers the earlier
shader/UI investigation. `app-core.md`, `gui-render.md`, `gui-raster.md`,
`gui-performance.md`, and `kernel-optimization-review.md` record related
contracts and limitations. Do not conflate implemented modules with working
end-to-end hosts.

## Current path

1. **Application and retained state:** `app` and `ui-core` provide lifecycle,
   events, layout and a retained tree. A draw list is not yet a general image
   resource graph. Host GUI operations remain on the host's owning thread.
2. **2D:** `gui-2d`, drawing and drawlist modules generate primitives;
   `gui-shader-raster` and `gui-image-composite` produce bounded opaque CPU
   images. `gui-pixels` validates and plans exact horizontal runs. Web and
   native presenters do not necessarily have equivalent capabilities.
3. **3D:** `gui-mesh` builds geometry; `gui-3dmath` transforms and projects;
   `gui-raster` culls, shades, sorts faces and emits scanlines or edges through
   drawing dependencies. `gui-render` provides cached primitive meshes and an
   ordered queue. This is a software/painter pipeline, not a general GPU depth
   renderer. Painter sorting is not a solution for all intersecting geometry.
   Cached bounds and light parameters are not automatically invalidated after
   mutation; see `gui-raster.md`. Near-plane crossings are not fully clipped.
4. **Shaders and presentation:** CPU fragments can bake images; WebGL shader
   commands need a host bridge. X11, Windows and web presentation have distinct
   behavior and lifecycles. An emitted command is not proof of visible output.
   The explicit local WebGL context-loss invalidation hook is documented in
   `gui-web.md`; it is not host-driven context recovery.

## Render suite and bridge: priority gaps

The existing software draw helpers, shader command emitter, native platform
bootstraps and retained-UI DrawLists should be improved in place rather than
replaced by a second renderer. Their presence is not equivalent to a mature
engine's integrated 2D/3D rendering suite. The practical gaps are:

| Area | Existing starting point | Needed before a stronger claim |
| --- | --- | --- |
| 2D composition | Immediate shapes, bounded opaque raster images, DrawList | Versioned images, actual alpha/color contracts, clipping parity, text/path quality, cache budgets and host pixel tests |
| 3D | CPU mesh transforms, painter-sort scanlines, wireframe, lighting helpers | Near-plane clipping, depth-tested geometry, indexed buffers, textures/materials, correct transparency and scene-level frame capture |
| Web bridge | WebGL command recording with optional synchronous callback and frame callback | A real browser consumer, typed/versioned commands, host acknowledgments/errors, resource ownership, context loss and recovery |
| Native backends | X11/Windows drawing and Windows GPU/bootstrap modules | Executed platform tests, device/resize teardown, real uploads and presentation, capability reporting |
| Tooling and performance | Individual headless regression and workload benchmarks | Asset validation, frame/stage telemetry, repeatable visual corpus and pinned equivalent competitor scenes |

First implement and test a minimal end-to-end contract for **one** actual host:
create a window/context, initialize a resource, submit a known frame, read back
or capture expected pixels, resize, lose/recreate resources, and dispose. Add
other hosts only after their own qualification. Version command schemas and
resource IDs before exposing a general GPU submission API; do not treat emitted
WebGL operations, successful source generation, or an offscreen software
command test as a displayed GPU frame. Preserve a bounded CPU fallback.

## Proposed pipeline and gates

1. **Specify the frame:** snapshot scene state, viewport, DPI, time and resource
   revisions. [`gui-image-store`](gui-image-store.md) now provides bounded,
   copied CPU image resources with explicit revisions; it is not a host/GPU
   resource table or an automatic retained-UI image node. Define logical-to-device coordinates, clips, z/order, color
   space, premultiplication and ownership. Introduce stable image/mesh IDs in
   a host-owned bounded resource table, not raw functions or GPU handles inside
   serialized draw commands. Explicit errors and capability negotiation select
   a compatible CPU fallback; never silently substitute different semantics.
2. **Prepare 2D:** retain geometry/text/images, track dirty revisions and damage;
   perform layout, clip and conservative visibility before raster work. Only
   batch adjacent compatible operations without crossing clipping, blending,
   callbacks or order barriers. Text shaping, path tessellation, antialiasing,
   per-pixel alpha and color management need separately specified semantics.
   Compare static and animated scenes, large and tiny updates, and high-color
   images; a rectangle-run optimization is not a general vector renderer.
3. **Prepare 3D:** snapshot mesh revisions; reuse immutable geometry and cached
   bounds with explicit invalidation. Transform/cull conservatively and clip
   geometry against the near plane before projection. Establish depth-buffer
   and transparent-order semantics (including intersecting geometry), then add
   indexed geometry, materials and textures incrementally. Skinning, PBR,
   shadows and post-processing are later goals, not existing capabilities.
   Never trade visible geometry for an unverified culling shortcut.
4. **Raster and compose:** preserve a deterministic bounded CPU reference for
   headless tests. Evaluate tiled work and parallel thresholds only with
   immutable snapshots and measured scheduling overhead. Extend formats and
   alpha only with pixel-level reference tests; existing opaque ARGB behavior
   and limits remain unchanged. Device uploads and color conversion need their
   own accounting rather than being included in a vague raster number.
5. **Submit and present:** add actual host-specific implementations behind
   capability checks. Define context creation/loss, resource recreation,
   synchronization, resize, teardown and fallback before optimizing GPU
   submission. Validate in browsers, X11 and Windows on real hosts, including
   DPI, clipping, display color and screenshot/readback where available.
6. **Schedule and observe:** record CPU layout, preparation, raster,
   conversion, upload and present separately, plus allocation, dirty regions,
   draw calls, pixels, cache misses and frame-time percentiles. Generation IDs
   discard stale worker results; GUI calls stay on the owning thread. Frame
   budgets and reduced resolution are explicit policy, not correctness changes.

## Delivery order and acceptance

- Start with differential pixel/geometry tests, malformed and boundary inputs,
  ownership and reproducible headless workloads. Maintain native and bytecode
  tests and cross-backend fixtures for supported primitives.
- Ship explicit resource/revision and alpha/color contracts before retained
  images or GPU caching; cover resize, mutation, eviction and device loss.
- Establish a 3D image corpus: near-plane crossings, intersecting triangles,
  depth, transparency, clipping, degenerate geometry and mutable bounds. The
  current renderer must not be described as passing these new gates until run.
- Benchmark equivalent representative 2D, text and 3D scenes against pinned
  competitor versions with identical size, quality, frame content and output
  validation. Record hardware, OS, backend, warmup, sample distribution and
  CPU/GPU timing. Compare end-to-end and stage costs, not only loop throughput.
- Expand backend support only after actual presentation and teardown tests.
  Cross-compilation, command-stream tests, helper counts and source generation
  do not demonstrate hardware acceleration or visual parity.

## Initial optimization

The bounded opaque compositor now avoids per-channel arithmetic for full
opacity and skips per-pixel clipping for zero opacity or fully offscreen input.
Both images are still fully validated, output is separately owned, and accepted
wide/signed foreground integers are canonicalized exactly as before in the
full-opacity overlap. Differential tests cover offsets, opacity, clipping,
ownership and invalid inputs. This does not add alpha, GPU acceleration, 3D
features, or change the 81,920-pixel bound. Benchmark data and conditions are
recorded in `rendering-performance-review.md`; no competitor timing is implied.

For 3D, existing O(1) sphere culling now handles reflected scales and tests
perspective side planes instead of a projected-radius approximation that could
reject visible geometry. Focused cases cover both false-cull defects and a sphere
outside the frustum. A headless mesh fixture now also checks emitted solid,
scene-lit and wireframe commands, and quad fan triangles are culled independently.
See `gui-raster.md` for the precise coverage and remaining shading limitations.
These are correctness repairs, not a measured 3D speedup or a substitute for
the near-plane, cache-invalidation and depth work above.
