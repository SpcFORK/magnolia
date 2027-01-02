# Internal Go code and provenance

The Magnolia Go module has no external module requirements. `go build` and
`go test` do not need a module proxy once Go 1.26 is installed. This does not
mean the repository contains no third-party code or has no host dependencies:

- `readline/` is derived from github.com/chzyer/readline v1.5.1 (MIT).
  `readline/unix/` contains the AIX and Solaris/illumos source files needed by
  readline from golang.org/x/sys v0.6.0 (BSD-3-Clause). Shared files in that
  subset have build constraints narrowed to those platforms. Two unused-outside-
  package methods were made unexported to avoid misleading standard-interface
  method signatures flagged by go vet.
- `websocket/` is derived from github.com/gorilla/websocket v1.5.3
  (BSD-2-Clause), including its bundled Go proxy code. Its upstream tests are
  included; the prepared-frame test compares decoded frames instead of relying
  on `math/rand.Seed`, which recent Go versions ignore by default.
- Windows dynamic symbol resolution uses the standard library `syscall`
  package rather than x/sys/windows.
- `flash-player-java/` contains the original supplied Flash class files and
  project extensions, tests and a size/hash manifest. The original class-file
  license and redistribution terms have not been established in this checkout;
  the manifest is an integrity check, not proof of provenance or permission.

The Go dependencies retain their licenses and applicable Go Authors license; the
installer places a combined copy next to the executable. Local copies must be
reviewed and maintained when upstream fixes are released. They are not updated
automatically. See [the platform dependency review](../docs/platform-dependencies.md)
for native GUI, audio and build-tool requirements that are not Go modules.

## Magnolia-owned internal packages

- `nativecall/` owns platform-specific shared-library lookup and native-call
  trampolines. The root runtime keeps a thin bridge for its Oak builtins.
- `userpath/` owns the opt-in installer PATH updates and their platform tests.
- `allocprof/` owns the optional process-exit allocation instrumentation.
- `wasm/` implements the native WebAssembly engine.

The root Go files remain one `main` package because they share interpreter
internals and embed root-relative `lib`, `cmd`, installer and license assets.
Run `go test ./...` to include the internal packages; root-only `go test .`
does not run their tests.
