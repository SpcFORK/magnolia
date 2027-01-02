# Small and low-import library review

This is an initial, source-based audit, not certification that every backend
works. The full ordered inventory and its lexical/dynamic-import limitations
are in [library-inventory-audit.md](library-inventory-audit.md). In particular,
zero imports does not mean zero consumers, a small source file can cause a
large dependency graph, and code embedded as a string or produced by macros
is not counted as an ordinary import. The decisions below preserve public
imports; no library is removed solely because repository references are few.

## Smallest modules and immediate actions

| Module(s) | Evidence and action |
| --- | --- |
| `email` | 223-byte public facade over SMTP, POP and IMAP. No static internal consumer was found, but external imports remain possible. Keep; inspect transitive protocol/network costs before changing its facade. |
| `me-device-profile` | Four explicit constants used by `midlet` through `./me-device-profile.oak`. The earlier inventory missed this relative import. Keep as an explicitly bounded device profile, not a general MIDP capability claim. |
| `web-sim-virtual`, `web-sim-wasm` | Explicit adapters with separate consumers in `test/web-sim-wasm.integration.oak`; one executes trusted Oak code with host I/O and is not a sandbox, the other exposes native Wasm handles. Keep separate from ordinary browser GUI and preserve their limits. |
| `b64-hex` | Pure compatibility re-export of `hex`. `b64` now imports `hex` directly, eliminating one intermediate module from that dependency graph; direct `b64-hex` imports remain supported. Five compatibility assertions pass in tree, bytecode, generated JavaScript and generated Go. A `b64`-only web bundle resolved five modules before and four after; its generated size fell from 143,644 to 142,818 bytes (826 bytes, about 0.6%). This is one fixture, not an overall application or runtime improvement. |
| `syntax-templates` | Fixed AST template constructors used by three macro/compiler modules and tested by `test/ast-quotation.test.oak`. Keep. |
| `gui-event-bus` | Shared lazy event-bus boundary for `GUI` and `app-core-gui`; aliases resolve to `async-event-bus`. Keep rather than duplicate listener management. Audit of `app-core-gui` found that closed/closing windows could acquire scoped subscriptions; guards and regression tests were added. The focused suite passed in both interpreters, the facade integration ran in both, and the conformance case passed native, bytecode, JavaScript, Go and C. |
| `runtime-native` | Supplies the native/bytecode bundle preamble via `runtime-codegen`; its dynamic import appears inside the emitted source string, not as a static import by this module. Keep; examine dynamic cycle behavior separately. |
| `web-browser-voxel-host`, `web-browser-host` | Application-specific browser-host adapters. Their consumers include browser sample entry points; neither should become a runtime builtin or be auto-installed. The JS iframe adapter still sits in `runtime-js`; relocating it without changing its explicit API or VFS semantics remains open. |
| `win-common` | Shared pointer/COM helpers used by five Windows GUI backends. Keep; pointer safety and success-code interpretation require platform tests. |
| `data`, `image` | Public aggregate facades with 11 and 10 direct literal imports despite tiny files. Do not infer small load cost from source size. Their all-format dependency graphs should be measured and reduced without silently dropping exported formats. |
| `image-decode` | Shared PNG/JPEG signature dispatch; used by multiple consumers. `foreign-macros` also generates its import, which the literal scanner cannot count as a direct edge. Keep; coverage should include malformed inputs and both decoders. |
| `web-runtime` | Shared platform detection used by GUI and web transport. Keep, but its definition of Node/browser must be checked against process polyfills, worker contexts and alternate JS hosts. |
| `web-script-expressions` | Bounded string expression evaluator shared by three explicit DOM language adapters. Keep separate from the general JS language runtime; its restricted accepted expression set is not general JavaScript evaluation. |
| `math-base`, `math-geo` | Foundational math and shared geometry helpers, used to avoid dependency cycles. Keep. Edge cases such as invalid numeric types and large values need independent backend tests. |
| `syntax` | Compatibility facade used extensively by compiler and tests; its multiple dependencies are deliberate. Keep. |
| `foreign-native` | Referenced by the Virtual bytecode default registry and through macro-generated imports. The inventory counts the former but cannot count the latter. Keep; this is a machine-word ABI boundary and does not establish memory or ABI safety. |
| `gui-assets` | `GUI` delegates PNG asset loading and presentation here; integration tests exercise its two entry points. Keep, with documented image/presenter limits. |
| `audio-complex` | Shared by audio modules; arithmetic helpers are real, not mock code. `freqToMidi` has no explicit invalid-domain policy and only a narrow positive-input test was found; assess zero/negative and rounding behavior before changing its API. |
| `app-core-worker` | Owns an existing latest-result lane but does not create, join or terminate workers. Tests cover this scoped role; keep separate from the worker implementation. |
| `swf-tag-header` | Shared byte-level SWF tag helper with several internal and test consumers. Keep; it is not an automatic GUI/runtime hook. |
| `gui-native-win-vulkan` | Small Windows Vulkan facade over initialization/presentation components; its source size is not a measure of the full subsystem. Real driver/Windows presentation and fallback behavior need independent verification. |

