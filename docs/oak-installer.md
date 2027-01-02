# Oak-based Magnolia installer

The Oak installer is `installer/main.oak` with `lib/installer.oak`. An offline
installer contains one Magnolia runtime image, the Oak entrypoint and required
license notices—not a second copy of the runtime. Users **do not need Go, a
source checkout, a network connection, or administrator privileges** to run
an offline installer. This describes the current source, not older releases.

On Windows x64, run `Magnolia-Setup-Windows-x64.exe`. The Oak application uses
`GUI`, the Windows backend and the Windows folder picker. Choose a destination
and select Install. The controls show hover, pressed and focus states; use
Tab to move between Browse and Install, then Enter or Space to activate. Mouse
activation occurs on release over the same control. The display-only path is
changed with the folder picker. The main installer's controls use `ui-sdk`,
`ui-core`, and `gui-drawlist` for retained layout, hit testing, and rendering;
the animated background is composed beneath the UI overlay. The standalone
network bootstrapper uses a DrawList generated from the same Oak UI libraries
at build time; it retains a native Windows progress control because the runtime
is not yet available. The main installer installs `magnolia.exe` and
`magnolia-licenses.txt`. After installation, the Windows GUI asks whether to add the folder to your
**user** PATH. It does not change PATH unless you agree. Existing entries and
the Windows registry value type are preserved; case and slash differences
are checked to avoid adding the same entry again. Variable expansion, symlink
resolution, and equivalent short names are not used for this comparison. A
notification failure is reported separately. New applications may need to be
started before they see the updated PATH. The installer does not register an
uninstaller, create shortcuts, or install graphics/audio dependencies. To
uninstall, remove the installed files and any PATH entry you approved.

These PATH changes apply to installers built from the updated source. The
published daily-18 installer does **not** change PATH.

The offline Windows installer uses a GUI-subsystem executable, so Explorer
does not create a console window. The packer changes the runtime's PE subsystem
field from console to GUI for setup. The installer uses `editbinary` to restore
the console field, removes its own appended trailer, and verifies the original
runtime's SHA-256 before writing it. The installed bytes match the original
console build. Signed or checksummed PE inputs are refused because changing a
signed image invalidates its signature. The installer itself is unsigned. Its
GUI-subsystem executable may not behave like a console program from a shell;
use the installed Magnolia executable for command-line work.

The Windows GUI and folder picker require real Windows validation; building a
PE executable and executing a host-side packed test do **not** establish that
the GUI works on Windows. Installer files are unsigned. The installed program
and runtime dependencies are described in `platform-dependencies.md`.

For Linux and macOS, the same Oak setup entry currently offers a **terminal**
interface rather than a GUI:

```sh
chmod +x Magnolia-Setup-Linux-x64
./Magnolia-Setup-Linux-x64 --install-to "$HOME/.local/bin" --add-to-path
```

`--add-to-path` is optional. On Linux and macOS it maintains a marked block
in `~/.profile`, preserving other content and adding the directory only when
it is not already a complete PATH entry. The block updates when installing to
a different directory and safely quotes shell-special characters. It applies
to shells that read `~/.profile`; shells configured to skip it (including
some bash and zsh configurations) need manual setup. Existing shells are not
changed. Symlink and special-file profiles are refused. The profile update
checks for intervening edits but cannot eliminate races with concurrent
writers; do not edit it during installation. On Windows, an opted-in update
modifies only `HKEY_CURRENT_USER\Environment\Path` and preserves existing
entries. No compare-and-swap is available for the registry value, so do not
modify PATH in another application during installation. In all cases, an
install can succeed while the separate PATH update fails; the command reports this and exits with status 2.

`--install-to DIRECTORY` also works on Windows. No files are changed before
confirmation in the GUI or the explicit terminal command. If either Magnolia file exists, the GUI asks before replacement. The explicit
terminal form is `--install-to DIRECTORY --replace`; without `--replace` it
refuses conflicts. Existing regular files are moved into a uniquely named
`.magnolia-pack-*` backup directory inside the destination before installation.
The success dialog or command result reports that backup path. Symlinks,
directories, and special files at either destination name are refused.

On failure the installer attempts to restore moved files without overwriting
existing destination names. Restoration requires hard-link support; otherwise
the old files remain in the reported recovery folder. A partial new file or
new binary can remain in the destination; inspect it before retrying. The
installer reports the recovery folder if restoration is incomplete. Backups are retained; remove
them manually when no longer needed. This is not a transaction against
concurrent processes or a power failure. Do not run concurrent installers or
modify the destination while installation is in progress, and avoid
directories writable by other users.

