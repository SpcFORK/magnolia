# Pre-merge review notes

This PR contains a large cumulative change set, including performance work,
new runtime facilities, macros, comprehensions, foreign inputs and a source
installer. Review the detailed historical entries in the PR alongside the
following boundaries; successful builds alone do not establish portability.

- Macros execute code during expansion and are not a sandbox. Hygiene is
  limited. Foreign adapters validate paths and bound the built-in host reader,
  but a custom VFS must bound its own allocations. Format support is explicit;
  for example PNG support is a restricted indexed-color subset. See
  `syntax-macros.md` and `library-optimization.md`.
- Native FFI and executable-memory operations are unsafe. Generated Go FFI
  uses stubs; JavaScript, native, C, and other backends have different support.
  WAT/Wasm coverage is not equivalent to full WebAssembly compatibility.
- Installer builds from a local source tree and does not install system GUI,
  graphics, or audio dependencies. See `install.md` and
  `platform-dependencies.md`. Linux, Windows and macOS cross-builds are not a
  substitute for running the installer and GUI on each operating system.
- `go vet ./...` reports `unsafeptr` at `env.go`'s `rawMemoryRegion` and
  `runtime_jit_unix.go`'s `jitCopyIn`. These are explicit integer-address to
  memory conversions for native memory and mapped JIT code. They require
  valid address, length and lifetime guarantees from their callers; suppressing
  this analyzer does not make those APIs safe. CI runs the remaining vet
  analyzers with `-unsafeptr=false` while these warnings remain open for a
  dedicated unsafe API/lifetime audit.
- The CI matrix is intended to exercise Windows and macOS, not merely compile
  for them. Until the hosted jobs pass, platform runtime coverage remains
  unverified; native GUI/audio and installer acceptance still need real hosts.
