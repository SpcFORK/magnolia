# UI surface contract (`ui-surface`)

`ui-surface` defines the retained UI's versioned numeric node, operation,
property, enum and DrawList constants. It is a contract module, not a window
or a complete widget library. Import it as `surface := import('ui-surface')`.

`ROOT_ID` identifies the root node; `NODE_TYPE` names view, text and image
nodes. `OP`, `PROP`, `ENUMS`, and `DRAW_OP` are defined in the source. Existing
numeric values are append-only compatibility identifiers; use constants instead
of hard-coded numbers. `fingerprint()`, `opName`, `propName`, `knownOp?` and
`knownProp?` help inspect the contract.

`packId(slot, generation)`, `unpackSlot`, and `unpackGen` encode node IDs;
IDs can become stale after deletion. `rgb` and `abgr` pack colors with red in
the low byte. A color carrying alpha is not automatically composited by every
presenter; `gui-drawlist.presentGUI` rejects non-opaque colors.

For tree creation see [ui-sdk](ui-sdk.md) and [ui-core](ui-core.md); for
presentation see [gui-drawlist](gui-drawlist.md).
