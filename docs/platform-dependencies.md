# Platform and GUI dependency review

Magnolia's Go module has no external module requirements. The code in
[`internal/`](../internal/README.md) includes maintained local copies of
third-party code; it is not a claim that the source is entirely first-party.
Offline builds require a locally installed Go 1.26+ toolchain. Go's standard
library, the OS, and, when enabled, the C toolchain are still dependencies.

## Windows

The native runtime resolves requested procedures with the Go standard library's
`syscall` Windows DLL loader. GUI modules use Win32 system libraries; optional
OpenGL, DirectDraw, Direct3D and Vulkan paths depend on the respective system
DLLs, graphics drivers and supported hardware. Some paths are staged or fall
back rather than presenting through the selected API; see
[gui-native-win.md](gui-native-win.md). Only load trusted DLLs: native calls
are unsafe and the loader is not an isolation boundary.

Native sound uses a separately supplied trusted, architecture-matched
`SDL2.dll`; see [gui-audio.md](gui-audio.md). The installer does not fetch,
bundle, or modify any of these libraries or drivers. Windows cross-compilation
is not a Windows GUI, audio or installer runtime test; test on the target OS.
The older `build.bat` is a separate packaging workflow and requires an
independently installed `rsrc` tool to embed icons; it no longer installs that
tool automatically. It is not needed by the source installer.

## Linux, macOS and web

The Linux native X11 backend requires a working X server/display and libX11;
`sysproc` dynamically loads native libraries only in cgo-enabled Linux builds.
That build needs a C compiler and the platform's C/dynamic-loader development
files. A CGO-disabled build can execute the interpreter but lacks this native
shared-library resolution path. Native Linux sound additionally needs
`libSDL2-2.0.so.0` and a working audio device/driver. See
[gui-native-linux.md](gui-native-linux.md) and [gui-audio.md](gui-audio.md).

The Go executable can be built for macOS, but the native GUI backend is not a
macOS desktop implementation. Web/JS rendering requires the browser and a host
bridge that consumes drawing commands; web sound depends on browser Web Audio.
Neither cross-compilation nor headless unit tests proves a graphics or audio
device works. OS/architecture support also depends on the selected build and
runtime features; see [gui.md](gui.md) and [sys.md](sys.md).

## Verification in this change

The installer was run from source on Linux, including an explicit replacement;
the installed binary and an interactive terminal smoke test were exercised.
Windows amd64/arm64, macOS amd64/arm64, Linux amd64/arm64 and OpenBSD amd64
were cross-compiled with cgo disabled. Windows test binaries were compiled,
not run. The Linux-hosted Oak Windows/GUI tests do not exercise an actual
Windows desktop or device. A pre-existing `smtp`/`email-smtp` import cycle was
also removed because it prevented the REPL's standard-library preload from
finishing; both import paths remain available.
