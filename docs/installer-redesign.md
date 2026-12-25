# Installer redesign: work in progress

The current follow-up branch contains an initial Windows layout in
`lib/installer-view.oak`. The flat and shaded visualizations below are generated
from the same Oak scene operations, not hand-drawn screenshots:

- [Shaded scene](images/installer-preview.png)
- [Flat ablation](images/installer-preview-flat.png)

These are **offline renderings**, not screenshots from Windows or Linux. Font
metrics, scaling, clipping, interaction, accessibility and native rendering
have not been validated. The full-window abstract botanical field and muted
gradient are drawn with bounded vector primitives and CPU `gui-shader` color
functions; the shader is deliberately static. The native window uses logical
coordinates and scales to its client area; the preview does not prove native
scaling or mouse behavior.
The current installer still changes no PATH and Linux remains terminal-only.

Reference research and proposed next direction: [installer design research](installer-design-research.md).

## Reproduce the visualization and ablation

```sh
# Requires Go and Python; output directory must not already exist.
python3 tools/installer/preview.py --output build/installer-preview
# Optional PNGs: install Pillow separately and add --png. DejaVu Sans is used
# for the offline preview, not as a promise about native system fonts.
```

This exports two SVGs and `ablation.json`. The flat and shaded scenes
contain 37 and 68 operations respectively. The recorded construction timings
in the JSON are single unisolated measurements, not native-render, startup,
memory, or user-experience benchmarks. Collect repeated timings on real target
systems before making performance claims.

## Required before shipping

- Offer explicit opt-in to a **per-user** PATH update. Preserve the existing
  Windows registry value type and entries; use safe, idempotent file updates
  for the chosen Unix shell profile. Report partial installation and PATH
  failures separately, and explain when new terminals pick up changes. The
  current `installer-path` library only plans values; it writes nothing.
- Implement a working Linux GUI with actual X11 event handling and a usable
  directory selection or text entry, plus a headless fallback. Linux native GUI
  requires cgo, X11 libraries, and a display; the published Linux runtime was
  built without this path. Do not equate the preview with a working Linux UI.
- Make the full selected directory inspectable; the current display truncates
  long paths and the folder picker is the only way to change the GUI location.
- Test real Windows and Linux graphical interaction, keyboard navigation,
  scaling, Unicode and long paths, high contrast, errors, cancellation and
  no-overwrite behavior. Current Win32 folder picker and GUI are not yet
  validated on a native Windows desktop.
- Benchmark real render and startup costs with and without the shader; verify
  native pixels and interactions. Build release binaries from an identified
  commit, test them on both platforms, and publish a new version with checksums
  and accurate limitations. Do not silently replace the `daily-14` assets.
