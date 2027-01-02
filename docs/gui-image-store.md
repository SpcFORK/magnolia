# Versioned CPU image store

`gui-image-store` implements a small part of the resource/revision work in
[the 2D/3D pipeline plan](gui-2d-3d-pipeline-plan.md). A store owns copies of
bounded opaque ARGB images and returns `{id, revision}` references. It does not
add an image node to retained UI DrawLists, draw by itself, manage a GPU or
infer when a theme, window size, shader or uniforms change.

```oak
images := import('gui-image-store')
gui := import('GUI')
store := images.create({ maxImages: 8, maxPixels: 32768 })
// On the host thread, after checking both results:
panel := gui.shaderPanelRaster(64, 32, {
 background: 0, top: 255, bottom: 255, radius: 0, grain: 0
})
if store.type = :ok & panel.type = :ok -> {
 saved := store.put(panel)
 if saved.type = :ok -> {
  ref := saved.value
  // With a real window between beginFrame and endFrame:
  // result := store.present(gui.drawPackedImageData, window, ref, 0, 0)
  // On a theme/size change, bake a new panel and call store.update(ref, newPanel).
  // Keep the returned reference; the old revision will then be rejected.
  store.remove(ref)
 }
 store.dispose()
}
```

## Contract

- `create(options)` returns a store with `type: :ok`, or an error. Null options
  use maximum limits; optional `maxImages` and `maxPixels` are positive integer
  limits at most 64 images and 327,680 total pixels. These count only pixels
  currently held by this store, not caller images, snapshots, bridge queues or
  GPU memory. There is no eviction or global memory budget.
- `put(image)` accepts an `{type: :ok, width, height, pixels}` raster and
  returns `{type: :ok, value: {id, revision}}`, with revision 1. Inputs follow
  `gui-pixels.check`: positive dimensions no larger than 4096 each, at most
  81,920 pixels per image, and opaque integer ARGB words. The store copies the
  list and preserves accepted word values. Format semantics are inherited from
  the existing GUI path; color space and per-pixel alpha are not added.
- `update(ref, image)` validates both the exact current reference and the entire
  replacement, checks the budget, copies the image and increments the revision.
  Normal validation/budget errors leave the old entry and counters unchanged.
  The previous reference becomes stale, even if the image contents are equal.
  Revision exhaustion fails rather than wrapping. A caller must explicitly
  update or remove on resize, theme or content change.
- `snapshot(ref)` returns an independently owned raster with `type`, `id`,
  `revision`, `width`, `height` and `pixels`; it can be passed to
  `GUI.shaderDrawRaster`. Mutating that result does not change the store.
  Already returned snapshots stay usable as CPU data after an update, removal
  or disposal; they are historical and no longer a valid store reference.
- `present(draw, window, ref, x, y)` first resolves the exact revision and
  gives `draw(window, x, y, width, height, pixels)` a fresh pixel copy. The
  callback result is returned unchanged; a stale reference never calls it.
  Its pixel copy remains usable if the callback removes that entry. A callback
  may have side effects before it returns an error. Bounds,
  viewport, clipping and backend-specific requirements belong to that callback;
  use `GUI.drawPackedImageData` for the existing GUI viewport and opacity checks.
  Passing a callback that does not check these constraints does not add them.
- `remove(ref)` rejects stale/unknown references and releases that entry's
  budget. `dispose()` is idempotent and clears the store. `stats()` reports
  state, entry count, pixels and limits even after disposal. Other operations
  reject a disposed store.

IDs are monotonically allocated within a loaded module instance and never
reused there, including across its stores; exhaustion returns an error. They
are not persistent, globally unique across processes/module instances,
unforgeable capabilities or a security boundary. References are plain mutable
objects: retain the returned revision and do not assume that constructing or
editing one is authorization. Stores and callbacks are synchronous and not
thread-safe. Do not share a store across workers without an external ownership
protocol; do not treat copied data as an automatic GPU upload or host-side
resource invalidation. Copies can be expensive, and there is no speedup claim.

## Tests and limits

`test/gui-image-store.test.oak` covers validation, budget and revision errors,
ownership isolation, cross-store refs, callback mutation, error propagation and
lifecycle. All 19 focused checks passed in native tree, bytecode, generated
JavaScript and generated Go. `test/gui-image-store-scene.integration.oak` bakes
CPU shader panels, updates the resource, rejects a stale revision and records a
web image command; it matched on those four backends. A combined shader-scene C
build exceeded a 240-second limit, so that path is unqualified; the separate
19-check store suite did pass generated C. Its result is a headless
command/pixel-data oracle, not a browser screenshot.
`test/gui-image-store-gui.integration.oak` exercises the real GUI facade with
a mock web state, including viewport rejection after resize and app-owned
store disposal. No native display,
actual browser, GPU upload, resource-loss recovery or pixel presentation is
validated. A retained DrawList image operation, image clipping policy, automatic
invalidation, host capability negotiation and real-host tests remain future
work.

During testing, a separate generated-C limitation was reproduced: a callback
with repeated ignored parameters such as `fn(_, _, _) 42` emits duplicate C
local declarations and fails to compile. `test/repeated-ignored-params.integration.oak`
tracks the supported non-C modes; it is not included in the all-backend
conformance directory because its C compilation fails. The image-store test callback uses distinct
parameter names; this does not fix the compiler defect.
