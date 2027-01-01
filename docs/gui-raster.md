# gui-raster

Rasterization primitives: triangle fill (scanline), backface culling, frustum culling, clipping, and per-pixel shading helpers used by the renderer.

Key exports

- `drawTriangleFilled(window, p0, p1, p2, color?, borderColor?)` — scanline triangle fill; when `borderColor` is provided, triangle edges are drawn on top of the fill
- `drawMeshSolid(window, mesh, transform?, camera?, color?, light?, borderColor?)` — solid mesh rendering with optional wireframe edge overlay
- clipping helpers and viewport/codes utilities
- simple shading/lighting helpers consumed by `gui-render` for solid rendering

## Optimizations

- **O(1) frustum culling** — mesh bounding spheres are computed once in local space and cached on the mesh object (`_localBounds`). At render time only the sphere center is transformed and the radius scaled, making the frustum check O(1) instead of O(N) per frame.
- **Combined transform + project pass** — `drawMeshSolid`, `drawMeshLit`, and `drawMeshWireframe` use `transformAndProjectVertices` from `gui-3dmath` to produce both world-space and screen-space vertex arrays in a single loop, eliminating the intermediate array allocation.
- **Scanline clipping** — `_drawScanline` and `_fillScan` clip scanlines to the window bounds, skipping rows and pixels outside the viewport to avoid out-of-bounds draws.
- **Sub-pixel triangle rejection** — triangles whose projected screen area is less than 1 pixel are skipped during face collection, avoiding unnecessary scanline fill.
- **Insertion sort for small batches** — depth sorting uses in-place insertion sort for ≤16 triangles, avoiding allocation overhead of merge sort at the base case.
- **Far-plane culling** — when `camera.farPlane` is set to a positive value, meshes whose bounding sphere is entirely beyond that distance are culled.
- **Skip compact pass** — `drawMeshLit` skips the `_compactTris` pass since its face processor never produces null entries. `_insertionSortDepth` also handles null entries defensively.

Camera fields consumed by culling:

- `farPlane` (default `0` = disabled) — maximum view distance for frustum culling
- `backfaceCulling` (default `true`) — enable/disable backface culling

Notes

- This module implements the low-level raster algorithms used to fill triangles and perform painter sorting when needed.
- Reflected transforms use the absolute scale for culling sphere radius; perspective
  culling tests spheres against side planes rather than underestimating their
  projected extent. These fixes address specific false-cull cases; they are not
  proof of correct clipping or visibility for every projection.
- Cached `_localBounds` are not automatically invalidated when a caller mutates
  vertices. Callers must discard/rebuild the mesh or clear its cached bounds
  after mutation. `computeLightParams` similarly caches on the light object;
  changing light fields requires clearing `_cachedLp` or using a new object.
- Projection can reject vertices behind the near plane; this is not equivalent
  to clipping triangles crossing it. Painter sorting also cannot correctly
  resolve every intersecting or transparent surface.
- The two fan triangles of a quad are now rejected independently in the solid
  and scene-lit paths. A degenerate, offscreen, back-facing, or unprojectable
  first triangle no longer automatically discards a valid second triangle.
  Shading and depth remain per face, based on its original vertices; a
  degenerate first triple can therefore produce inaccurate lighting even when
  the second triangle draws. This fix is not general near-plane clipping.

## Headless 3D regression

`test/conformance/gui_mesh_3d.oak` sends an actual mesh through the existing
transform, projection, culling, shading and scanline/wireframe paths using a
recording `drawLine` dependency. The explicit command oracle covers a
quad with a degenerate first triangle, the scene-lit path, a normal quad,
wireframe, an offscreen mesh and a perspective case with an unprojectable
vertex. The underlying old binary fails the affected triangle-count checks.
`test/go/gui_mesh_3d_test.go` also runs the fixture using embedded modules in
native tree and bytecode modes; native, bytecode, JS and Go command results
matched. The generated C build originally failed compilation with an undeclared
`__mgi_c` in a callback; the same failure occurred before the quad change. A
subsequent narrow C tail-call fix removed that compile failure, but the C
fixture then failed at runtime while computing a vector length: it passed a
large negative value to `pow` in `gui-raster._vecLen`. Instrumenting that
build traced the corruption to the imported `gui-common._default`: its C body
specialized the fallback parameter as an integer even when called indirectly
with floats 0.35 and 0.75. Their floating-point bits were returned as integers
and overflowed in the vector calculation. A diagnostic edit to the generated C
that returns the boxed fallback unchanged made this fixture match its expected
output; it is not a compiler fix. This is an instance of the unresolved C
function-value specialization problem, not a 3D algorithm diagnosis. The
smaller `c_imported_default` conformance case records the C result as a known
divergence; it is not a pass for C correctness. Generated C remains unqualified
for this fixture. The fixture is not a screenshot, depth-buffer,
GPU or real-window test; near-plane crossings remain incompletely handled.
