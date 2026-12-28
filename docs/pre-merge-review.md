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

## Generated-code correctness

Differential examples exposed missing output when generated Go chose a
lexically earlier dependency as the entry, dropped import initialization
side effects in both generated Go and C, cross-module collisions between
Go typed function companions, and rewriting of unrelated `specialize`
methods in both backends. `TestCodegenModuleSemantics` checks explicit outputs
against both Oak engines and generated Go; it also checks generated C when a
supported C compiler is available.

Both backends now retain registered modules and leave `specialize` dispatch
dynamic. Generated Go additionally disables name-keyed typed companions and
related global proofs for bundles containing multiple modules. These are
conservative fixes, not a general optimizer correctness proof. Retained
modules can increase generated code size and compilation costs. Restoring
these optimizations requires binding/receiver identity, correct entry
selection and side-effect-aware reachability proofs, with differential tests.
The generated-Go JIT bridge remains unavailable: dynamic `jit.specialize`
there is not a replacement for the removed build-time lowering. Other
backends' JIT capabilities also need separate verification.

The Windows generated-Go empty-output CI failures and the Windows installer
timeout have not been reproduced on a native Windows host in this review.
A Windows binary run under Wine is not a substitute for those CI results.
The portable GUI renderer parity/state tests and both complete Oak test runs
passed on Linux during this review (3,719 assertions and six skipped tests
per engine); two optional suites also lacked prerequisites. These results do not explain
or replace the failing hosted Windows and macOS jobs. The full Go suite also
has not been established as passing: an earlier run timed out, and an
installer race run hit a `checkptr` failure in `env.go`.
