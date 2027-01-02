# Browser website ablation: first checkpoint

## Scope and references

This is a **first ablation**, not a claim that Magnolia renders the modern web.
The canvas path is Magnolia's own DOM/flow approximation; the host iframe path
is not used for these measurements. The [TodoMVC template at commit
`dbccc73a9584ed693d206dc0fb8cceabb81aaab8`](https://github.com/tastejs/todomvc-app-template/blob/dbccc73a9584ed693d206dc0fb8cceabb81aaab8/index.html)
is a real upstream HTML file, but is only a 2,726-byte static template, not a
running advanced website. The source is fetched locally for the study, not
redistributed here. Its SHA-256 is
`c4dfe03c412277797115a7bb653a191bfc02e89fc005f071e36e6adbf4aa927d`.

The broader [Tabler dashboard project](https://github.com/tabler/tabler)
describes Bootstrap-based dashboard layouts, CSS, scripts and plugins. It is a
much more demanding eventual target, not a supported Magnolia application.
As a separate diagnostic, a 388,879-byte GitHub HTML response for that project
was rejected with `response exceeds 4096 bytes`; GitHub pages change over
time and this one observation is not a stable benchmark. Simply raising the
limit would not implement tree construction, CSS layout or JavaScript, and
would expose existing algorithms and resource usage to larger inputs.

The [Bolt project](https://github.com/C1ht/Bolt) describes parsing, rule
indexing, layout caching and viewport-culling as distinct phases. Those are
its authors' claims, not comparative measurements or copied code. They suggest
measuring our phases separately and avoiding repeated work, while checking
correctness. TodoMVC's [application spec](https://github.com/tastejs/todomvc/blob/master/app-spec.md)
requires editing, filtering, checkboxes and persistence: showing the static
words is not equivalent to running the app.

## What was measured

Five alternating fresh Node 22.22.3 processes per version, each loading the
same source through the simulated transport and doing five warmups plus 50
checked repeated `drawList` calls. Each result is serialized and SHA-256
checked; before and after hashes, navigation title, text, links, and script
counts agree. Timer includes draw-list generation, host conversion and hash
computation, not canvas painting, network, bundle build, browser startup or
cold first layout. Shared Linux host; these are small samples and not a
cross-browser ranking. Raw measurements and bundle hashes:
[`bench/browser-study/todomvc-redraw-2026-11-26.json`](../bench/browser-study/todomvc-redraw-2026-11-26.json).

| viewport | Before median (range), ms/draw | After median (range), ms/draw |
| --- | ---: | ---: |
| 800×600 | 3.766 (3.611–4.619) | 0.319 (0.298–0.380) |
| 400×140, scrollbar | 4.886 (4.450–6.470) | 0.274 (0.267–0.352) |

The old path recomputed DOM styles and flow every draw, twice when a scrollbar
needed a narrower layout. The new per-browser cache retains at most two
layout widths for the committed tree; navigation and close invalidate it, as
do per-image annotations during synchronous/reentrant loading. Image readiness
and extent remain computed on each draw. It speeds **repeated checked redraws**,
not initial parsing, network, CSS completeness, canvas rasterization or site
compatibility. `test/browser-web.test.cjs` checks resize, scrolling, navigation,
returned-value mutation and delayed image readiness; the native/bytecode browser
suite also checks drawing reentrantly during synchronous image completions.
Real Chromium canvas regression was also run separately; the Node timing is
not a Chromium timing. Layout memory remains bounded by two flow results for a
bounded document; no blanket memory reduction is claimed.

The static template produced title `Template • TodoMVC`, 13 extracted text
lines, six links and two skipped external scripts. The CSS files and JavaScript
modules are not loaded by this pipeline, and inputs, toggles, edits, filtering,
storage and correct visual layout are not implemented. There was no pixel
comparison against the complete upstream site. The Tabler page and other real
websites remain blocked by source limits and many unsupported web standards.

## Reproduce

```sh
mkdir -p tmp/browser-study
# Fetch the pinned upstream file from GitHub; requires the authenticated gh CLI.
gh api 'repos/tastejs/todomvc-app-template/contents/index.html?ref=dbccc73a9584ed693d206dc0fb8cceabb81aaab8' > tmp/browser-study/source.json
python3 -c "import base64,json,pathlib; p=pathlib.Path('tmp/browser-study'); (p/'todomvc-index.html').write_bytes(base64.b64decode(json.loads((p/'source.json').read_text())['content']))"
sha256sum tmp/browser-study/todomvc-index.html
python3 bench/bench-browser-redraw.py BEFORE.mjs AFTER.mjs tmp/browser-study/todomvc-index.html --samples 5 --iterations 50 --output tmp/browser-study/results.json
```

Bundles are produced by `python3 tools/browser-demo.py --magnolia BINARY
--site SITE --prepare-only`. The binary and benchmark input files must resolve
within the repository, and generated bundles must be trusted: Node's VM is not
a security sandbox. The measured before/after binaries embedded
working-tree libraries and are local artifacts, not tagged commits; exact
original bundles are not included. Reproducing the same comparison requires
retaining or rebuilding binaries from the matching source states. The script
checks output equivalence, but does not compare with a standards browser.

## Next correctness gates

1. Bounded but larger-source parsing, with adversarial-size and memory tests;
   HTML tokenizer/tree-builder coverage before declaring site support.
2. External stylesheet loading with clear origin/resource policy, followed by
   real CSS selectors, cascade, box model and layout.
3. Canvas form controls and event dispatch, real script execution strategy,
   isolation and cancellation; current tiny script adapters are not a JS engine.
4. Fixed viewport and font, screenshot and DOM/interaction comparison against
   Chromium on pinned open fixtures, plus phase timings and raw samples.
5. Only then use complex multi-page sites such as Tabler as higher-level gates.

## Additional Chromium regression

The first run of `test/browser-real-host.cjs` used Python's generic HTTP
server and failed its final sandboxed-embedding check: that server did not send
the CORS headers required for ES modules in an opaque-origin frame. Repeating
with `tools/browser-demo.py`'s `SampleHandler`, which sends those headers for
the two public modules, passed the complete Chromium regression, including
canvas interaction, PNG/JPEG pixel checks and sandboxed embedding. The test
now checks both module responses for opaque-origin CORS before launching
Chromium, so a generic server fails immediately with an actionable message.
Hosts must supply equivalent module CORS headers; the failed configuration is
not fixed by the browser engine. This test is separate from the draw-list
timing above and does not establish correctness on the full TodoMVC site.