The `editbinary` library checks that the payload has a matching executable
format and architecture; this is **not** signature or authenticity checking.
The offline packer's Windows subsystem patch is reversed before installation;
the recovered runtime must match its embedded build-time digest. This detects
corruption but the embedded digest does not authenticate the unsigned installer.
Existing files are replaced only with explicit consent as described above.

## Building packages

Build the target runtime from this exact tree, then pack the Oak source and
payload with the standard-library-only packaging helper. Example from Linux:

```sh
mkdir -p build
go build -o build/magnolia-host .
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o /tmp/magnolia.exe .
build/magnolia-host tools/package-oak-installer.oak windows-amd64 \
  /tmp/magnolia.exe build/Magnolia-Setup-Windows-x64.exe
```

Available targets are `windows-amd64`, `linux-amd64`, `linux-arm64`,
`darwin-amd64`, and `darwin-arm64`. Supply the corresponding runtime built
from the same tree. Linux GUI/native shared-library support depends on the
runtime's cgo build and host libraries. Cross-building and header inspection
are not a substitute for testing on the destination. The packaging helper
refuses to overwrite its output and checks the target binary header, but cannot
prove that the interpreter was built from the same tree or that it is trusted.
The input must be a clean runtime built from this source tree, not an existing
packed or self-updated executable. The packer cannot prove matching source
provenance. Packaging uses the existing bounded packed-source VFS for the small
entrypoint, notices and recovery metadata—not the runtime payload.

`--inspect-payload` performs a diagnostic format/architecture check;
`--check-gui` checks that GUI/Windows library entrypoints load without opening a
window. Neither test proves the GUI works on the target OS.

## Network bootstrapper

A smaller bootstrapper can be pinned to a published **clean Magnolia runtime**
built from the same source tree. It requires internet access. It streams that
runtime once into a private temporary directory, verifies its pinned byte count
and SHA-256, then runs the runtime's built-in `--installer` mode. That mode uses
the same Oak installer and installs a byte-for-byte copy of the downloaded
runtime. It does not download or launch a second packaged installer. Required
license notices are embedded in the runtime and installed alongside it.

The progress bar measures bytes downloaded, not installation; at 100% the
file is still verified before setup starts. On Windows the download screen now
uses the same light, animated background and a native progress control. Both
installers render their fragment shader in software; they do not require a GPU
or graphics driver. Hover transitions use the same reduced-motion preference.
The Windows download window does not yet offer cancellation; the network client
has a ten-minute timeout. Linux and macOS continue to use terminal progress.
The full runtime is downloaded,
and enough temporary disk space is needed. The bootstrapper itself must be
obtained through a trusted channel: pinning the runtime does not authenticate
the bootstrapper. The bootstrapper and runtime are not code-signed.

First build and publish the clean console runtime at a stable HTTPS URL. Then
build the bootstrapper from **the exact uploaded file**:

```sh
python3 tools/package-web-installer.py \
  --runtime Magnolia-Linux-x64 \
  --url https://example.com/releases/Magnolia-Linux-x64 \
  --target linux-amd64 --output Magnolia-Setup-Web-Linux-x64
```

Use `windows-amd64` and a clean Windows console-subsystem runtime for the
Windows GUI bootstrapper. The URL, SHA-256, and file size are compiled in;
updating the hosted file requires rebuilding and redistributing the
bootstrapper. HTTPS redirects are allowed only to HTTPS, and downloads are
capped at 128 MiB. Setup arguments such as `--install-to` and `--add-to-path`
are passed to the runtime's installer mode. Existing daily-19 and daily-20
assets retain their original architecture and are unchanged.

### Updating the network installer's UI

`lib/installer-web-ui.oak` builds the download screen with `installer-ui`,
`ui-sdk`, and `ui-core`. Because the bootstrapper must work before the Magnolia
runtime is downloaded, it embeds the generated, validated DrawList rather than
a second copy of the runtime. Its Windows host interprets the text operations
and maps the progress node to the native accessible progress control. The
background shader and contour animation remain host-rendered. Regenerate and
check the embedded layout after changing the UI:

```sh
go build -o magnolia .
./magnolia tools/installer/bootstrap-ui.oak > installer/bootstrap/installer-ui.json
go run ./test/go/runtime/cmd -run '^TestInstallerWebUILayoutGenerated$'
go run ./test/go/packages/cmd installer/bootstrap
```

The generated layout is checked against both Oak execution modes in CI. This
checks layout parity, not native screen-reader or DPI behavior.

