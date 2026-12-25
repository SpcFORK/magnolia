# Browser worker graph

A real dedicated worker prepares graph samples. A manual worker pool is pumped
by `GUI.run` on animation-frame callbacks; a latest-only lane discards stale
results. `index.html` is an intentionally small Canvas bridge for this sample's
frame markers, rectangles and lines, not a general Magnolia GUI renderer.
The host is called through `webFrameBridge` with the completed command list.
The worker never touches the page canvas.

From the repository root:

```sh
mkdir -p build
./magnolia build --entry samples/web-worker-graph/graph.oak --output build/worker-graph.js --web
cd samples/web-worker-graph
npm install --no-save --no-package-lock --ignore-scripts puppeteer-core @sparticuz/chromium
node harness.mjs
```

The harness serves the page over loopback HTTP, runs Chromium, and checks the
worker context, latest version, callback ownership, values and Canvas pixels.
Use `CHROME=/path/to/chromium` to select an installed browser and `MG_BUNDLE`
to override the bundle location. Chromium also needs its system libraries,
including NSS; minimal Linux containers may need `LD_LIBRARY_PATH` configured.
The page must be served over HTTP(S), not opened as a `file:` URL, so its worker can load the same bundle.

This is a bounded correctness demo, not a benchmark. It does not exercise the
retained UI viewport, arbitrary GUI command types, native windows or clipping.
