# Installer redesign: work in progress

The current follow-up branch contains an initial Windows layout in
`lib/installer-view.oak`. The flat and shaded visualizations below are generated
from the same Oak scene operations, not hand-drawn screenshots:

- [Shaded scene](images/installer-preview.png)
- [Flat ablation](images/installer-preview-flat.png)

These are **offline renderings**, not screenshots from Windows or Linux:

- [Sampled animation](images/installer-animation.gif) (32 frames, 0.2 s of simulation per frame; GIF repeats the sample)
- [CPU-rendered frame](images/installer-preview.png)
- [Flat ablation](images/installer-preview-flat.png)

The daily-18 installer uses a newly written Magnolia effect in
`lib/ambient-flow.oak`. It emits colored points into a changing two-dimensional
flow and accumulates fading light in a bounded software framebuffer. The prior
reference implementation remains available in Git history and in the already
published daily-17 release; it is not included in the new effect or its
installer payload. Existing notices for other bundled components remain.

The 72×40 framebuffer is enlarged across the 720×400 installer and dimmed
under the controls. On Windows, one scaled bitmap replaces hundreds of GDI
rectangle calls; if that fails, a portable rectangle fallback is used. The
offline PNG/GIF approximates GDI scaling with bilinear interpolation; it is
not a native capture. The animation is continuous rather than a seamless loop,
and the GIF repeats a finite sample.

Neither the GIF nor static images prove native rendering performance, scaling,
input, or actual appearance. Measure end-to-end rendering on Windows before
claiming a frame rate.

The GUI launcher requests a client area matching the layout and avoids opening
a console. A Windows runner measured the client area and checked the bitmap path;
interactive visual validation is still needed. The GUI prompts before
replacing Magnolia's existing files, saves previous regular files in a uniquely
named backup folder, and refuses symlinks and special files. It displays the
full destination and error when installation fails. Linux remains terminal-only;
the published daily-18 installer does not change PATH. See [installer behavior](oak-installer.md) for
recovery limitations.

## Reproduce the visualization and ablation

```sh
# Requires Go, Python, Pillow and DejaVu Sans; output must not already exist.
python3 tools/installer/preview.py --output build/installer-preview --png --gif
```

The tool exports SVGs, PNGs, sampled phases, a GIF and `ablation.json`.
One unisolated local run measured approximately 0.75 seconds for eight warmed
simulation updates and background bitmap preparations, compared with about
3.0 seconds for the previous simulation and rectangle scene construction.
These figures exclude native drawing, startup and Windows scheduling; they are
not Windows frame-rate measurements.

## Required before shipping

- Offer explicit opt-in to a **per-user** PATH update. Preserve the existing
  Windows registry value type and entries; use safe, idempotent file updates
  for the chosen Unix shell profile. Report partial installation and PATH
  failures separately, and explain when new terminals pick up changes. The
  `installer-path` library remains a planner; the installer now uses a separate
  user-consented runtime helper for persistence.
- Implement a working Linux GUI with actual X11 event handling and a usable
  directory selection or text entry, plus a headless fallback. Linux native GUI
  requires cgo, X11 libraries, and a display; the published Linux runtime was
  built without this path. Do not equate the preview with a working Linux UI.
- Make the full selected directory inspectable; the current display truncates
  long paths and the folder picker is the only way to change the GUI location.
- Test real Windows and Linux graphical interaction, keyboard navigation,
  scaling, Unicode and long paths, high contrast, errors, cancellation and
  replacement confirmation and recovery behavior. Current Win32 folder picker and GUI are not yet
  validated on a native Windows desktop.
- Benchmark real render and startup costs with and without the shader; verify
  native pixels and interactions. Build release binaries from an identified
  commit, test them on both platforms, and publish a new version with checksums
  and accurate limitations. Do not silently replace published prerelease assets.