## Animation profiling

`tools/installer/benchmark.oak` measures the software background shader,
contour geometry, and cached contour reuse separately. The retained installer
overlay can be measured with `tools/installer/benchmark-ui.oak`:

```sh
go build -o /tmp/magnolia .
/tmp/magnolia tools/installer/benchmark.oak
/tmp/magnolia tools/installer/benchmark-ui.oak
go test ./installer/bootstrap -run '^$' -bench BenchmarkBootstrapBackground -benchmem
```

These timings do not include native drawing or installer startup. The 36×20
fragment shader is scaled by GDI; contour strokes are rendered separately.
Matching reference frames test both the Oak and bootstrapper implementations.
Both implementations cache values needed across pixels within a frame.
The main installer reuses its contours when the animation time is unchanged and
its retained DrawList until the UI changes; the web bootstrapper reuses its
bitmap across repaints and its two contour pens within each paint.

The Windows installer targets a nominal frame interval of 50 ms
and reuses its bitmap on intervening repaint requests. The shader clock advances at
most once per 50 ms and does not catch up in a burst if rendering is slow, so
the achieved frame rate and animation speed may be lower on slower machines.
The main window uses a 36×20 software shader, waits for Windows input instead
of sleeping through it, and leaves a short dispatch window after slow frames.
The web bootstrapper handles painting in its actual window procedure and
coalesces animation ticks until the invalidated window has painted. This also
allows Windows to request a repaint synchronously during window operations.
Its default client area is 900×500 logical pixels when the work area permits,
with smaller sizes on constrained displays; the 720×400 scene is mapped to
a client-sized backbuffer. Both Windows screens query the system client-area animation
preference at startup and use a pre-warmed still field when animation is off.
The custom-drawn installer controls are keyboard operable but do not yet expose
native accessibility elements to screen readers; high-contrast support also
needs work. Native interactive testing across DPI settings, keyboard focus,
monitor arrangements, occlusion and resizing is still needed to assess
presentation.

A bytecode stack-underflow found during testing has been fixed in the compiler.
`magnolia -b tools/installer/bytecode-regression.oak` exercises the original
case; interpreter and bytecode executions should both print `[true, true]`.
Compiler regression tests also check nested assignments, destructuring, and
statement stack balance.

## Wine diagnostics (not native Windows validation)

On a Linux host with Go and Wine installed, `test/installer/wine.sh smoke`
cross-compiles Windows amd64 tests and exercises installer scene/layout,
renderer-selection policies, a GDI memory backbuffer, Windows user-path tests,
and bootstrapper offscreen paint/layout. `test/installer/wine.sh focused`
runs the same short main-installer and user-path test selection as the Windows
installer CI job. Both propagate test failures; focused mode deliberately does
not skip symlink failures. Override `GO`, `WINE`, `WINEPREFIX`, and `LC_ALL` as
needed. By default the script uses an isolated temporary Wine prefix and a
UTF-8 locale; an explicitly supplied prefix is retained. If reusing a prefix,
restart that prefix's Wine server after changing its locale, so it inherits the
new settings. An available display is still needed for tests that create real
windows.

The script probes symbolic-link behavior and warns if the Wine environment
cannot create and report a real symlink. In one headless Linux run with Wine
10.0 (Kron4ek amd64 build), the smoke set passed, including the Unicode nested
installation path and GDI memory readback. The broader focused set failed
`TestOakInstallerRefusesExistingSymlink`: a separate probe showed this Wine
build's `CreateSymbolicLinkW` reported success but was a stub and created no
link. `TestRealPathForWrite` likewise failed its symlink check under that Wine
build. These failures do not validate or invalidate symlink behavior on native
Windows. With a non-UTF-8 host locale, the Unicode-path test failed under Wine;
with `LC_ALL=C.UTF-8` it passed. The scene-drawing test passed ten consecutive
Wine runs (0.52–1.01 seconds each), but the native Windows CI job separately
hit its eight-minute timeout while that test was active. Wine did not reproduce
that timeout; the Windows job records active tests and retains timeout logs for
further diagnosis.

With no display, bootstrapper tests that create a visible window correctly
failed to create one. The offscreen paint tests passed. This exposed a test
cleanup issue: after consuming a startup error the test tried to receive it
again, adding a misleading five-second timeout per case. The cleanup now avoids
the second wait; the underlying window-creation failure is still reported.
This does not resolve the separate native Windows CI timeout or establish
interactive visuals, DPI, accessibility, GPU output, or macOS behavior.
