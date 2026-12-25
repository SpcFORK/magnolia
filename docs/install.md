# Installing Magnolia from source

For the Oak-based Windows graphical installer and portable terminal packages,
see [Oak installer](oak-installer.md). The source installer below is a separate
Go-based fallback.

From a Magnolia source checkout, with Go 1.26 or newer already installed, run
on Linux, macOS, Windows, or another Go-supported host:

```sh
go run ./cmd/install
```

The installer builds the current checkout for the host, with module downloads
and toolchain downloads disabled, then installs the executable and
`magnolia-licenses.txt`. It does not download release binaries, elevate
privileges, install GUI libraries, or modify PATH. Linux builds use the local
Go/cgo configuration: a C compiler is needed for native dynamic-library/GUI
support; see [platform dependencies](platform-dependencies.md).

Default destinations:

- Unix/macOS: `~/.local/bin/magnolia`
- Windows: `%LOCALAPPDATA%\Magnolia\bin\magnolia.exe` (or
  `%USERPROFILE%\AppData\Local\Magnolia\bin` if `LOCALAPPDATA` is unset)

Add the destination directory to your user PATH yourself, then open a new
terminal and run `magnolia version`. On PowerShell, for the current session
only, for example:

```powershell
$env:Path += ";$env:LOCALAPPDATA\Magnolia\bin"
magnolia version
```

Customize the location or update an existing install explicitly:

```sh
go run ./cmd/install -bin-dir /path/to/bin
go run ./cmd/install -bin-dir /path/to/bin -force
```

The paths can contain spaces. The installer refuses to replace existing files
unless `-force` is given and refuses to replace symlinks or directories even
with `-force`. It stages the binary and notices before replacement. If a
rollback cannot restore an old file, it reports the staging path and retains
its backups. Do not run multiple installers against the same directory at once.
`-source` selects a different checkout, and `go run ./cmd/install -h` lists
options. `make install` is a convenience wrapper; pass options with, for
example, `make install INSTALL_FLAGS='-bin-dir /path/to/bin'`.

To uninstall, remove the installed `magnolia` (or `magnolia.exe`) and
`magnolia-licenses.txt` from that directory and remove any PATH entry you added.
The installer does not manage Vim syntax files or the legacy packaging script.
