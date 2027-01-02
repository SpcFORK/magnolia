# Support and verification boundaries

This is a snapshot of project evidence, not a blanket compatibility or
production-support promise. Individual programs, host APIs and library modules
can have narrower support. See the linked documents and rerun tests on the
actual target before deploying.

| Area | Current boundary | Evidence and remaining work |
|---|---|---|
| Tree interpreter and bytecode | Both run the core Oak suite on Linux. They are not isolated execution environments. | The latest local bytecode run passed 3,780 tests, with six skips and optional suites missing prerequisites. Other OSes and every language feature are not certified by that result. |
| Generated JavaScript, Go and C | Available backends with partial, case-by-case conformance, not interchangeable implementations. | The [conformance corpus](../test/conformance/) lists expected results and known differences. Generated Go has unresolved mutable-string aliasing and other unverified append and host-API cases; see [optimization closeout](optimization-closeout.md). Transpilation alone does not prove native compilation or execution. |
| Virtual interpreter and Wasm | Experimental; do not assume full interpreter parity. | The current Wasm engine cannot execute Magnolia's generated Oak VM; see [Wasm engine](wasm-engine.md). |
| Windows | Native builds, installer, and Win32 GUI paths exist; graphics/audio and optional DLLs have separate requirements. | Historical hosted runs exercised some Windows paths but also failed in other tests; current working-tree Windows behavior and real devices require native verification. Cross-builds are not runtime tests. See [platform dependencies](platform-dependencies.md). |
| Linux | Local interpreter, installer and headless tests run; native desktop rendering needs X11 and appropriate system libraries. | An X server, cgo-enabled build and platform dependencies are needed for the native library-loading path; headless tests do not validate a real display or sound device. |
| macOS | Go runtime builds are supported by the source build path; a native macOS desktop GUI is not implemented. | Real macOS runtime and installer behavior on the current working tree needs hosted or physical testing. |
| Web UI | Rendering requires a browser and compatible host bridge. | Headless or generated-output tests do not establish browser, graphics-device or accessibility coverage. |
| Security | Magnolia programs, native/foreign calls and compile-time macros must be trusted. | Raw memory and native library APIs can access process capabilities; macros can perform I/O. They are not a sandbox. See [pre-merge review](pre-merge-review.md) and [security triage](codeql-prerelease-triage.md). |
| Editor integration | VS Code TextMate and Vim syntax highlighting are bundled for the four source extensions. | The restored tools include tests against TextMate/Oniguruma and Vim, but are lexical highlighters rather than parsers or language servers. See [editor setup](../tools/oak-vscode/README.md). |

For installation details and external dependencies, see [installation](install.md)
and [platform dependencies](platform-dependencies.md). Scanner reports,
historical hosted results and locally run tests should not be confused with a
current, complete release qualification.
