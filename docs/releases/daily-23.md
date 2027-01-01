## Magnolia daily-23

Source commit: `__COMMIT__` on `arena/13fb0762-magnolia`.

### Highlights

- Generalized bounded parser scans, byte spans, ZIP directory lookup, and Virtual bytecode host-library resolution.
- Added `std.reduceUntil`, corrected `std.loop` final-iteration breaks, made `std.some` and `std.every` stop traversal when their result is known, and consolidated shared modules. The loop change and removed legacy module names are API changes.
- Export public runtime builtin names from bundled modules without the old std/math capture groups. Target capabilities still differ; C does not implement every host-only builtin, and generated bundles cannot discover dynamically named modules automatically.
- Updated VS Code and Vim highlighting. On Windows, `build.bat --install-highlighting` updates detected editor configurations.

### Downloads

Runtime executables are provided for Linux x64/arm64, Windows x64/arm64, macOS x64/arm64, and OpenBSD x64. Offline and web installers are provided for Linux x64/arm64, macOS x64/arm64, and Windows x64. Windows arm64 and OpenBSD have runtime binaries but no packaged installers. Web installers require internet and verify the pinned runtime length and SHA-256. `Magnolia-VSCode-source.zip`, combined notices, and `SHA256SUMS.txt` are included.

Linux example: `chmod +x Magnolia-Setup-Linux-x64 && ./Magnolia-Setup-Linux-x64 --install-to "$HOME/.local/bin"`. Add `--add-to-path` only if desired; replacement requires `--replace`.

### Verification and limitations

Full CI and CodeQL for this commit: **__CI_STATUS__**. The release packaging job exercises the Linux x64 offline installer in an isolated directory, compares the installed runtime byte-for-byte, and runs std/build/web-syntax tests in both native and bytecode interpreters. The builtin-module export fixture was tested on native, bytecode, JS, Go, and C; editor highlighting was tested with TextMate and Vim. Windows editor installation and installer checks run in CI.

Cross-compilation is not a target-OS runtime, GUI, audio, or installer test. The macOS native GUI is not implemented; platform libraries and audio support have additional requirements. The binaries are unsigned and unnotarized; checksums do not authenticate the publisher. All runtimes were built with CGO disabled, so Linux native shared-library resolution through cgo is unavailable. See `docs/platform-dependencies.md` and `docs/build.md`.
