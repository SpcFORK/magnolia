# Oak-based Magnolia installer

The Oak installer is `installer/main.oak` with `lib/installer.oak`. A packed
installer contains the Magnolia runtime, the Oak entrypoint, the executable to
install, and third-party license notices. Users **do not need Go, a source
checkout, a network connection, or administrator privileges** to run it.

On Windows x64, run `Magnolia-Setup-Windows-x64.exe`. The Oak application uses
`GUI`, the Windows backend and the Windows folder picker. Choose a destination
and select Install. It installs `magnolia.exe` and `magnolia-licenses.txt`.
After installation, the Windows GUI asks whether to add the folder to your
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

The Windows installer uses a GUI-subsystem launcher, so Explorer does not
create a console window. It embeds a separate console-subsystem Magnolia
runtime for installation; neither executable is modified by the packer.
The GUI-subsystem launcher may not behave like a console program when launched
from a shell, so use the installed Magnolia executable for command-line work.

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
No executable bytes are patched. Existing files are replaced only with
explicit consent as described above.

## Building packages

Build the target runtime from this exact tree, then pack the Oak source and
payload with the standard-library-only packaging helper. Example from Linux:

```sh
mkdir -p build
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o /tmp/magnolia.exe .
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags=-H=windowsgui -o /tmp/magnolia-gui.exe .
python3 tools/package-oak-installer.py --target windows-amd64 \
  --interp /tmp/magnolia.exe --launcher /tmp/magnolia-gui.exe \
  --output build/Magnolia-Setup-Windows-x64.exe
```

Available targets are `windows-amd64`, `linux-amd64`, `linux-arm64`,
`darwin-amd64`, and `darwin-arm64`. Supply the corresponding runtime built
from the same tree. Linux GUI/native shared-library support depends on the
runtime's cgo build and host libraries. Cross-building and header inspection
are not a substitute for testing on the destination. The packaging helper
refuses to overwrite its output and checks the target binary header, but cannot
prove that the interpreter was built from the same tree or that it is trusted.
The Windows GUI launcher and console runtime must come from the same source
tree. The packer checks their PE subsystem types, but cannot verify matching
source provenance. Other targets use their runtime as both launcher and
payload. Packaging uses the existing bounded packed-source VFS.

`--inspect-payload` performs a diagnostic format/architecture check;
`--check-gui` checks that GUI/Windows library entrypoints load without opening a
window. Neither test proves the GUI works on the target OS.

## Network bootstrapper

A separate, smaller bootstrapper can be built for a particular published
installer. It requires internet access. It downloads the complete animated
installer to a private temporary directory, checking its embedded byte count
and SHA-256 before execution, and removes the temporary files after it exits.
The progress bar shows downloaded bytes against the pinned download size; at
100% the bootstrapper still verifies the file before launching the installer.
The bar does not measure installation progress. The full installer still
downloads in its entirety; it is not executed directly
from the network, and enough temporary disk space is needed. The bootstrapper
itself must be obtained through a trusted channel; pinning the download does
not authenticate the bootstrapper. Neither program is code-signed.

First build and publish the full installer at a stable HTTPS URL. Then build
the bootstrapper from **the exact uploaded file**:

```sh
python3 tools/package-web-installer.py \
  --installer Magnolia-Setup-Linux-x64 \
  --url https://example.com/releases/Magnolia-Setup-Linux-x64 \
  --target linux-amd64 --output Magnolia-Setup-Web-Linux-x64
```

Use `windows-amd64` and a Windows installer for the Windows GUI bootstrapper.
The URL, SHA-256, and file size are compiled in; updating the hosted file
requires rebuilding and redistributing the bootstrapper. HTTPS redirects are
allowed only to HTTPS, and downloads are capped at 128 MiB. Command-line
arguments are passed to the downloaded installer. The bootstrapper does not
independently change PATH: the selected full installer determines that
behavior. Published daily-18 remains offline and does not modify PATH.
