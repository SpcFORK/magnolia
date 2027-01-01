# Browser simulation, headless inspection and host rendering

Magnolia's `web-browser` composes `web-fetch`, `web-sim`, `web-url`,
`web-document`, `web-dom`, `data-css`, `image-decode`, `image-png`,
`image-jpeg`, `image-scale`, `app`,
`ui-sdk`, `ui-viewport`, `gui-drawlist`, `js-parse`, and `style-bake`.
It provides a bounded DOM-driven text/image preview, simulated or real
fetching, navigation history, and a GUI frame. In JavaScript, gui-web can
also present a committed response inside an isolated **host browser iframe**;
the host implements the DOM, CSS, JavaScript and image rendering in that path.
Magnolia does **not** implement a complete web engine in native or bytecode
mode. The two paths have different semantics and security properties.

```oak
host := import('web-sim').create()
host.routeText('/index', '<title>Home</title><p>Hello <a href="/next">next</a></p>', 'text/html')
host.routeText('/next', '<p>Page two</p>', 'text/html')
b := import('web-browser').create({transport: host.request})
pending := b.navigate('/index')
host.pump()
view := b.snapshot()              // title, lines, links, URL and status
tree := b.dom()                   // independent copy of the committed DOM
next := b.openLink(0)
host.pump()
b.present(import('GUI'), host.window)
b.close()
host.close()
```

`web-sim` uses an explicitly pumped fixture queue. `routeText(url, body, mime)`
accepts Oak byte strings, including PNG or JPEG fixtures. A committed HTML
page automatically queues at most 16 `<img src>` requests through the same
transport. Pump again to complete those requests; navigation itself resolves
before image requests finish. `snapshot().images` reports `:loading`, `:ready`,
`:error`, or `:cancelled` with dimensions and source URL. Image failures do
not fail the page. A new committed page supersedes earlier image completions;
closing invalidates them without cancelling the underlying I/O. A pending or
failed navigation does not discard the prior committed page.
Response `Content-Type` field names are matched case-insensitively, including
when a custom transport preserves a nonstandard capitalization. A transport
should merge duplicate field names rather than supply conflicting case variants.

`image-decode.decode` selects PNG or JPEG from the bytes, independently of
file name or MIME type, and returns straight ARGB pixels. PNG supports
noninterlaced indexed 1/2/4/8-bit and 8-bit grayscale, RGB, grayscale-alpha
and RGBA, with CRC, zlib/Adler and filter checks. JPEG supports bounded 8-bit
baseline sequential grayscale or JFIF YCbCr with a single interleaved scan,
sampling factors 1 or 2, and no restart intervals. JPEG decoding is shared
with the Java resource pipeline. Progressive, arithmetic-coded, multi-scan,
CMYK/Adobe JPEG and PNG interlace/16-bit channels are not supported. Neither
format applies embedded color profiles; GIF, SVG, CSS background images and
`data:` URLs are not implemented. Malformed or unsupported inputs are errors.

This software is based in part on the work of the Independent JPEG Group.
See `third_party/ijg/README.ijg` and `third_party/ijg/LICENSE.md` for notices
and license terms; the decoder's IDCT and color conversion are modified ports.

`drawList(width,height)` returns `ui-surface` operations with ABGR colors in
`.value` and independent decoded rasters with straight ARGB pixels in `.images`;
`present` converts operation colors for web and typical X11 RGB targets while
Windows GDI uses BGR;
`resources()` also preserves alpha. `.links` lists hit rectangles for numbered
link rows, falling back to visible source-text rows when the numbered row is
offscreen; coordinates are canvas pixels and indexes are zero-based. A source
text row may contain surrounding text and is clickable as a whole. Images appear
in document order among text rows; numbered link rows follow the document content. `scrollTo(offset)` selects a
nonnegative vertical offset; `drawList` clamps it to the current content and
viewport and reports `scroll.offset`, `scroll.max`, `scroll.extent`,
`scroll.viewport` and the scrollbar track/thumb rectangle in `scroll.scrollbar`.
Successful navigation resets the offset. A retained `app`/`ui-sdk` toolbar
provides Back and Forward rectangles in `controls`; it uses the UI library's
built-in utility classes, not a browser CSS implementation. The sample wires
those controls, the wheel, Page Up/Down and scrollbar dragging to the shared
browser state. The DOM address and navigation controls remain accessible.
Scrolling is vertical only; partially visible text lines are omitted, while
images are cropped. HTML text is whitespace-collapsed and wraps approximately
at an eight-pixel character width; long unbroken words can overflow. These are
preview dimensions, not general web-page layout.
 Only links fitting in the viewport
