package main

import (
	"fmt"
	"os"
	"path/filepath"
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
