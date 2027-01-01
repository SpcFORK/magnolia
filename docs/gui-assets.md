# GUI indexed-PNG assets

The `GUI` facade connects [`foreign(:png)`](foreign-imports.md) with its
bounded `drawPackedImageData` operation. The `gui-assets` implementation can
also be imported directly by applications that provide their own presenter.

```oak
gui := import('GUI')

// Relative paths use the process working directory, not the source directory.
loaded := gui.loadIndexedPNG('images/icon.png')
if loaded.type = :error -> print(string(loaded))
// Within an already begun frame, and with a valid window:
result := gui.drawIndexedPNG(window, 0, 0, loaded)
```

* `loadIndexedPNG(path, vfs?)` returns the original foreign result. The
  VFS has a synchronous `readFile(path)` returning a byte string or `?`; a
  reader function may also be passed directly. Without either, the host's
  filesystem/VFS is used. In Virtual code pass `vfs.readFile` directly, since
  guest closures inside objects are not bridged to host library calls. Reads are not cached or
  embedded by the builder. Foreign reads enforce a 1 MiB input limit; a VFS is
  responsible for bounding allocations before returning its data.
* The shared decoder supports noninterlaced indexed PNGs of depth 1, 2, 4,
  or 8 and 8-bit grayscale, RGB, grayscale-alpha and RGBA, with 64 KiB input,
  dimension, and pixel limits. Color profiles, 16-bit channels and interlacing
  are not supported. The function name is historical. Successful results contain a nested `.value` with
  `width`, `height`, `pixels`, and `argb`.
* `GUI.drawIndexedPNG(window, x, y, loaded)` returns a load error unchanged;
  on success it delegates to `GUI.drawPackedImageData`, returning its result.
  The injectable function `gui-assets.drawIndexedPNG(gui, window, x, y, loaded)`
  accepts an injected presenter. The existing
  presenter requires an in-bounds opaque raster; decoded transparent or
  translucent PNGs are **rejected**, not composited. It also has a pixel cap
  and backend-specific requirements. Check the returned `type` for failure.
* Begin and end frames as usual; this helper does not create a window, flush a
  frame, transfer a file to a browser, or guarantee actual presentation.
  Native X11/GDI use the existing slower exact-run fallback; the web bridge
  must consume the recorded `:argb32` command. Test real host rendering where
  needed. Passing a custom presenter requires the same method contract.

`test/gui-assets.integration.oak` is a repository-root headless test using the
checked-in one-pixel fixture and a fake web frame bridge. It verifies command
contents and rejection paths, **not** browser or native display pixels.

The self-contained VFS/presenter fixture passes selected JS, Go, C and MGB
bundles, including the `4294901760` opaque-pixel comparison. These tests use a
fake presenter and do not establish actual display or general backend parity.

Importing the full GUI facade now also loads the PNG decoder and its
dependencies. Measure startup and memory in applications where that matters.
