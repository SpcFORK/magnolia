#!/usr/bin/env bash
# Cross-compile Windows tests and run them with an existing Wine installation.
# This does not establish native Windows, interactive-window or GPU behavior.
set -eu

mode=${1:-smoke}
case "$mode" in smoke|focused) ;; *) echo "usage: $0 [smoke|focused]" >&2; exit 2;; esac
root=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
wine=${WINE:-wine}
go=${GO:-go}
wine=$(command -v "$wine") || { echo 'Wine is not available' >&2; exit 1; }
command -v "$go" >/dev/null || { echo 'Go is not available' >&2; exit 1; }
work=$(mktemp -d "${TMPDIR:-/tmp}/magnolia-wine.XXXXXXXX")
owned_prefix=0
if [ -z "${WINEPREFIX:-}" ]; then
  export WINEPREFIX="$work/prefix"
  owned_prefix=1
fi
cleanup() {
  if [ "$owned_prefix" = 1 ]; then
    server="$(dirname "$wine")/wineserver"
    if [ -x "$server" ]; then "$server" -k >/dev/null 2>&1 || :; fi
  fi
  rm -rf -- "$work"
}
trap cleanup EXIT
export WINEARCH=win64 WINEDEBUG=${WINEDEBUG:--all}
# Wine's Unix filename conversion needs a UTF-8 locale for Unicode paths.
export LC_ALL=${LC_ALL:-C.UTF-8} LANG=${LANG:-C.UTF-8}
cd "$root"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 "$go" test -c -o "$work/magnolia.test.exe" .
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 "$go" test -c -o "$work/userpath.test.exe" ./internal/userpath
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 "$go" test -c -o "$work/bootstrap.test.exe" ./installer/bootstrap

# Some Wine builds report successful CreateSymbolicLinkW without creating a
# link. Do not treat symlink-related failures there as native Windows evidence.
cat > "$work/symlink-probe.go" <<'GOEOF'
package main
import ("os"; "path/filepath")
func main() {
  dir, err := os.MkdirTemp("", "magnolia-wine-link-"); if err != nil { os.Exit(2) }; defer os.RemoveAll(dir)
  target := filepath.Join(dir, "target"); if os.WriteFile(target, []byte("x"), 0600) != nil { os.Exit(2) }
  link := filepath.Join(dir, "link"); if os.Symlink(target, link) != nil { os.Exit(2) }
  info, err := os.Lstat(link); if err != nil || info.Mode() & os.ModeSymlink == 0 { os.Exit(2) }
}
GOEOF
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 "$go" build -o "$work/symlink-probe.exe" "$work/symlink-probe.go"
if ! "$wine" "$work/symlink-probe.exe"; then
  echo 'WARNING: Wine cannot create and report a real symbolic link; symlink tests are not representative.' >&2
fi
status=0
run_tests() {
  label=$1; exe=$2; pattern=$3
  echo "=== $label ==="
  "$wine" "$exe" -test.v -test.short -test.timeout=180s -test.run "$pattern" || status=1
}
if [ "$mode" = smoke ]; then
  run_tests 'Installer scenes and renderer policies' "$work/magnolia.test.exe" '^(TestInstallerSceneDrawingAndButtonAlignment|TestInstallerLabelsAndHitTargets|TestOakInstallerNestedDirectoryAndError|TestGUIRenderer.*|TestGUIWin32BackbufferReadback)$'
  run_tests 'Windows user-path behavior' "$work/userpath.test.exe" '^TestInstallerUser'
  run_tests 'Bootstrapper offscreen paint and layout' "$work/bootstrap.test.exe" '^(TestNativeProgressPaintToMemory|TestNativeProgressAnimatedPixels|TestUILayout.*)$'
else
  run_tests 'Focused Windows installer tests' "$work/magnolia.test.exe" 'TestInstaller(Scene|Labels|Motion|Ambient|Folder|Path|Background|User|Self|Input|Interaction)|TestOakInstaller'
  run_tests 'Windows user-path behavior' "$work/userpath.test.exe" 'TestInstaller(Scene|Labels|Motion|Ambient|Folder|Path|Background|User|Self|Input|Interaction)|TestOakInstaller'
fi
exit "$status"
