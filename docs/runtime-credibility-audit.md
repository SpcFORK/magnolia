# Runtime credibility audit (in progress)

This is an evidence-based starting list, not a claim of a complete audit.

| Area | Evidence | Risk / required work |
| --- | --- | --- |
| GUI on Node | `GUI.createWindow` historically returned a web command recorder; Node has no browser document or presentation surface by default. On Linux, `linux.x11` can now call a typed subset of Xlib through Node's experimental built-in `node:ffi` where available; unsupported calls and older Node versions return errors. | This does **not** yet connect Node `GUI.createWindow` to that backend. Windows calls, GUI event-loop integration and real-display presentation/input tests remain required. Do not claim a recorder is a displayed window. |
| Browser GUI | The existing facade presented repeated frames, clipped and packed-image pixels, Unicode text, design-resolution scaling, resize, keyboard, pointer and wheel input, and close in Chromium (`test/gui-browser.integration.oak` and its browser harness). | This is focused coverage, not parity: verify other drawing commands, events, lifecycle, errors, worker ownership, performance and other browsers. |
| JS host arguments and detection | `args()` previously read `window.location` in every non-Node context, throwing in browser workers. It now uses the available host location or an empty list with UTF-8 conversion. The Magnolia-level `runtime.proc().argv` obtains its value from `args()` on all supported backends, rather than being a JavaScript-only field. Node detection requires Node identification fields rather than any `process` object, which permits common browser process shims. Tests exercise a real Chromium page and dedicated worker, simulated no-location hosts, a browser process shim and Node arguments. | Host-name detection is not a security boundary or a replacement for checking the capabilities each operation needs. Browser `runtime.proc()` still supplies placeholder `pid: 0`, `cwd: '/'` and `cpus: 1`; these are not real process facts and need a compatible capability/unknown-value design. The worker test covers argument reporting, not worker scheduling, lifecycle or GUI presentation. |
| JS parser | `lib/js-parse.oak` used to replace computed property keys with `__computed__` and drop unsupported constructs after warnings. It now preserves literal computed string keys, rejects lossy parses (including nested template expressions), handles UTF-8 for BMP/surrogate-pair `\\u` and `\\x` escapes, and rejects malformed untagged-template escapes. | Dynamic keys, getters/setters, spreads and braced Unicode escapes remain unsupported rather than implemented. The separate `lib/estree.oak` bridge still uses placeholder keys; add broader differential execution tests. |
| JS-to-Oak lowering | `lib/ast-js.oak` diagnoses but lowers `instanceof` and `in` as equality, and `>>>` as signed shift; `lib/estree.oak` can also emit placeholders while keeping a separate diagnostic list. | An unchecked diagnostic can produce a different program. Require a fail-closed executable pipeline and implement exact semantics with differential tests. |
| UI tree | `lib/ui-core.oak` `insertBefore` silently ignored depth violations, allowed cycles, and checked only the parent rather than the moved subtree. It now validates moves before mutation, rejects cycles/root moves, invalid anchors and over-depth subtrees; SDK builders propagate insertion failures. | Check the remaining tree mutations and batch callers for consistent failure handling. |
| Generated Go memory | `lib/codegen-go.oak` emits unavailable `memread`/`memwrite` helpers. `test/memory-alias.test.oak` passes in both interpreters and generated JS, but fails when generated as Go. | Implement or fail explicitly rather than relying on these helpers for native interop. |
| WebAssembly VM | `lib/wasm-vm-runtime.oak` implements `wait` as a no-op, pushes null for imports, and has incomplete spread calls and deep equality. `build --wasm` uses a separate source-wrapper path requiring `oak.run`, not this VM. The generator documentation previously claimed the opposite. | Programs relying on waiting can behave differently. Implement the intended semantics where possible or reject unsupported usage explicitly, with real generated-module execution and cross-runtime tests. Magnolia's Wasm CLI does not provide `oak.run`. |
| Thread API | `lib/thread.oak` documents `close` as a no-op. | Channel lifecycle behavior differs from a real close; specify and implement consistent semantics or surface an unsupported operation. |
| Native targets | `lib/linker.oak` labels Mach-O a stub; `lib/codegen-native.oak` labels its ARM64 generator incomplete. | Verify supported instruction and executable-format coverage; do not advertise complete target support without running generated binaries on target systems. |
| Nested GUI windows | `lib/GUI.oak` documents missing automatic events and compositing; `lib/gui-window-nest.oak` rejects child compositing. | Implement the missing path and exercise nested rendering/input, or keep the capability clearly unavailable. |

## JavaScript preamble and application code

