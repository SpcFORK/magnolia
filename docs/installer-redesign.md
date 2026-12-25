# Installer redesign: work in progress

The current follow-up branch contains an initial Windows layout in
`lib/installer-view.oak`. The flat and shaded visualizations below are generated
from the same Oak scene operations, not hand-drawn screenshots:

- [Shaded scene](images/installer-preview.png)
- [Flat ablation](images/installer-preview-flat.png)

These are **offline renderings**, not screenshots from Windows or Linux:

- [Twelve-second looping animation](images/installer-animation.gif) (48 sampled frames)
- [Shaded frame](images/installer-preview.png)
- [Flat ablation](images/installer-preview-flat.png)

The new scene uses three original, shader-colored ribbons on a dark background.
The shape and colors are procedural, inspired by the motion and restraint of
[Flurry](https://www.youtube.com/watch?v=JWzBK87t19U); no Flurry code or artwork
was imported. The native scene requests a frame every 50 ms and loops every
12 seconds. The flat ablation removes the nine ribbon polygons while keeping
all controls at identical positions. The offline GIF samples at 4 frames per
second; it does not demonstrate native frame rate or input responsiveness.

The installer asks Win32 to account for the title bar and border when sizing
its client area, and uses a separately built GUI-subsystem launcher so Explorer
does not open a console. A Windows hosted runner created and drew a window and confirmed its requested
client dimensions, but no one has visually inspected or interacted with it on
a Windows desktop. Scaling at different DPIs, clipping, fonts and input remain
untested.
Folder-creation failures now show the full path and underlying error in a dialog
instead of only a truncated status line. The cause of the reported failure is
not established; choose a writable directory and report the full error if it
recurs. Linux remains terminal-only, and PATH is unchanged.

## Reproduce the visualization and ablation

```sh
# Requires Go, Python, Pillow and DejaVu Sans; output must not already exist.
python3 tools/installer/preview.py --output build/installer-preview --png --gif
```

The tool exports the actual scene as SVG, flat/shader PNGs, four sampled phase
PNGs, the looping GIF, and `ablation.json`. Flat and shaded scenes contain 17
and 26 drawing operations respectively. Construction timings in the JSON are
single unisolated measurements, not native-render, startup, memory, or user
experience benchmarks. The shaded scene also constructs its polygon points;
operation count alone is not a performance measure.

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
  and accurate limitations. Do not silently replace published prerelease assets.
