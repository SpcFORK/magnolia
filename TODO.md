# Post-prerelease TODO

The `daily-14` prerelease is based on merge commit
`a3e7913bfdaa07a68881939311dc18fb1b942388`. Items remain open until their
acceptance criteria are demonstrated on the current revision. See
`docs/pre-merge-review.md` and the linked subsystem documents for context.

## Installer redesign and PATH

- [ ] Implement an explicitly approved, per-user PATH update on Windows and
  Linux, with safe, idempotent persistence, no system-wide changes and clear
  partial-failure reporting. Pure candidate planners have tests but do not yet
  modify the environment. Avoid overwriting profile files or registry values
  without preserving their contents and types.
- [ ] Complete and validate a distinct shader-based installer UI on Windows
  and Linux, including keyboard access, folder selection, headless fallback,
  long/Unicode paths, real native screenshots and reproducible native ablation.
  A shared Windows scene and offline visualization are started; Linux's current
  GUI event handling/folder picker and cgo packaging are not yet sufficient.
  See `docs/installer-redesign.md`.
- [ ] Publish a new prerelease from an identified tested commit after these
  installer changes are ready; do not silently replace `daily-14` assets.

## Release and security

- [x] **Publish the missing prerelease assets.** An Ubuntu Actions runner built
  the Windows x64 and Linux x64 installers from the exact release commit,
  smoke-tested the Linux package, and uploaded both installers and checksums.
  The release notes now describe the assets and the remaining Windows limits.
  The initial sandbox upload failed because its network cannot reach GitHub's
  asset upload host. Signing and native Windows validation remain open below.
- [ ] **Triage all 60 CodeQL findings.** The release-commit check reported
  22 marked critical and 38 high. Its annotations include 22 uncontrolled
  command-line, 36 uncontrolled-path and 2 polynomial-regex findings. Trace
  each source and sink, distinguish intentional trusted developer tooling
  from exposed inputs, fix exploitable cases, add regressions, and document
  defensible dispositions. Counts are scanner reports, not verified flaws.
  No finding should be dismissed merely because it is in a test or benchmark.
  **Started:** both polynomial-regex sites have follow-up fixes and regression
  tests; benchmark fixture metadata also has defense-in-depth validation.
  These need fresh CodeQL results and review. See
  `docs/codeql-prerelease-triage.md`; most findings remain untriaged.
- [ ] **Repair and re-run hosted CI.** The Ubuntu and Windows short-Go-test
  jobs failed on the release commit; macOS and the integration job were still
  pending at publication. Integration has since failed too. The follow-up
  CI reporter emitted actionable annotations: Ubuntu and Windows proxy tests
  used an invalid CONNECT stub; Windows codegen tests omitted the `.exe` suffix.
  Fixes are in progress; verify current-head results across all platforms and
  investigate the integration failure independently.
- [ ] **Audit unsafe-pointer APIs.** Review the `env.go` raw-memory and Unix
  JIT address conversions, bounds, lifetimes, W^X transitions and callers.
  Remove or explicitly justify `go vet` unsafeptr warnings; current CI
  excludes that analyzer and must not imply a complete vet pass.
- [ ] Establish a reproducible release pipeline with target-host checks,
  provenance, signing, verification and documented rollback. Publish only
  artifacts tested to the extent their labels claim.

## Installer and platforms

- [ ] Run the Oak Windows x64 graphical installer on real Windows: window,
  Unicode folder picker, install/cancel, existing files, access errors,
  uninstall, antivirus/signing and resulting CLI. Capture an automated smoke
  test where feasible and fix all failures before recommending it.
- [ ] Exercise Windows and macOS runtime, CLI, source and Oak installers on
  supported architectures; cross-compilation is not runtime coverage. Test
  graphics, audio, and native-library dependencies on real hosts.
- [ ] Provide native GUI flows for Linux and macOS, or document and validate
  a supported alternative. Current non-Windows Oak packages are terminal-only.
- [ ] Improve installer UX and lifecycle: safe upgrades/rollback, selectable
  PATH changes with consent, shortcuts/uninstaller if desired, accessible
  navigation, progress/error display, and no partial or accidental overwrite.
  Define requirements and test failure/concurrency cases before implementation.

## Experimental features and backend parity

- [ ] Audit macro hygiene, execution trust, import/bootstrap behavior and
  resource limits; document and test security boundaries and backend parity.
- [ ] Expand foreign-file coverage only where reliable decoders exist; test
  malformed/truncated data, bounded reads and custom-VFS allocation limits.
  PNG remains a limited indexed-color subset, not a full decoder.
- [ ] Continue backend differential testing for generated C/Go/JS, bytecode,
  Virtual and native paths, including malformed input, side-effect ordering,
  aliasing and source metadata. Resolve documented backend gaps rather than
  inferring broad support from a narrow fixture.
- [ ] Investigate the known Linux `--native` zero-result behavior and execute
  the generated Wasm/WAT paths on appropriate runtimes.
- [ ] Revisit generated-Go compile debt, reentrant/aliased append semantics,
  unsupported native FFI and remaining performance objectives in
  `docs/optimization-closeout.md` and `docs/go-codegen-stage-audit.md`.
- [ ] Continue measured parser/AST and library optimizations without changing
  APIs, AST shape, identity, metadata, macro behavior or backend semantics;
  update website material after verified changes.
