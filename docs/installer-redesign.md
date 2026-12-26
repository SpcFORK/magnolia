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

The compact installer contains a stateful Magnolia CPU implementation of the
[Orta Flurry WebGL port](https://github.com/orta/flurry/tree/b55a65208b89c6e68756475b58999a419cbfb5b5).
`lib/flurry.oak` implements its moving star and spark attractors, particle
emission and forces, animated smoke atlas sampling, motion-aligned particle
quads, fragment color formula, additive blending and persistent framebuffer
fade. The exact fragment is retained in `lib/shaders/flurry-smoke.frag`; the
BSD notice is in `licenses/FLURRY-BSD-3-CLAUSE.txt` and installer notices.

This is a **software port**, not the original macOS screensaver or a GPU GLSL
renderer. It uses a reproducibly generated texture atlas and random seed, a
fixed 0.1-second simulation step and a bounded 90×50 framebuffer enlarged to
cover the full 720×400 installer. The background is dimmed under the controls
for readability and brighter toward the right. The installer requests a frame every 250 ms, so its simulation is
intentionally slower than real time when frames are on schedule; a slow frame
can be slower still. The full simulation is not a seamless periodic loop:
the GIF repeats only because it is a finite visualization. Rounding, raster
coverage, timing and texture generation differ from the WebGL implementation.
A standalone native-window demo is available as `magnolia -b samples/flurry.oak`.

Neither the GIF nor static images prove native rendering performance, scaling,
input, or actual appearance. Measure end-to-end rendering on Windows before
claiming a frame rate.

The GUI launcher requests a client area matching the layout and avoids opening
a console. A Windows runner measured the previous window's client area; this
revised scene still requires native validation. The GUI prompts before
replacing Magnolia's existing files, saves previous regular files in a uniquely
named backup folder, and refuses symlinks and special files. It displays the
full destination and error when installation fails. Linux remains terminal-only;
no installer changes PATH. See [installer behavior](oak-installer.md) for
recovery limitations.

## Reproduce the visualization and ablation

```sh
# Requires Go, Python, Pillow and DejaVu Sans; output must not already exist.
python3 tools/installer/preview.py --output build/installer-preview --png --gif
```

The tool exports scene SVGs, flat/animated PNGs, sampled phase PNGs, a GIF,
and `ablation.json`. In one unisolated local run, 8 animated updates including
simulation, software rasterization and scene construction took about 2.9 s,
while 8 flat scene constructions took about 0.3 ms. The sampled scene had
417 operations (11 flat); the animated count varies with particle coverage.
These figures exclude native drawing and startup and do not establish a frame
rate on Windows.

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
  replacement confirmation and recovery behavior. Current Win32 folder picker and GUI are not yet
  validated on a native Windows desktop.
- Benchmark real render and startup costs with and without the shader; verify
  native pixels and interactions. Build release binaries from an identified
  commit, test them on both platforms, and publish a new version with checksums
  and accurate limitations. Do not silently replace published prerelease assets.
