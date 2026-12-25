package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const installerPE = `
e := import('editbinary')
s := import('installer')
pad := fn(n) e.repeat(char(0), n)
pe := 'MZ' + pad(58) + bits([64, 0, 0, 0]) + 'PE' + pad(2) + bits([100, 134]) + pad(16) + bits([2, 0])
dll := e.patch(pe, 86, bits([2, 32]))
arm := e.patch(pe, 68, bits([100, 170]))
`

func evalInstaller(t *testing.T, source string, bytecode bool) Value {
	t.Helper()
	ctx := NewContext(t.TempDir())
	defer ctx.Wait()
	ctx.LoadBuiltins()
	var got Value
	var err error
	if bytecode {
		got, err = ctx.EvalBytecode(strings.NewReader(source))
	} else {
		got, err = ctx.Eval(strings.NewReader(source))
	}
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func oakQuote(s string) string {
	return "'" + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), "'", `\'`) + "'"
}

func TestOakInstallerPEInspection(t *testing.T) {
	src := installerPE + `
[ e.detect(pe).format, e.detect(pe).machine, e.detect('MZ').format,
  e.detect('MZ' + pad(80)).format, e.detect(dll).format, e.detect(arm).machine,
  s.inspect(dll, 'windows', 'amd64').type, s.inspect(pe, 'windows', 'amd64').type,
  s.inspect(pe, 'windows', 'arm64').type, s.inspect(pe, 'linux', 'amd64').type,
  s.defaultDirectory('windows', { LOCALAPPDATA: 'C:/Users/me/AppData/Local' }) ]`
	for _, bc := range []bool{false, true} {
		got := evalInstaller(t, src, bc).String()
		want := "['PE EXE', 'x86-64', 'unknown', 'unknown', 'PE DLL', 'arm64', :error, :ok, :error, :error, 'C:/Users/me/AppData/Local/Magnolia/bin']"
		if got != want {
			t.Fatalf("bytecode=%v: got %s, want %s", bc, got, want)
		}
	}
}

func TestOakInstallerNoOverwriteAndRollback(t *testing.T) {
	for _, bc := range []bool{false, true} {
		dir := t.TempDir()
		first := filepath.ToSlash(filepath.Join(dir, "fresh"))
		rollback := filepath.ToSlash(filepath.Join(dir, "rollback"))
		if err := os.Mkdir(rollback, 0755); err != nil {
			t.Fatal(err)
		}
		notice := filepath.Join(rollback, "magnolia-licenses.txt")
		if err := os.WriteFile(notice, []byte("keep me"), 0644); err != nil {
			t.Fatal(err)
		}
		src := installerPE + fmt.Sprintf(`
a := s.install(pe, 'license', %s, 'windows', 'amd64')
b := s.install(pe, 'new license', %s, 'windows', 'amd64')
c := s.install(pe, 'license', %s, 'windows', 'amd64')
[a.type, b.type, c.type]`, oakQuote(first), oakQuote(first), oakQuote(rollback))
		got := evalInstaller(t, src, bc).String()
		if got != "[:ok, :error, :error]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
		if data, err := os.ReadFile(filepath.Join(first, "magnolia-licenses.txt")); err != nil || string(data) != "license" {
			t.Fatalf("license overwritten: %q %v", data, err)
		}
		if data, err := os.ReadFile(notice); err != nil || string(data) != "keep me" {
			t.Fatalf("existing notice overwritten: %q %v", data, err)
		}
		if _, err := os.Stat(filepath.Join(rollback, "magnolia.exe")); !os.IsNotExist(err) {
			t.Fatalf("binary was not rolled back: %v", err)
		}
	}
}

func TestOakInstallerRefusesExistingSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "original")
	if err := os.WriteFile(target, []byte("untouched"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "magnolia.exe")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	src := installerPE + fmt.Sprintf(`s.install(pe, 'license', %s, 'windows', 'amd64').type`, oakQuote(filepath.ToSlash(dir)))
	if got := evalInstaller(t, src, false).String(); got != ":error" {
		t.Fatalf("got %s", got)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "untouched" {
		t.Fatalf("target modified: %q %v", data, err)
	}
}

func TestInstallerFolderUTF16(t *testing.T) {
	const source = `
common := import('gui-common')
b := utf16('C:/Users/Élodie/東京/😀')
common._readUtf16Str(int(addr(b))) = 'C:/Users/Élodie/東京/😀'
`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, source, bc); !got.Eq(BoolValue(true)) {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestInstallerPathPlanning(t *testing.T) {
	const script = `
p := import('installer-path')
[
 p.posixBlock('/tmp/a\'b $(touch nope)').type,
 p.posixBlock('relative').type,
 p.posixBlock('/bad:path').type,
 p.posixBlock('/bad\npath').type,
 p.windowsValue('C:\\Tools;C:\\Other', 'c:/tools/').changed,
 p.windowsValue('C:\\Tools', 'D:\\Apps').value,
 p.windowsValue('', 'relative').type,
 p.windowsValue('', 'C:\\Bad;Inject').type,
 p.windowsValue('', 'C:\\%USERPROFILE%').type
]`
	for _, bc := range []bool{false, true} {
		got := evalInstaller(t, script, bc).String()
		want := "[:ok, :error, :error, :error, false, 'C:\\Tools;D:\\Apps', :error, :error, :error]"
		if got != want {
			t.Fatalf("bytecode=%v: got %s, want %s", bc, got, want)
		}
	}
}

func TestInstallerPathShellQuoting(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("MSYS sh rewrites PATH; POSIX shell quoting is tested on Unix")
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("POSIX shell not available")
	}
	dir := "/tmp/a'b $(touch injected)"
	source := "import('installer-path').posixBlock(" + oakQuote(dir) + ").value"
	for _, bc := range []bool{false, true} {
		v := evalInstaller(t, source, bc)
		block, ok := v.(*StringValue)
		if !ok {
			t.Fatalf("not a string: %v", v)
		}
		cmd := exec.Command(sh, "-c", block.stringContent()+"\nprintf '%s' \"$PATH\"")
		cmd.Dir = t.TempDir()
		cmd.Env = []string{"PATH=/usr/bin"}
		out, err := cmd.Output()
		if err != nil || string(out) != "/usr/bin:"+dir {
			t.Fatalf("bytecode=%v: %q %v", bc, out, err)
		}
		if _, err := os.Stat(filepath.Join(cmd.Dir, "injected")); !os.IsNotExist(err) {
			t.Fatal("shell syntax was executed")
		}
	}
}

func TestInstallerSceneAblation(t *testing.T) {
	const src = `
v := import('installer-view')
flat := v.scene('/tmp/bin', 'Ready.', false)
shaded := v.scene('/tmp/bin', 'Ready.', true)
[v.WIDTH, v.HEIGHT, len(flat), len(shaded), flat.0.shape, shaded.0.shape]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[860, 500, 17, 26, :rect, :rect]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestInstallerMotionLoopsAndAblates(t *testing.T) {
	const src = `
v := import('installer-view')
s := import('std')
a := v.sceneAt('/tmp/bin', 'Ready.', true, 0.0)
b := v.sceneAt('/tmp/bin', 'Ready.', true, 3.0)
c := v.sceneAt('/tmp/bin', 'Ready.', true, 12.0)
f0 := v.sceneAt('/tmp/bin', 'Ready.', false, 0.0)
f1 := v.sceneAt('/tmp/bin', 'Ready.', false, 3.0)
loop := s.every(s.range(9), fn(i) s.every(s.range(50), fn(j) a.(i + 1).points.(j).y = c.(i + 1).points.(j).y))
[a.1.points.10.y != b.1.points.10.y, loop, len(f0) = len(f1) & f0.1.x = f1.1.x & f0.1.color = f1.1.color]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestOakInstallerNestedDirectoryAndError(t *testing.T) {
	for _, bc := range []bool{false, true} {
		root := t.TempDir()
		dest := filepath.Join(root, "spaces and 東京", "missing", "bin")
		block := filepath.Join(root, "not-a-directory")
		if err := os.WriteFile(block, []byte("keep"), 0644); err != nil {
			t.Fatal(err)
		}
		bad := filepath.Join(block, "bin")
		src := installerPE + fmt.Sprintf(`
result := s.install(pe, 'license', %s, 'windows', 'amd64')
failure := s.install(pe, 'license', %s, 'windows', 'amd64')
[result.type, failure.type, failure.error]`, oakQuote(filepath.ToSlash(dest)), oakQuote(filepath.ToSlash(bad)))
		got := evalInstaller(t, src, bc).String()
		if !strings.Contains(got, "[:ok, :error,") || !strings.Contains(got, "Cannot create directory:") || !strings.Contains(got, "not-a-directory") {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
		if _, err := os.Stat(filepath.Join(dest, "magnolia.exe")); err != nil {
			t.Fatal(err)
		}
	}
}

func TestInstallerLabelsAndHitTargets(t *testing.T) {
	const src = `
v := import('installer-view')
[
 v.tailLabel('abcdefghijklmnopqrstuvwxyz0123456789abcdefghij', 14),
 v.headLabel('abcdefghijklmnopqrstuvwxyz', 10),
 v.tailLabel('01234567890123456789東京abcdefghijk', 16),
 v.tailLabel('01234567890123456789東京abcdefghijk', 17),
 v.BROWSE_X, v.BROWSE_Y, v.BROWSE_W, v.BROWSE_H,
 v.INSTALL_X, v.INSTALL_Y, v.INSTALL_W, v.INSTALL_H
]`
	for _, bc := range []bool{false, true} {
		got := evalInstaller(t, src, bc).String()
		want := "['...9abcdefghij', 'abcdefg...', '...abcdefghijk', '...京abcdefghijk', 304, 258, 92, 42, 48, 352, 348, 52]"
		if got != want {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestInstallerSceneDrawingAndButtonAlignment(t *testing.T) {
	const src = `
v := import('installer-view')
s := import('std')
state := { drawn: 0, fonts: 0 }
fake := {
 setFont: fn(w, spec) state.fonts <- state.fonts + 1
 draw: fn(w, op) state.drawn <- state.drawn + 1
}
ops := v.scene('C:/Magnolia', 'Ready.', true)
browse := ops |> s.some(fn(op) op.shape = :roundedRect & op.x = v.BROWSE_X & op.y = v.BROWSE_Y & op.width = v.BROWSE_W & op.height = v.BROWSE_H)
install := ops |> s.some(fn(op) op.shape = :roundedRect & op.x = v.INSTALL_X & op.y = v.INSTALL_Y & op.width = v.INSTALL_W & op.height = v.INSTALL_H)
v.draw(fake, {}, 'C:/Magnolia', 'Ready.', true)
[browse, install, state.drawn = len(ops), state.fonts > 0, v.BROWSE_X + v.BROWSE_W <= v.WIDTH, v.INSTALL_Y + v.INSTALL_H <= v.HEIGHT]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}