## Remaining zero-literal-import group

| Module(s) | Review / next action |
| --- | --- |
| `writes`, `sample`, `unicode-utf8-index` | Shared endian operations, PCM sample conversions and UTF-8 byte-index helpers, respectively. Each has multiple internal consumers. Keep; distinguish byte validity and PCM edge handling from broader Unicode/audio support. |
| `gui-shader-projected` | Supplies shader *source snippets* consumed by `gui-shader`; it does not compile or execute shaders. Keep the advertised boundary and test GPU backends separately. |
| `socket`, `websocket` | Facades over host runtime calls, not standalone implementations. Browser raw-socket and server limitations must remain explicit; retain them while comparing actual backend behavior. |
| `linux-constants`, `windows-constants`, `windows-flags`, `gui-input` | Shared platform constants/key vocabulary used by other libraries. Zero imports is expected; keep. Verify values and input translation against actual target APIs rather than taking constants as proof of live platform support. |
| `config-files`, `gui-assets` | They invoke `foreign` macros; lexical import count misses dependencies those macros generate. Keep and evaluate their actual file/decoder error paths. |
| `bitwise` | Public wrappers for bit operations and pointer helpers; direct consumers plus tests and samples exist. Keep pending cross-backend wide-integer and pointer semantics checks. |
| `app-core`, `app-core-events`, `app-core-worker` | Synchronous single-lane scope and explicit ownership adapters; multiple tests/consumers exist. Keep; do not present their scoped ownership as worker scheduling or GUI presentation. |
| `simulation-world` | No scanned library consumer, but samples and conformance fixtures use the bounded headless store. Keep as simulation, not a GUI presenter; assess whether external users rely on it before any consolidation. |
| `cli-help` | Plain shared text used directly by `cmd/build.oak` and `cmd/help.oak`, which the earlier library-only consumer inventory missed. Keep. |
| `runtime` | Magnolia-facing engine capability and lifecycle facade. It is not free of backend dependencies merely because it contains no `import()`; audit each host hook's actual support. |
| `ui-surface` | Shared UI protocol constants and operations with 12 library consumers plus tests/samples. Keep as the contract boundary; the size of its consumer graph does not imply functioning presentation. |
| `gui-sound-web` | Browser audio-element adapter used by `gui-audio`, with a scoped web integration test. It does use real browser APIs, but support for autoplay failure, async error and actual audible playback must be judged from browser tests, not zero-import status. |
| `std` | Core library with hundreds of consumers; zero direct imports is intentional. Keep. |
| `jvm-graphics-font-metrics` | 146,864-byte generated JDK 11 font-metrics/glyph dataset, no literal Oak import found in the scanned tree and no direct name reference or autoload registration found. It is a strong review candidate, not yet safe to delete: the standard-library registry embeds all files and external/dynamic imports may use it. Confirm provenance, supported public API, generated artifacts and integration before pruning or externalizing. |
| `runtime-js` | 185 KB embedded JS preamble, imported by `runtime-codegen`; it also has dependencies represented inside its source string that this inventory deliberately does not count. Review and reduce separately as documented in [runtime-credibility-audit.md](runtime-credibility-audit.md). |

The inventory is a point-in-time snapshot. Future passes should expand beyond
these groups, compare runtime behavior and actual transitive bundle size, and
replace the one-off lexical inventory with an Oak-native, tested graph tool.
