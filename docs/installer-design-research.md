# Installer and shader reference study

Research notes for the in-progress Magnolia installer, 2026-11-26. These
references informed design directions only. No external images, shader source,
or installer code were copied into the project.

## Design references

- [Setup wizard design](https://www.kryshiggins.com/the-design-of-setup-wizards/)
  distinguishes the action users need to perform from decorative onboarding,
  and recommends clear completion, next steps, cancellation and actionable
  errors. This supports making the actual location and optional PATH decision
  prominent, rather than adding ornamental wizard steps.
- [Advanced Installer theme documentation](https://www.advancedinstaller.com/user-guide/ui-themes.html)
  shows approaches ranging from minimal one-page layouts to branded surfaces
  and explicitly warns that one of its themes does not support custom DPI
  scaling. Treat this as a reminder to test real scaling, not as a layout to
  duplicate.
- [Little Setup Builder, Internet Archive](https://archive.org/details/tucows_262214_Little_Setup_Builder)
  is a historical install-tool reference with a screenshot. Its description
  highlights overwrite checks and cleanup after aborted installs: visual
  polish cannot replace truthful behavior and recoverable failure states.
- [Abstract onboarding study](https://dribbble.com/shots/14936270-Onboarding-screens-exploration-with-abstract-forms)
  explores organic shapes rather than a stock setup-wizard illustration. It is
  visual inspiration only; its artwork is not a project asset.

## Shader references

- [2D Lighted Flower Shape](https://www.shadertoy.com/view/XsByzm), aiekick,
  demonstrates a flower-shaped field with lighting. Shadertoy labels this
  entry **CC-BY-NC-SA-4.0**. Do not copy its implementation or artwork into
  Magnolia without establishing compatible rights.
- [Simple Rose Petal](https://www.shadertoy.com/view/Wdl3W4), jonobr1,
  uses a bent ellipsoid and a 3D distance-field approach; the page labels it
  **CC-BY-NC-SA-4.0**. It is a visual/technical reference, not code to ship.
- [Mystic Flower](https://www.shadertoy.com/view/XsjBRt), rigel, is a 2D
  palette/noise study. Its page badge says **CC-BY-NC-SA-4.0**, while the
  source comment says **CC BY 4.0**. These notices conflict; do not reuse its
  code or images without clarification from the author.
- [The Book of Shaders: Shapes](https://thebookofshaders.com/07/) explains
  distance fields, smooth edges, and polar-coordinate shapes conceptually.
- [Graphics Workshop, archived at Internet Archive](https://archive.org/details/github.com-ekzhang-graphics-workshop_-_2021-04-15_06-15-24)
  describes 2D procedural patterns, layered noise, rasterization and lighting.
  Its examples target a browser/WebGL GPU pipeline, not Magnolia's native
  CPU renderer; investigate licensing before reusing any code.

## Direction to explore

The previous left-illustration/right-panel composition resembled the
standard wizard the user rejected. The in-progress scene now explores an
original full-window layered botanical color field behind a compact,
high-contrast setup surface. Use the effect as quiet atmosphere, not behind
small text. Keep the chosen directory, opt-in PATH change, primary action and
clear cancellation visible; show real progress and honest success/error states.
Avoid adding decorative stages to a short install.

Magnolia's current `gui-shader` implementation uses CPU drawing on native
Windows/Linux. Shadertoy's GLSL/WebGL examples are not drop-in native shaders.
Prototype an original effect at a bounded resolution or as cached vector bands,
provide a static/reduced-motion fallback, and compare rendering cost and actual
native screenshots on target systems before shipping. This is a proposal, not
a claim that the reference effect, PATH behavior or Linux GUI is implemented.

## Flurry direction (2026-11-26)

The requested [video](https://www.youtube.com/watch?v=JWzBK87t19U) records
the Mac OS X Flurry screensaver. An [independent design retrospective](https://christowski.medium.com/the-last-screensaver-9ebe0211381b)
describes its gently moving colored light streams against black. The revised
installer uses its own small set of looping ribbon shapes and mixed colors,
not Flurry source code or images. This is a CPU polygon approximation rather
than a GPU particle simulation; its cost and appearance on Windows remain to
be measured. A static no-ribbon ablation and sampled animation are linked in
[the redesign notes](installer-redesign.md).
