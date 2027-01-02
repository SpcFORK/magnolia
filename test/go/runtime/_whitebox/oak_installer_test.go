package runtime

import (
	"encoding/json"
	"fmt"
	"hash/crc32"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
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
		if got != "[:ok, :conflict, :conflict]" {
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

func TestOakInstallerReplaceWithBackup(t *testing.T) {
	for _, bc := range []bool{false, true} {
		dir := t.TempDir()
		binary := filepath.Join(dir, "magnolia.exe")
		notice := filepath.Join(dir, "magnolia-licenses.txt")
		if err := os.WriteFile(binary, []byte("old binary"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(notice, []byte("old notices"), 0644); err != nil {
			t.Fatal(err)
		}
		source := installerPE + fmt.Sprintf(`
a := s.install(pe, 'new notices', %s, 'windows', 'amd64')
b := s.install(pe, 'new notices', %s, 'windows', 'amd64', true)
[a.type, b.type, b.backup]`, oakQuote(filepath.ToSlash(dir)), oakQuote(filepath.ToSlash(dir)))
		got := evalInstaller(t, source, bc)
		values, ok := got.(*ListValue)
		if !ok || len(*values) != 3 || (*values)[0].String() != ":conflict" || (*values)[1].String() != ":ok" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
		backup, ok := (*values)[2].(*StringValue)
		if !ok {
			t.Fatalf("missing backup: %s", got)
		}
		for name, want := range map[string]string{"old-binary": "old binary", "old-license": "old notices"} {
			b, err := os.ReadFile(filepath.Join(backup.stringContent(), name))
			if err != nil || string(b) != want {
				t.Fatalf("backup %s: %q %v", name, b, err)
			}
		}
		if b, err := os.ReadFile(notice); err != nil || string(b) != "new notices" {
			t.Fatalf("new notices: %q %v", b, err)
		}
		if b, err := os.ReadFile(binary); err != nil || !strings.HasPrefix(string(b), "MZ") {
			t.Fatalf("new binary: %v", err)
		}
	}
}

func TestOakInstallerReplaceRollback(t *testing.T) {
	for _, bc := range []bool{false, true} {
		dir := t.TempDir()
		binary := filepath.Join(dir, "magnolia.exe")
		if err := os.WriteFile(binary, []byte("old data"), 0755); err != nil {
			t.Fatal(err)
		}
		// Simulate the license disappearing after preflight: moving its backup
		// fails after the executable has moved. The old executable must return.
		src := fmt.Sprintf(`
s := import('installer')
r := s.replaceFiles(%s, %s, 'new', 'notices', {}, { type: :file }, { type: :file }, %s)
[r.type, r.error]`, oakQuote(filepath.ToSlash(binary)), oakQuote(filepath.ToSlash(filepath.Join(dir, "missing-license"))), oakQuote(filepath.ToSlash(dir)))
		got := evalInstaller(t, src, bc).String()
		if !strings.Contains(got, ":error") || !strings.Contains(got, "Available backups restored") {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
		data, err := os.ReadFile(binary)
		if err != nil || string(data) != "old data" {
			t.Fatalf("old binary lost: %q %v", data, err)
		}
	}
}

func TestOakInstallerRecoveryDoesNotClobberNewFile(t *testing.T) {
	for _, bc := range []bool{false, true} {
		dir := t.TempDir()
		target := filepath.Join(dir, "magnolia.exe")
		stage := filepath.Join(dir, "backup")
		if err := os.Mkdir(stage, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte("new occupant"), 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(stage, "old-binary"), []byte("backup"), 0644); err != nil {
			t.Fatal(err)
		}
		src := fmt.Sprintf(`s := import('installer')
s.replacementFailed('failure', %s, %s, %s).error`, oakQuote(filepath.ToSlash(stage)), oakQuote(filepath.ToSlash(target)), oakQuote(filepath.ToSlash(filepath.Join(dir, "missing"))))
		if got := evalInstaller(t, src, bc).String(); !strings.Contains(got, "Recovery folder") {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
		for path, want := range map[string]string{target: "new occupant", filepath.Join(stage, "old-binary"): "backup"} {
			data, err := os.ReadFile(path)
			if err != nil || string(data) != want {
				t.Fatalf("data lost: %s %q %v", path, data, err)
			}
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
	src := installerPE + fmt.Sprintf(`s.install(pe, 'license', %s, 'windows', 'amd64', true).type`, oakQuote(filepath.ToSlash(dir)))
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
[v.WIDTH, v.HEIGHT, len(flat) >= 11, len(shaded) > len(flat), flat.0.shape, shaded.0.shape]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[720, 400, true, true, :rect, :rect]" {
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
		want := "['...9abcdefghij', 'abcdefg...', '...abcdefghijk', '...京abcdefghijk', 368, 155, 104, 52, 48, 252, 166, 48]"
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
 fillRect: fn(w, x, y, width, height, color, border, exact) state.drawn <- state.drawn + 1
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

// Simulate a late-appearing license: the new binary must not be removed and
// the previous binary must remain available in the backup directory.
func TestOakInstallerLateConflictPreservesFiles(t *testing.T) {
	for _, bc := range []bool{false, true} {
		dir := t.TempDir()
		binary := filepath.Join(dir, "magnolia.exe")
		license := filepath.Join(dir, "magnolia-licenses.txt")
		if err := os.WriteFile(binary, []byte("old binary"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(license, []byte("late occupant"), 0644); err != nil {
			t.Fatal(err)
		}
		src := fmt.Sprintf(`
s := import('installer')
r := s.replaceFiles(%s, %s, 'new binary', 'new notice', {}, { type: :file }, { type: :missing }, %s)
[r.type, r.error]`, oakQuote(filepath.ToSlash(binary)), oakQuote(filepath.ToSlash(license)), oakQuote(filepath.ToSlash(dir)))
		if got := evalInstaller(t, src, bc).String(); !strings.Contains(got, "Recovery folder") {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
		for path, want := range map[string]string{binary: "new binary", license: "late occupant"} {
			if b, err := os.ReadFile(path); err != nil || string(b) != want {
				t.Fatalf("%s: %q %v", path, b, err)
			}
		}
		backups, err := filepath.Glob(filepath.Join(dir, ".magnolia-pack-*", "old-binary"))
		if err != nil || len(backups) != 1 {
			t.Fatalf("missing backup: %v %v", backups, err)
		}
		if b, err := os.ReadFile(backups[0]); err != nil || string(b) != "old binary" {
			t.Fatalf("backup: %q %v", b, err)
		}
	}
}

func TestInstallerBackgroundCoversCanvas(t *testing.T) {
	const src = `
v := import('installer-view')
s := import('std')
a := v.createAnimation()
v.advanceAnimation(a)
ops := v.sceneFrame('folder', 'ready', a)
[ v.FIELD_WIDTH * v.FIELD_SCALE = v.WIDTH, v.FIELD_HEIGHT * v.FIELD_SCALE = v.HEIGHT,
 ops.0.shape = :rect, ops.0.x = 0, ops.0.y = 0, ops.0.width = v.WIDTH, ops.0.height = v.HEIGHT,
 v.backgroundColor(a, 0, 0) = v.BG,
 s.some(ops, fn(op) op.shape = :polyline), ops.(len(ops) - 1).shape = :text ]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestInstallerBackgroundBitmapBytes(t *testing.T) {
	const src = `
v := import('installer-view')
w := import('installer-win-background')
a := v.createAnimation()
b := bits(v.backgroundBytes(a))
n := len(b)
[ n = v.FIELD_WIDTH * v.FIELD_HEIGHT * 4, b.0 = 253, b.1 = 250, b.2 = 248, b.3 = 0,
 b.(n - 4) >= 242, b.(n - 3) >= 218, b.(n - 2) >= 224, b.(n - 1) = 0,
 w.draw(0, v.FIELD_WIDTH, v.FIELD_HEIGHT, v.WIDTH, v.HEIGHT, bits(b)) = false ]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestInstallerAmbientDeterminismAndFeedback(t *testing.T) {
	const src = `
f := import('ambient-flow')
s := import('std')
near := fn(a, b) a > b - 0.000001 & a < b + 0.000001
a := f.create(24, 18, 123)
b := f.create(24, 18, 123)
s.range(12) |> s.each(fn(_) { f.step(a, 0.1), f.render(a, 0.1), f.step(b, 0.1), f.render(b, 0.1) })
same := s.every(s.range(24 * 18), fn(i) f.pixel(a, i % 24, int(i / 24)) = f.pixel(b, i % 24, int(i / 24)))
bright := s.some(s.range(24 * 18), fn(i) f.pixel(a, i % 24, int(i / 24)) != 0)
count := len(a.particles)
a.particles <- []
a.pixels.0.r <- 1.0
f.render(a, 0.1)
[ same, bright, count = 144, near(a.pixels.0.r, 0.895), f.pixel(a, -1, 0) = 0, a.frame = 12 ]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestInstallerAmbientParticleLifetime(t *testing.T) {
	const src = `
f := import('ambient-flow')
s := import('std')
a := f.create(8, 8, 123)
s.range(50) |> s.each(fn(_) f.step(a, 0.1))
[ len(a.particles) <= 384, len(a.particles) > 0, s.every(a.particles, fn(p) p.age < p.life), a.frame = 50 ]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestInstallerSelfPayloadRestoration(t *testing.T) {
	const source = `
s := import('installer')
e := import('editbinary')
pad := fn(n) e.repeat(char(0), n)
pe := 'MZ' + pad(58) + bits([64, 0, 0, 0]) + 'PE' + pad(90) + bits([2, 0]) + pad(20)
original := e.patch(pe, 156, bits([3, 0]))
hash := ___runtime_installer_sha256(original)
[
 s.restoreSelfPayload({ type: :ok, value: pe, restoreOffset: 156, sha256: hash }, 'windows') = original,
 s.restoreSelfPayload({ type: :ok, value: pe, restoreOffset: 155, sha256: hash }, 'windows') = ?,
 s.restoreSelfPayload({ type: :ok, value: pe, restoreOffset: 156, sha256: 'bad' }, 'windows') = ?,
 s.restoreSelfPayload({ type: :ok, value: 'short', restoreOffset: 156, sha256: hash }, 'windows') = ?,
 s.restoreSelfPayload({ type: :ok, value: original, restoreOffset: -1, sha256: hash }, 'linux') = original,
 s.restoreSelfPayload({ type: :ok, value: original + 'bad', restoreOffset: -1, sha256: hash }, 'linux') = ?
]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, source, bc).String(); got != "[true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestInstallerBackgroundEncodingMatchesScene(t *testing.T) {
	const src = `
v := import('installer-view')
s := import('std')
sh := import('gui-shader')
a := v.createAnimation()
s.range(7) |> s.each(fn(_) v.advanceAnimation(a))
b := bits(v.backgroundBytes(a))
ok := s.every(s.range(v.FIELD_WIDTH * v.FIELD_HEIGHT), fn(i) {
 color := v.backgroundColor(a, i % v.FIELD_WIDTH, int(i / v.FIELD_WIDTH))
 b.(i * 4) = sh.colorB(color) & b.(i * 4 + 1) = sh.colorG(color) &
 b.(i * 4 + 2) = sh.colorR(color) & b.(i * 4 + 3) = 0
})
[ok, len(b) = v.FIELD_WIDTH * v.FIELD_HEIGHT * 4]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestInstallerInitialClientSize(t *testing.T) {
	const src = `
v := import('installer-view')
a := v.initialClientSize(1920, 1080)
b := v.initialClientSize(800, 600)
c := v.initialClientSize(600, 400)
[a.width = 900, a.height = 500, b.width = 720, b.height = 400,
 c.width <= 520, c.height <= 320, c.width > 0, c.height > 0]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestInstallerAnimationCadence(t *testing.T) {
	const src = `
v := import('installer-view')
[ v.animationDue(0, false, 0), !v.animationDue(100, true, 100),
 !v.animationDue(100, true, 50000099), v.animationDue(100, true, 50000100),
 v.animationDue(100, true, 900000000), !v.animationDue(100, true, 99) ]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

// Compare every framebuffer channel against the original render equations,
// including edge clipping and saturation, in both execution modes.
func TestInstallerAmbientRenderMatchesReference(t *testing.T) {
	const src = `
f := import('ambient-flow')
s := import('std')
fn refLight(a, x, y, p, w) if x >= 0 & y >= 0 & x < a.width & y < a.height -> {
 c := a.pixels.(y * a.width + x)
 c.r <- f.clamp(c.r + p.r * w, 0.0, 1.0)
 c.g <- f.clamp(c.g + p.g * w, 0.0, 1.0)
 c.b <- f.clamp(c.b + p.b * w, 0.0, 1.0)
}
fn refSplat(a, x, y, p, opacity) if x >= 0.0 & y >= 0.0 & x < 1.0 & y < 1.0 -> {
 px := int(x * float(a.width))
 py := int(y * float(a.height))
 refLight(a, px, py, p, opacity)
 refLight(a, px - 1, py, p, opacity * 0.25)
 refLight(a, px + 1, py, p, opacity * 0.25)
 refLight(a, px, py - 1, p, opacity * 0.25)
 refLight(a, px, py + 1, p, opacity * 0.25)
}
fn refRender(a, dt) {
 fade := f.clamp(1.0 - 1.05 * dt, 0.0, 1.0)
 a.pixels |> s.each(fn(c) { c.r <- c.r * fade, c.g <- c.g * fade, c.b <- c.b * fade })
 a.particles |> s.each(fn(p) {
  opacity := 0.13 * f.clamp(1.0 - p.age / p.life, 0.0, 1.0)
  refSplat(a, (p.oldx + p.x) * 0.5, (p.oldy + p.y) * 0.5, p, opacity)
  refSplat(a, p.x, p.y, p, opacity)
 })
}
a := f.create(24, 18, 123)
b := f.create(24, 18, 123)
s.range(8) |> s.each(fn(_) { f.step(a, 0.1), f.step(b, 0.1), f.render(a, 0.1), refRender(b, 0.1) })
p := { r: 0.7, g: -0.4, b: 2.0 }
s.range(4) |> s.each(fn(i) {
 x := i % 2 * 23
 y := int(i / 2) * 17
 refLight(b, x, y, p, 2.0)
 f.addLight(a, x, y, p, 2.0)
 refLight(b, x, y, p, -0.5)
 f.addLight(a, x, y, p, -0.5)
})
s.every(s.range(24 * 18), fn(i) {
 c := a.pixels.(i)
 d := b.pixels.(i)
 c.r = d.r & c.g = d.g & c.b = d.b
})`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "true" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestInstallerPathBuiltinBridge(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix profile test; Windows registry behavior is tested in internal/userpath")
	}
	for _, bc := range []bool{false, true} {
		home := t.TempDir()
		t.Setenv("HOME", home)
		dir := filepath.Join(home, "magnolia", "bin")
		src := fmt.Sprintf(`a := ___runtime_installer_add_path(%s)
b := ___runtime_installer_add_path(%s)
[a.type, a.changed, b.type, b.changed]`, oakQuote(dir), oakQuote(dir))
		if got := evalInstaller(t, src, bc).String(); got != "[:ok, true, :ok, false]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
		data, err := os.ReadFile(filepath.Join(home, ".profile"))
		if err != nil || !strings.Contains(string(data), dir) {
			t.Fatalf("bytecode=%v: profile missing destination: %q %v", bc, data, err)
		}
	}
}

func TestInstallerInteractionStates(t *testing.T) {
	const src = `
v := import('installer-view')
s := import('std')
base := { hover: :none, pressed: :none, focus: :none, status: :ready }
hot := { hover: :install, pressed: :none, focus: :browse, status: :ready }
down := { hover: :install, pressed: :install, focus: :install, status: :error }
fn installColor(ui) {
 matches := s.filter(v.controls('C:/Magnolia', 'Ready.', ui), fn(op) op.shape = :roundedRect & op.x = v.INSTALL_X & op.y = v.INSTALL_Y & op.width = v.INSTALL_W & op.height = v.INSTALL_H)
 matches.0.color
}
[
 v.hitTarget(v.BROWSE_X, v.BROWSE_Y) = :browse,
 v.hitTarget(v.BROWSE_X + v.BROWSE_W, v.BROWSE_Y + v.BROWSE_H) = :browse,
 v.hitTarget(v.INSTALL_X + 1, v.INSTALL_Y + 1) = :install,
 v.hitTarget(v.INSTALL_X - 1, v.INSTALL_Y) = :none,
 v.nextFocus(:none) = :browse, v.nextFocus(:browse) = :install,
 v.nextFocus(:install) = :browse,
 installColor(base) = v.ACCENT, installColor(hot) = v.ACCENT_HOVER,
 installColor(down) = v.ACCENT_PRESSED,
 len(v.controls('C:/Magnolia', 'Ready.', hot)) = len(v.controls('C:/Magnolia', 'Ready.', base)) + 1,
 s.some(v.controls('C:/Magnolia', 'Oops', down), fn(op) op.shape = :text & op.text = 'Oops' & op.color = v.ERROR)
]`
	for _, bc := range []bool{false, true} {
		got := evalInstaller(t, src, bc).String()
		if got != "[true, true, true, true, true, true, true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestInstallerInputTransitions(t *testing.T) {
	const src = `
v := import('installer-view')
u := { hover: :none, pressed: :none, focus: :none, keyDown: false, activeKey: 0 }
a := v.pointerPress(u, v.BROWSE_X, v.BROWSE_Y)
b := v.pointerRelease(u, 0, 0)
c := v.pointerPress(u, v.INSTALL_X, v.INSTALL_Y)
d := v.pointerRelease(u, v.INSTALL_X, v.INSTALL_Y)
v.keyPress(u, 9)
e := u.focus
v.keyPress(u, 13)
v.keyPress(u, 13)
f := v.keyRelease(u, 32)
g := v.keyRelease(u, 13)
h := v.keyRelease(u, 13)
v.keyPress(u, 32)
v.blur(u)
i := v.keyRelease(u, 32)
v.pointerPress(u, v.BROWSE_X, v.BROWSE_Y)
v.pointerLeave(u)
j := v.pointerRelease(u, v.BROWSE_X, v.BROWSE_Y)
[a, b, c, d, e, f, g, h, i, j, u.keyDown, u.pressed]`
	for _, bc := range []bool{false, true} {
		got := evalInstaller(t, src, bc).String()
		if got != "[true, :none, true, :install, :browse, :none, :browse, :none, :none, :none, false, :none]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

// Exercise the real GUI scheduler and installer framebuffer repeatedly in
// both runtimes, while checking the minimum rest between expensive frames.
func TestInstallerAnimationScheduledFrames(t *testing.T) {
	const src = `
v := import('installer-view')
loop := import('gui-loop')
s := import('std')
a := v.createAnimation()
s.range(12) |> s.each(fn(_) v.advanceAnimation(a))
state := { pixels: v.backgroundBytes(a), previous: ?, changed: 0, frames: 0 }
window := { backend: :web, frameMs: 100, _options: { minFrameRestMs: 20 } }
frame := fn(w, dt) {
 state.previous <- state.pixels
 v.advanceAnimation(a)
 state.pixels <- v.backgroundBytes(a)
 if state.previous != state.pixels -> state.changed <- state.changed + 1
 state.frames <- state.frames + 1
}
publish := fn(w, event, data) ?
s.range(3) |> s.each(fn(_) {
 window._nextFrameNt <- nanotime() - 1
 loop.maybeRunFrame(window, frame, false, publish)
})
last := state.frames
loop.maybeRunFrame(window, frame, false, publish)
[ state.frames = 3, state.changed = 3, state.frames = last,
 window._nextFrameNt > nanotime() ]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

// The bootstrapper and Oak installer ship the same fragment shader. These
// reference CRCs are also checked by installer/bootstrap/ambient_test.go.
func TestInstallerShaderMatchesBootstrapReference(t *testing.T) {
	for _, steps := range []struct {
		count int
		want  uint32
	}{{12, 0x5010928a}, {112, 0x8f79f588}} {
		source := fmt.Sprintf(`v := import('installer-view')
s := import('std')
a := v.createAnimation()
s.range(%d) |> s.each(fn(_) v.advanceAnimation(a))
v.backgroundBytes(a)`, steps.count)
		for _, bc := range []bool{false, true} {
			value, ok := evalInstaller(t, source, bc).(*StringValue)
			if !ok {
				t.Fatal("shader did not return bytes")
			}
			if got := crc32.ChecksumIEEE([]byte(value.stringContent())); got != steps.want {
				t.Fatalf("steps=%d bytecode=%v: checksum %08x, want %08x", steps.count, bc, got, steps.want)
			}
		}
	}
}

func TestInstallerInteractionAnimation(t *testing.T) {
	const src = `
v := import('installer-view')
u := { hover: :install, pressed: :none }
v.interactionStep(u, true)
a := u.installMix
v.interactionStep(u, true)
b := u.installMix
u.pressed <- :install
pressed := v.buttonColor(u, :install, v.ACCENT, v.ACCENT_HOVER, v.ACCENT_PRESSED)
u.pressed <- :none
v.interactionStep(u, false)
c := u.installMix
u.hover <- :none
v.interactionStep(u, false)
[ a > 0.0, a < 1.0, b > a, b < 1.0, pressed = v.ACCENT_PRESSED, c = 1.0, u.installMix = 0.0 ]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestInstallerContourPointEncoding(t *testing.T) {
	const src = `
w := import('installer-win-background')
b := bits(w.contourPoints([{x: 490, y: -3}, {x: 720, y: 400}]))
[len(b) = 16, b.0 = 234, b.1 = 1, b.4 = 253, b.5 = 255, b.6 = 255, b.7 = 255,
 b.8 = 208, b.9 = 2, b.12 = 144, b.13 = 1, w.drawContours(0, []) = false]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true, true, true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

// The live installer overlay must use the same geometry and presentation as
// the standalone scene, with no clearing of the animated background.
func TestInstallerRetainedUIParityAndHitTesting(t *testing.T) {
	const src = `
v := import('installer-view')
u := import('installer-ui')
sdk := import('ui-sdk')
surface := import('ui-surface')
s := import('std')
state := { hover: :none, pressed: :none, focus: :none, status: :ready }
m := v.createRetainedUI('C:/Magnolia/bin', 'Ready.', state)
ops := v.controls('C:/Magnolia/bin', 'Ready.', state)
dl := sdk.frameOverlay(m.app)
match := len(ops) = len(dl) & s.every(s.range(len(ops)), fn(i) {
 a := ops.(i)
 b := dl.(i)
 if a.shape = :text {
  true -> b.op = surface.DRAW_OP.glyphRun & a.x = b.x & a.y = b.y & a.text = b.text & a.size = b.fontSize & a.weight = b.fontWeight & b.color = a.color + 4278190080
  _ -> b.op = surface.DRAW_OP.rect & a.x = b.x & a.y = b.y & a.width = b.w & a.height = b.h & a.radius = b.radius & b.color = a.color + 4278190080
 }
})
state.retained <- m
hits := [v.hitTarget(368, 160, m), v.hitTarget(389, 173, m), v.hitTarget(472, 160, m), v.hitTarget(65, 267, m), v.hitTarget(48 + 166, 252, m)]
press := v.pointerPress(state, 65, 267)
release := v.pointerRelease(state, 65, 267)
state.focus <- :browse
state.status <- :error
updated := u.sync(m, v.allControls('C:/東京/bin', 'Failed.', state))
after := sdk.frameOverlay(m.app)
errorText := s.some(after, fn(op) op.op = surface.DRAW_OP.glyphRun & op.text = 'Failed.' & op.color = v.ERROR + 4278190080)
ring := s.some(after, fn(op) op.op = surface.DRAW_OP.rect & op.color = v.FOCUS + 4278190080)
[match, hits.0 = :browse & hits.1 = :browse & hits.2 = :none & hits.3 = :install & hits.4 = :none, press, release = :install, updated.type = :ok, errorText, ring]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestInstallerRetainedUISyncCopiesAndValidates(t *testing.T) {
	const src = `
v := import('installer-view')
u := import('installer-ui')
sdk := import('ui-sdk')
surface := import('ui-surface')
s := import('std')
state := { hover: :none, pressed: :none, focus: :none, status: :ready }
desc := v.allControls('C:/old', 'Ready.', state)
m := u.create(v.WIDTH, v.HEIGHT, desc)
desc.5.text <- 'C:/new'
changed := u.sync(m, desc)
text := sdk.frameOverlay(m.app)
seen := s.some(text, fn(op) op.op = surface.DRAW_OP.glyphRun & op.text = 'C:/new')
bad := v.allControls('C:/bad', 'Ready.', state)
bad.0.key <- 'wrong'
failed := u.sync(m, bad)
after := sdk.frameOverlay(m.app)
kept := s.some(after, fn(op) op.op = surface.DRAW_OP.glyphRun & op.text = 'C:/new')
[changed.type = :ok, seen, failed.type = :error, kept]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

// The standalone bootstrapper embeds the exact DrawList emitted by the Oak
// retained UI. Check semantic JSON equality in both execution modes, so a UI
// change cannot silently ship a stale bootstrapper layout.
func TestInstallerWebUILayoutGenerated(t *testing.T) {
	data, err := os.ReadFile("installer/bootstrap/installer-ui.json")
	if err != nil {
		t.Fatal(err)
	}
	var expected any
	if err := json.Unmarshal(data, &expected); err != nil {
		t.Fatal(err)
	}
	const src = `json := import('json')
u := import('installer-web-ui')
json.serialize(u.spec())`
	for _, bc := range []bool{false, true} {
		value, ok := evalInstaller(t, src, bc).(*StringValue)
		if !ok {
			t.Fatalf("bytecode=%v: UI generator did not return JSON", bc)
		}
		var actual any
		if err := json.Unmarshal([]byte(value.stringContent()), &actual); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(actual, expected) {
			t.Fatalf("bytecode=%v: embedded UI is stale; run magnolia tools/installer/bootstrap-ui.oak > installer/bootstrap/installer-ui.json", bc)
		}
	}
}

func TestInstallerWebUIUsesSharedPaletteAndSurface(t *testing.T) {
	const src = `
v := import('installer-view')
w := import('installer-web-ui').spec()
s := import('ui-surface')
[w.surface = s.fingerprint(), w.nodes.0.draw.color = v.WHITE + 4278190080,
 w.nodes.1.draw.color = v.MUTED + 4278190080, w.barColor = v.ACCENT + 4278190080,
 w.nodes.2.draw.x = 48, w.nodes.2.draw.y = 250, w.nodes.2.draw.w = 410]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestInstallerBackgroundOptimizedParityAndContourCache(t *testing.T) {
	const src = `
v := import('installer-view')
s := import('std')
a := v.createAnimation()
valid := { value: true }
s.range(4) |> s.each(fn(frame) {
 if frame = 1 -> s.range(12) |> s.each(fn(_) v.advanceAnimation(a))
 if frame = 2 -> s.range(100) |> s.each(fn(_) v.advanceAnimation(a))
 if frame = 3 -> a.time <- -7.25
 expected := []
 s.range(v.FIELD_HEIGHT) |> s.each(fn(y) s.range(v.FIELD_WIDTH) |> s.each(fn(x) {
  c := v.backgroundColor(a, x, y)
  expected << ((c >> 16) & 255)
  expected << ((c >> 8) & 255)
  expected << (c & 255)
  expected << 0
 }))
 if v.backgroundBytes(a) != bits(expected) -> valid.value <- false
})
first := v.cachedContours(a)
first.0.points.0.y <- 123456
same := v.cachedContours(a).0.points.0.y = 123456
v.advanceAnimation(a)
next := v.cachedContours(a)
[valid.value, same, next.0.points.0.y = v.contourY(0, 490, a), next.0.points.0.y != 123456, a._contourTime = a.time]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestInstallerRetainedUIOverlayCache(t *testing.T) {
	const src = `
v := import('installer-view')
u := import('installer-ui')
core := import('ui-core')
s := import('std')
surface := import('ui-surface')
state := { hover: :none, pressed: :none, focus: :none, status: :ready }
m := v.createRetainedUI('C:/old', 'Ready.', state)
first := u._overlay(m)
first.0._cacheProbe <- 123
frame := m.app.core.frame
same := u._overlay(m).0._cacheProbe = 123 & m.app.core.frame = frame + 1
state.status <- :error
u.sync(m, v.allControls('C:/new', 'Failed.', state))
updated := u._overlay(m)
changed := updated.0._cacheProbe = ? & s.some(updated, fn(op) op.text = 'Failed.' & op.color = v.ERROR + 4278190080)
updated.0._cacheProbe <- 456
core.setProp(m.app.core, m.nodes.0.id, 'bgColor', surface.rgb(10, 20, 30))
external := u._overlay(m)
invalidated := external.0._cacheProbe = ? & external.0.color = surface.rgb(10, 20, 30)
[ same, changed, invalidated ]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}