are included. Images partially outside the viewport are clipped. HTML `width` and `height` accept integer pixel values
from 0 to 4096; inline CSS `width`/`height` accept integral `px`, zero or
`auto` and override the corresponding attribute. If only one dimension is set,
the other uses the intrinsic aspect ratio, rounded to a pixel; derived dimensions
are capped at 4096. Unsupported or invalid values are ignored. A zero dimension
emits no pixels. Scaling uses nearest-neighbour sampling. Each image sidecar
contains its visible `width`/`height` and its requested, bounded `layoutWidth`/
`layoutHeight`; `resources()` retains intrinsic dimensions and original pixels.
The draw list has a total budget of 65,536 output image pixels, truncating the
visible bottom when needed. Images use their document position, but are
always placed on separate rows rather than true inline formatting. `present(gui, window)` composites
each image over the preview's opaque background before calling `GUI.drawPackedImageData`;
this lets native opaque-only GUI backends display transparent images. It is
not general compositing over arbitrary content. The iframe separately uses the
host browser's supported image formats. Neither path implements full image
inline layout, high-quality image resampling or lazy loading.

## Headless source tree and CSS

`b.dom()` returns an independent copy of the committed `web-dom` tree, after
supported page scripts run. `web-dom` exposes `attribute`, `selectAll`,
`textContent` and `inlineStyle`; selectors are simple tags, `#id`, `.class`
or `*`. Source is bounded to 4,096 bytes, 512 nodes and depth 64. The tree is
not a live DOM; modifying a returned copy does not change the page. HTML parsing,
events, CSS selectors and browser tree construction remain incomplete.

The canvas and native GUI use `web-flow` to walk this DOM in document order.
It approximates block rows, inline text, simple wrapping and image placement.
`web-style` applies `color` and visibility from `display: none|block|inline`
in simple stylesheet selectors and inline declarations, with basic specificity
and inheritance. Block and inline display values do not yet change flow. Known `style-bake` utility classes also provide text colors and
hidden display. The viewport background and body text color use the existing
body cascade. Colors support the 16 basic names and `#rgb`/`#rrggbb`. Many CSS
properties, compound selectors, external stylesheets, `!important`, positioning,
inline formatting and full box layout are **not** implemented. Hidden element
links are not exposed as canvas navigation targets. PNG transparency is still
flattened over the body background rather than arbitrary content.

### Bounded script adapters

Inline classic JavaScript is parsed by `js-parse`. The supported subset is
string literals, string `+`, local string declarations and assignments to
`document.querySelector(...).textContent` or
`document.getElementById(...).textContent`. Inline
`<script type="text/x-magnolia">` (also `application/x-magnolia`) accepts
string literals, string `+`, local `:=` bindings and the equivalent `... <-`
DOM assignments. For example:

```html
<p id="greeting">Before</p>
<script type="text/x-magnolia">
name := 'Magnolia'
document.querySelector('#greeting').textContent <- 'Hello from ' + name
</script>
```

These are deliberately small source-to-mutation adapters, **not** complete
JavaScript or Magnolia execution. A script may contain up to 32 statements;
all actions and selectors must validate before any mutations occur. External,
unknown and unsupported scripts are skipped, counted in `snapshot().scripts`.
No general JS event loop or language VM is implied. `b.registerScript(mime,
compiler)` registers an additional synchronous **trusted host** adapter before
navigation; duplicate MIME registrations are rejected. The callback receives
source and `{type, target, method, class}` attributes and returns
`{type: :ok, actions: [{selector: '#id', text: '...'}]}` in Oak. At most 32
simple-selector text changes are accepted and validated atomically. Script
`src` is never loaded by these adapters. Registration does not confer sandboxing,
timeouts, isolation or safety on the compiler callback.

An Oak host can also opt in to a small subset of the **Voxellius/Voxel**
language using `b.registerScript('text/x-voxel',
import('web-script-voxel').compile)`. It parses local `var` string bindings,
string concatenation, and the same simple `textContent` assignments. Loops,
syscalls, imports and arbitrary execution are rejected. This is not VxC or
full Voxel support. The default host does not import or enable it.

For an explicitly Voxel-enabled demo, run `python3 tools/browser-demo.py
--voxel` (add `--magnolia PATH` for a built binary). Alternatively build the
optional entry with `magnolia build --web --esm --entry
samples/browser-voxel-web-lib.oak --output browser-web-lib.mjs` in the demo
site directory. It exports the same
`api` and `schedule` surface as the normal sample; the sample's Voxel example
is linked from the Magnolia language example. This increases bundle/build
cost and enables the bounded adapter for pages using its MIME type.

