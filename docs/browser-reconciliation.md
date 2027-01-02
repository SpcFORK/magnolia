# Canvas browser: remote-based reconciliation

The canvas browser remains an experimental, bounded preview, not a
standards-compliant web browser or a security sandbox. The current reconciliation
candidate is in `tmp/browser-reconcile`; it has **not** been committed or
pushed. A compact review archive, `tmp/browser-reconcile-candidate.tar.gz`,
contains the 61 candidate files and a manifest against `74ac183`; its SHA-256
is `3b5b8f4a0af169fbb112b8d361c7b3b4476316cd1661e916e78ada318973de31`.
Review its contents before applying them to another tree. The candidate starts
from the remote branch and keeps its existing indexed PNG
decoder intact. The browser uses the generalized PNG decoder separately; this
is deliberate duplication pending compatibility review. The candidate adds
narrowly scoped XML-reference decoding and an ES-module host bridge rather
than replacing unrelated remote changes wholesale. Its prerequisite ES-module
and UI fixes have since been published separately.

With the candidate binary, 188 selected browser, app, UI and data-format tests
passed in each of native and bytecode. Eight focused generalized-PNG and shared
DEFLATE conformance checks passed across native, bytecode, JavaScript and Go.
The generated ESM browser bundle passed the Node browser regression, and the
sample passed its full real-Chromium canvas regression. These checks cover
selected HTML, drawing, navigation, images and adapters, not arbitrary sites.
The optional `--voxel` sample was also reconciled: its bounded adapter passed
four-backend conformance, a Node host test and a real-Chromium canvas test.
It is a narrow source adapter, not VxC or general Voxel execution.

## Isolated redraw comparison

For this remote-based candidate, a second binary was built with only the
`layoutAt` cache lookup replaced by a direct layout call. Five alternating
fresh-Node process pairs performed 50 checked draws per viewport on the pinned
TodoMVC template described in [the original ablation](browser-website-ablation.md).
Every draw-list hash matched. Median times (ranges) were:

| Viewport | Direct layout | Cached layout |
|---|---:|---:|
| 800 × 600 | 2.567 ms (2.400–2.706) | 0.254 ms (0.232–0.272) |
| 400 × 140, scrolling | 3.392 ms (2.679–3.893) | 0.206 ms (0.162–0.351) |

Times include conversion and hashing, not canvas painting. The extracted page
omits its external CSS and scripts; controls, interaction and full-site
correctness are not established. Raw samples and generated-bundle hashes are in
`bench/browser-study/todomvc-redraw-reconciled-2026-11-26.json`. The original
fixture is not redistributed; see the pinned fetch and hash in the ablation.
The two candidate binaries and bundles are local artifacts, not tagged commits.

## Remaining publication checks

- Review the newly added app/image dependencies and decoder duplication;
  validate both the existing remote indexed decoder and the generalized one.
- Run broader backend and UI regressions and add appropriately scoped CI.
  The overall GitHub CI is still in progress. A Windows installer workflow
  timed out after two minutes in the frame/UI test step; the same selected
  command passed on Linux in 2.18 seconds. The Windows cause is not established.
  The macOS tree-walker job also failed; its detailed logs could not be
  retrieved in this environment, so the cause remains unknown.

## Later CI and backend follow-up

The published branch has moved beyond the archive's `74ac183` base; rebase
and revalidate the candidate rather than applying it over the current tree.
A JavaScript method-name fix and CRLF-safe runtime tree shaking were published
separately. The latter reproduced the Windows generated-JavaScript syntax
error with a CRLF runtime on Linux; event-bus, animation and ESM bundles then
ran successfully. The `b037f14` integration and Ubuntu jobs passed, but its
Windows job still timed out and macOS tree-walker failed. Newer checks remain
pending; CI diagnostic changes aim to expose the remaining failure details.

The published C builtin fix removed the UI row fixture's original null call,
but its generated C output still has missing coordinates. The row case
remains a known divergence, and does not establish canvas-backend parity.
