# Retained UI core (`ui-core`)

`ui-core` owns a retained node tree, layout state, focus/active IDs and emitted
DrawLists. Use [ui-sdk](ui-sdk.md) unless low-level node operations are needed.
See [ui-surface](ui-surface.md) for operation constants and ID encoding.

- `createCore({width, height, styles})` creates a core with root ID
  `surface.ROOT_ID`.
- `createNode(core, kind)`, `insertBefore(core, parent, child, anchor)`,
  `removeChild`, and `destroyNode` manage the tree. IDs contain generation
  information; stale IDs must not be reused as if they still referred to a
  live node. `insertBefore` returns `{type: :ok}` or `{type: :error, error: ...}`.
  It rejects stale nodes, invalid anchors, moving the root, cycles, and moves
  whose entire subtree would exceed `MAX_TREE_DEPTH`; a rejected move does not
  change the tree. The SDK tracks a separate mirror when used.
- `setStyle`, `setProp`, `setText`, `setFocus`, and `setActive` mutate core
  state; style properties are a documented subset in `ui-surface.oak` and
  `style-bake.oak` rather than arbitrary CSS.
- `tick(core, dt)` advances its frame counter and resolves pending layout;
  animation tracks are not currently implemented there. `draw(core)` emits a
  clear followed by content, and `drawOverlay(core)` omits the clear.
  `layout` resolves geometry when needed.
- `hitTest(core, x, y)` returns the last painted matching node or `0` using
  logical coordinates. It does not implement full DOM event propagation,
  pointer capture or accessible control semantics.
- `debugPause`, `debugStep`, `applyOp`, and `drawListHash` support simulation
  and diagnostics. Hashes are regression aids, not proof of matching pixels.

Rendering, resizing, focus policy, physical-to-logical input mapping, and
resource lifetime remain host responsibilities. See the
[viewport integration](ui-viewport.md) for clipping limitations.