For an explicit Java experiment, an Oak host can register
`b.registerScript('text/x-java', import('web-script-java').compile)`. The
inline element supplies `data-class`, `data-method`, and `data-target`; the
adapter compiles one Oak Java-subset source class, invokes a static `()I`
method using the existing verifier and JVM interpreter with the 100,000-step limit and
writes its integer return value as text. It is **disabled by default**; this
allows the page to run that subset of Java and should only be registered for
trusted content. It is not general Java, DOM bindings, or a resource/security
sandbox. The Java adapter adds substantial compiler and VM code to a build and
is not included in the default browser bundle.

The substantially broader [CSS visual formatting model](https://www.w3.org/TR/CSS2/visuren.html)
and browser execution semantics remain unimplemented.

## JavaScript library and canvas demo

```sh
# From the repository root; builds the JS bundle and serves the complete site.
python3 tools/browser-demo.py
# Open the printed URL. Use --magnolia /path/to/magnolia to reuse a built CLI,
# --host 127.0.0.1 to restrict access locally, or --port to change the port.
```

The helper compiles the Oak entry point from the current checkout and copies the
sample to `tmp/text-browser-site`. Serve the site over HTTP(S), rather than
opening `index.html` as a `file:` URL, so the browser can load ES modules. The
generated bundle is intentionally not committed. Serving `samples/text-browser` without building the bundle will
show setup instructions rather than a working browser. For deployment, build
`samples/browser-web-lib.oak` with `magnolia build --web --esm` to a
`browser-web-lib.mjs` alongside `index.html` and `browser-demo.js`.


The generated ES module exposes its browser API as `module.default.api`, with
`createSimulation()` and `createNetwork()` methods:

```js
import browserModule from './browser-web-lib.mjs';
const browser = browserModule.api.createSimulation();
```

JavaScript hosts may also call `browser.registerScript(mime, (source, attrs)
=> ({actions: [{selector: attrs.target, text: source}]}))` with a trusted,
synchronous callback; invalid plans and thrown exceptions skip the script.
The callback is host code, not an isolation boundary. JavaScript callback
plans omit Oak's `type` field. The demo's “Magnolia language example” is
available via the second page.

The demo imports it explicitly; it does not read a parent frame or rely on a
browser global. `lib/web-browser-host` owns the reusable host factory; the
entry point and page live under `samples/`. The sample coalesces image redraws
with `worker.yield` on the owning event loop; this does not spawn a background
worker or move decoding off the UI thread. Oak values are converted to ordinary JS values and
Thenables to Promises. `route` registers UTF-8 text; `routeBytes(url, Uint8Array,
mime)` registers binary fixtures. After simulated navigation call `pump()`;
resources enqueued by a response need another pump. `render(canvas)` paints
the Magnolia text and image preview directly to Canvas 2D; the demo does not
create a page iframe. It needs a Canvas 2D context and an owner document to
composite decoded images. `onChange(callback)` reports current-document image
completion or failure so a host can redraw after asynchronous loads; passing
null removes the listener. `dom()` exposes a copy of the current bounded tree;
`response()` exposes the committed source response. CSS, layout and JavaScript
are limited subsets, not a full browser; see the limitations above.

When the demo itself is in a sandboxed iframe without `allow-same-origin`, its
origin is opaque. ES-module fetches then require CORS even for same-server
URLs. The sample server sends `Access-Control-Allow-Origin: *` only for the
two public module files and disables caching. Other hosting arrangements must
set the equivalent CORS header on `browser-demo.js` and `browser-web-lib.mjs`,
and their iframe/CSP policies must allow scripts and module fetches. The module
runs in its own frame; it does not need parent-frame global access.

For existing consumers, the separate optional `attach(iframe, onLink?)` API presents each successfully committed response in a
sandboxed `srcdoc` document. HTML uses the **host browser's** actual parser,
DOM, CSS/layout, JavaScript engine and image decoders; plain text is escaped.
Ordinary link clicks are forwarded to Magnolia's navigation, or to `onLink`
when supplied. `detach()` and `close()` remove the listener and clear the
frame. Scripts and styles in remote pages run inside the iframe, never by
inserting markup into the containing application's DOM. Scripted frame
navigation, fragments, popups, forms and page/parent messaging are not full
browser navigation: a script can navigate the iframe independently and bypass
the Magnolia history. Simulated fixtures are not a general subresource server:
inline styles/scripts and `data:` images work in the iframe. After the second
pump, successfully decoded PNG fixtures are transferred to the frame
as regenerated data URLs; this handles initial `<img src>` elements but is not
an implementation of arbitrary dynamic resource loading. External simulation
stylesheets, scripts and other resources remain blocked even if registered with
`web-sim`.

The iframe uses `sandbox="allow-scripts"`, **never** `allow-same-origin`, and
`referrerpolicy="no-referrer"`. Its origin is opaque, not the fetched page's
origin. A restrictive CSP blocks iframe subresources in simulation except
inline script/style and data/blob images; network mode allows HTTP(S)
script/style/image/font/media/connect requests. Browser CORS applies to
Magnolia's top-level network fetch, and iframe subresources have their own
host-browser policies. These restrictions change site behavior; cookies,
origin/storage, CSP, service workers, navigation and X-Frame-Options are not
reproduced. The browser's sandbox and CSP are defense in depth, **not** a
sanitizer, a network isolation guarantee or a CPU/memory/denial-of-service
sandbox. Page scripts can attempt network requests or frame navigation. Do
not rely on this to safely run hostile pages or protect sensitive data.
See the [HTML iframe sandbox rules](https://html.spec.whatwg.org/multipage/iframe-embed-object.html)
and [W3C CSP](https://www.w3.org/TR/CSP3/).

## Navigation, limits and security

`navigate`, `openLink`, `back`, and `forward` return Thenables. Newer started
navigation or `close()` invalidates an earlier pending navigation. Back and
forward refetch; up to 128 history entries are retained. HTTP errors with a
text body may be displayed. HTML, `text/*` and JSON bodies are limited to
4,096 bytes, 256 preview lines and 128 links. Plain-text and JSON previews use
the shared bounded physical-line reader: they split on LF without stripping CR,
and preserve empty and trailing lines. The limit is checked **after**
the transport reads the response. Image input is checked after fetching: PNG is limited to 64 KiB, JPEG to
1 MiB, and each is limited to 65,536 pixels; up to 16 image fetches may
be initiated per HTML document. Transport/network allocations can therefore
exceed these bounds. No charset detection, redirects or navigation timing API
is implemented. An explicit invalid transport never falls back to the network.
The default transport can reach host-accessible URLs, including on automatic
image requests. **Do not expose unrestricted navigation to untrusted users**:
URL checks are not an SSRF defense and the simulator is not a sandbox.

`web-url.resolve` handles HTTP(S) and absolute fixture paths, common relative
paths and queries. It uses `path.abs?` and `path.dir` but retains URL-specific
empty path segments. It strips fragments and rejects unknown schemes,
whitespace, backslashes, credentials and long URLs. It is not the
[WHATWG URL Standard](https://url.spec.whatwg.org/): encoded dot segments,
IDNA, full authority validation and browser-equivalent normalization are not
implemented. Do not use it for security decisions.

## Testing

`test/web-browser.test.oak` covers fetching, history, failures, supersession,
image lifecycle and GUI frame commands. `test/web-dom.test.oak` covers the
bounded source tree and inline CSS. `test/conformance/browser_images.oak`
checks the image/GUI composition across backends. `browser_image_scaling`
covers sizing, viewport clipping and alpha compositing; `browser_scroll`
covers scroll clamping, image cropping and toolbar hit regions; `browser_rgba` covers
transparent RGBA and the foreign macro; `png_color` checks all five filters,
the supported color types and malformed files. `test/browser-web.test.cjs`
tests the JS browser library with mocked network and Canvas.

`test/png-chromium-oracle.cjs` independently decodes the generated valid test
vectors in Chromium. Fully transparent RGB is not compared because Canvas
premultiplication discards it; partial-alpha readback allows one rounding unit.

`test/browser-real-host.cjs` runs the served sample in Chromium using
`playwright-core`; it verifies canvas text and background colors, scaled PNG and baseline JPEG
pixels and alpha compositing, UI toolbar buttons, scrollbar drag and wheel
scrolling, link/back navigation, delayed network images,
and ES-module loading when the demo is embedded in an opaque-origin iframe.
The page being previewed is not rendered in an iframe.
Run it with Playwright and a Chromium executable supplied by the environment:

```sh
NODE_PATH=/path/to/node_modules CHROMIUM_PATH=/path/to/chromium \
  node test/browser-real-host.cjs http://127.0.0.1:4173/
```

This is a targeted Chromium/headless test, not proof of Firefox/Safari, native
display pixels, arbitrary websites, security isolation or standards parity.
