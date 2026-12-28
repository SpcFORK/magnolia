# Rotating a projected pixel-art disc

`image.projected` implements the flat-disc technique shown in [Jonty's video](https://m.youtube.com/watch?v=3fBORqGLCrs): undo an orthographic squash, rotate in the plane, and squash again. It is not 3D reconstruction: everything, including any artwork outside the disc, is transformed as one flat plane.

```oak
img := import('image')
ui := import('ui-sdk')

// Unsigned 0xAARRGGBB pixels in row-major order, including alpha.
sprite := { width: 2, height: 2, pixels: [
  4294901760, 4278255360, 4278190335, 4294967295
] }
options := { squash: 0.45, axis: -0.7, background: 4278190080 }
frame := img.projected.frame(sprite, options)
animation := img.projected.frames(sprite, options, 16)
// Check .type = :ok before using these results.
current := ui.image.frameAt(animation, 3) // caller supplies the tick
```

`frame(image, options)` and `frames(image, options, count)` return `{type: :error, message}` on invalid inputs. Successful frames contain `{type: :ok, width, height, pixels}`; animations contain `{type: :ok, width, height, frames}`. `frames` generates evenly spaced angles starting at `options.angle`; the repeated endpoint is omitted. It neither plays nor schedules frames. `frameAt` wraps integer ticks, including negative ticks. Inputs are not modified.

Coordinates are pixel centers, x right and y down. The output has the same dimensions as the source, so artwork rotating beyond that rectangle is clipped. `cx` and `cy` default to `(width-1)/2` and `(height-1)/2`. Angles are in radians. `angle` defaults to zero; positive spin is clockwise on screen. `axis` (default zero) points along the plane's **unsquashed** projected axis; its perpendicular is scaled by `squash` (default 1). Choose axis perpendicular to a known squash direction. The inverse mapping is `P R(-angle) P^-1`, where `P = R(axis) diag(1, squash) R(-axis)`. All coordinates and angles must be finite numbers in [-1000000, 1000000]; squash must be between 0.001 and 1 inclusive.

The nearest source center is selected with `floor(position + 0.5)`, after testing the half-open source rectangle `[-0.5,width-0.5) × [-0.5,height-0.5)`. Floating-point roundoff can affect samples exactly at a boundary. Out-of-bounds pixels receive `background`, default transparent black (0); source pixels and background are copied exactly, without alpha blending. Nearest-neighbor sampling may duplicate or discard features.

Images must have positive integer dimensions at most 4096 each and at most 262144 pixels, with exactly that many unsigned 32-bit ARGB integer pixels. Animations are limited to 64 frames and 1310720 total frame pixels. These are CPU/memory safety limits, not a real-time guarantee; precompute frames for animation. Convert other image-format representations to packed ARGB before calling.

## GUI and retained UI composition

`GUI.projectedImageFrame` and `GUI.projectedImageFrames` expose the same generator. Within a GUI frame, `GUI.drawProjectedImage(window, x, y, sprite, options)` generates one image and delegates to `drawPackedImageData`. To reuse precomputed frames, call `ui.image.drawFrame(gui, window, x, y, animation, tick)`; `ui.image.drawProjected` renders on demand. These return the GUI host's error if drawing fails.

The GUI packed-image path currently requires **fully opaque** pixels, a fully contained viewport rectangle, dimensions at most 4096 and at most 81920 pixels. Set an opaque background and supply opaque input, or composite transparency yourself first. An opaque background alone does not make transparent source pixels opaque. There is no implicit scaling or clipping in this path.

`ui-sdk`'s retained DrawList does not currently contain an image opcode. These UI helpers are immediate composition, not retained image nodes: begin a GUI frame, draw the background, draw the image, present `ui.frameOverlay(app)` via `gui-drawlist.present`, then end the GUI frame. The overlay may cover the image; it does not clip the image to a retained node. Check each result.

## Shader coordinates

`gui-shader.projectedSpinTransform(cx, cy, squash, axis, angle)` validates the same parameters once. Pass the successful transform and each fragment coordinate to `projectedSpinSource(transform, x, y)` to obtain `{x, y}` in the original image. The fragment must implement the bounds check and nearest sampling above. Shader CPU colors are packed RGB with red in the low byte; they are **not** the ARGB words accepted by the image/GUI API. Convert channels when crossing those APIs (see `gui-shader-raster`).

`glslProjectedSpinSource()` and `hlslProjectedSpinSource()` provide equivalent coordinate-function source snippets; they do not compile a shader, sample a texture, set nearest filtering or implement clipping. Convert fragment and texture coordinates to the same y-down pixel-center convention and explicitly handle out-of-range samples. GPU compilation and presentation have not been verified by the CPU tests.
