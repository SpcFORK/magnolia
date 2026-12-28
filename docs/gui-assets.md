# Optional GUI indexed-PNG assets

`gui-assets` connects [`foreign(:png)`](foreign-imports.md) with the GUI
facade's bounded `drawPackedImageData` operation. Import it separately: the
main GUI facade does not load the decoder or macro dependencies merely to
create a window.

```oak
assets := import('gui-assets')
gui := import('GUI')

// Relative paths use the process working directory, not the source directory.
loaded := assets.loadIndexedPNG('images/icon.png')
if loaded.type = :error -> print(string(loaded))
// Within an already begun frame, and with a valid window:
result := assets.drawIndexedPNG(gui, window, 0, 0, loaded)
```

* `loadIndexedPNG(path, vfs?)` returns the original foreign result. The
  optional VFS has a synchronous `readFile(path)` returning a byte string or
  `?`; without it the host's filesystem/VFS is used. Reads are not cached or
  embedded by the builder. Foreign reads enforce a 1 MiB input limit; a VFS is
  responsible for bounding allocations before returning its data.
* The decoder supports **only** noninterlaced indexed PNGs of depth 1, 2, 4,
  or 8, with its own 64 KiB input, dimension, and pixel limits. It is not a
  general PNG decoder. Successful results contain a nested `.value` with
  `width`, `height`, `pixels`, and `argb`.
* `drawIndexedPNG(gui, window, x, y, loaded)` returns a load error unchanged
  without calling `gui`; on success it delegates to
  `gui.drawPackedImageData`, returning that presenter's result. The existing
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

The self-contained VFS/presenter fixture passes selected JS, Go and C bundles.
The MGB compiler currently truncates integer literals outside the signed
32-bit range: its `4294901760` comparison in that fixture fails even though
the decoded pixel itself is correct. Do not assume MGB image-program parity.