A current build of the one-line program `print('hello')` produced a 94,629-byte
classic web bundle. Its generated entry module exports every public builtin,
which makes the prelude shaker retain those builtins even when the program
never uses them. This export behavior is deliberate compatibility with module
imports (`docs/build.md` and `test/conformance/builtin_module_exports.oak`),
not evidence that the program actually needs every builtin. Reduce it only
with an analysis that preserves observable module exports, first-class and
computed imports, shadowing and escaping module objects.

The same program with a four-byte VFS resource previously produced a 188,618-byte
bundle. VFS builds keep the entire prelude because dynamically supplied JS
modules can refer to runtime bindings. The browser/document adapter remains
application-specific code in that prelude; it should be replaced with a
Magnolia implementation behind a narrow host interop boundary, not merely
moved to another always-included JavaScript prelude. The optional iframe
path was removed: it rendered and executed pages in the host browser, bypassing
Magnolia's preview and sometimes its navigation. This breaks the former
`attach`/`detach` API. Canvas drawing now uses the existing Magnolia GUI
presenter, including its validation and image handling; the JavaScript host
still contains application-specific value, Promise and callback adapters.
Preserve supported explicit browser-host exports, VFS behavior and CSP
compatibility when replacing those remaining adapters.
The worker inbox, by contrast, buffers early messages and must not be removed
without lifecycle and worker-startup regression tests.

### Preamble feature boundaries under review

The name-based `__<ns>_builtin_<name>` compiler rewrite and its alias table
were removed: the current standard libraries no longer use that idiom, and
the rewrite incorrectly ignored ordinary lexical shadowing. A cross-backend
regression now checks the original failure.

| Preamble feature | Current use | Assessment |
| --- | --- | --- |
| `__oak_gui_web_createBrowser` / `__oak_gui_web_installBrowser` | Called by `gui-web.createBrowserHost` / `installBrowserHost`; the browser sample uses them via `web-browser-host`. | Application-specific JavaScript still embedded in the runtime. The iframe bypass was removed, and Canvas drawing now uses the Magnolia GUI presenter. The remaining value conversions, Promise and callback bridge need a Magnolia implementation with minimal host interop. |
| `__oak_node_x11` | Called by `linux-loader.x11` on Node. | An experimental, X11-specific FFI allowlist, not a general syscall implementation or working Node GUI. Isolate it behind a reusable, capability-checked native interop boundary; no Windows parity or display/input integration is proven. |
| `__js_RegExp` and `__Array` / `__Object` / other JS constructor aliases | Generated by `ast-js` / `js-runtime` for JS-to-Oak transpilation. | Language-interop support rather than Magnolia primitives. They should be linked for that consumer, not assumed necessary for unrelated programs; native RegExp semantics and cross-runtime behavior need coverage. |
| `___c10_hoist` | `build.oak`, for the C-target compiler pass. | A compiler-specific host hook, not application startup. Its JS identity implementation disables the optimization, not the generated program's semantics. Investigate routing the pass through the compiler rather than making it a universal runtime feature. |
| `___s_idents` | The JS prelude shaker. | Compiler support, not a user builtin. Removing it without a replacement causes the self-hosted shaker to retain the entire runtime. |
| `___runtime_tempdir` | `pack.oak` and `installer.oak`; native engine uses the same `.magnolia-pack-` prefix. | A shared packaging/installation host operation, not a browser-demo hook. Its narrow prefix and private-runtime placement merit generalization separately. |
| `__oak_from_host_text` / `__oak_utf8_decode` | Builtins, workers, Wasm and now browser host input. | General host/Magnolia byte-string conversion; required behavior should be tested with Unicode, malformed UTF-8 and surrogate boundaries, not removed merely because it handles web text. |

Browser positioning formerly only recorded a move. The Canvas host now applies
initial coordinates and moves in viewport CSS pixels, with viewport-based
centering that uses physical rather than design-resolution dimensions. The
browser test exercises actual element bounds and input after a move; the
standalone recorder still records only. The browser cannot move its enclosing
OS window or guarantee placement against arbitrary page CSS.

The GUI facade's fullscreen method still only records a command and updates a
flag on web; it does not invoke the browser Fullscreen API. It must not be
represented as implemented presentation. A real implementation must handle
asynchronous permission rejection, fullscreen-change events and cleanup.

`lib/js-runtime.oak` previously claimed JavaScript `delete` succeeded without
mutating anything. Plain Magnolia objects now have their keys removed and the
behavior is tested in both interpreters and generated JavaScript and Go. This
is not full JavaScript `delete` support: array holes, host property descriptors,
null/undefined exceptions and JS property-key coercion still need attention;
the helper returns false for non-object Magnolia values rather than claiming a
successful deletion. The same helper library's `for` loop also ran its update
expression after a return or throw; it now propagates either signal before the
update, while continuing to update after `continue`.

Prioritize behavioral failures and discrepancies over labels or cosmetic cleanup.
