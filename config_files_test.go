package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigFilesVFSAndComposition(t *testing.T) {
	const src = `
config := import('config-files')
paths := ['first', 'missing', 'third']
reads := []
vfs := { readFile: fn(path) {
 reads << path
 if path = 'first' -> paths.1 <- 'changed'
 files := { first: '{"name":"Ada","age":4}', third: '{"name":"Lee","age":7}', 'config.ini': '[app]\nport=17\n', 'config.toml': '[app]\nport=17\n', 'config.yaml': 'port: 17\n' }
 files.(path)
} }
results := config.loadMany(:json, paths, vfs)
ini := config.load(:ini, 'config.ini', vfs)
toml := config.load(:toml, 'config.toml', vfs)
yaml := config.load(:yaml, 'config.yaml', vfs)
yml := config.load(:yml, 'config.yaml', vfs)
checked := config.loadChecked(:json, 'first', { name: [:string, :required], age: [:int, [:min, 0]], level: [:int, [:default, 1]] }, vfs)
bad := config.loadChecked(:json, 'first', { age: [:int, [:min, 5]] }, vfs)
missing := config.loadChecked(:json, 'missing', { name: [:string] }, vfs)
count := len(reads)
unsupported := config.load(:xml, 'first', vfs)
[ len(results) = 3, results.0.type = :ok, results.1.type = :error, results.2.value.name = 'Lee',
 reads.0 = 'first', reads.1 = 'missing', reads.2 = 'third', paths.1 = 'changed',
 ini.value.app.port = 17, toml.value.app.port = 17, yaml.value.port = 17, yml.value.port = 17,
 checked.type = :ok, checked.value.name = 'Ada', checked.value.level = 1,
 bad.type = :error, bad.kind = :validation, missing.kind = :foreign,
 unsupported.type = :error, unsupported.kind = :config, len(reads) = count,
 config.loadMany(:json, 'not a list', vfs).kind = :comprehension ]`
	want := "[" + strings.TrimSuffix(strings.Repeat("true, ", 22), ", ") + "]"
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != want {
			t.Fatalf("bytecode=%v got %s want %s", bc, got, want)
		}
	}
}

func TestConfigFilesHostAndSizeLimit(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "settings.json")
	large := filepath.Join(dir, "large.json")
	if err := os.WriteFile(good, []byte(`{"n":12}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(large, make([]byte, 1048577), 0600); err != nil {
		t.Fatal(err)
	}
	src := `c := import('config-files')
a := c.load(:json, ` + oakQuote(filepath.ToSlash(good)) + `)
b := c.load(:json, ` + oakQuote(filepath.ToSlash(large)) + `)
[a.type = :ok, a.value.n = 12, b.type = :error, b.kind = :foreign]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestConfigFilesErrorCases(t *testing.T) {
	const src = `
c := import('config-files')
vfs := { readFile: fn(p) '{"n":2}' }
missingReader := c.load(:json, 'x', {})
badSchema := c.loadChecked(:json, 'x', [], vfs)
empty := c.loadMany(:json, [], vfs)
[missingReader.type = :error, missingReader.kind = :foreign,
 badSchema.type = :error, badSchema.kind = :validation, len(empty) = 0]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}
