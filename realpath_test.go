package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRealPathForWrite(t *testing.T) {
	root := t.TempDir()
	real := filepath.Join(root, "real")
	outside := filepath.Join(root, "outside")
	for _, p := range []string{real, outside} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	canonical, err := filepath.EvalSymlinks(real)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := realPathForWrite(filepath.Join(real, "missing", "leaf")), filepath.Join(canonical, "missing", "leaf"); got != want {
		t.Fatalf("missing leaf: got %q want %q", got, want)
	}
	if got := realPathForWrite(""); got != "" {
		t.Fatalf("empty input: %q", got)
	}
	if got := realPathForWrite(real + string(filepath.Separator) + "missing" + string(filepath.Separator) + ".." + string(filepath.Separator) + "leaf"); got != "" {
		t.Fatalf("unresolved parent traversal: %q", got)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if got, want := realPathForWrite(filepath.Join(link, "new", "leaf")), filepath.Join(canonical, "new", "leaf"); got != want {
		t.Fatalf("symlinked parent: got %q want %q", got, want)
	}
	sub := filepath.Join(real, "sub")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "nested")
	if err := os.Symlink(sub, nested); err != nil {
		t.Fatal(err)
	}
	if got := realPathForWrite(nested + string(filepath.Separator) + ".."); got != canonical {
		t.Fatalf("symlink parent traversal: got %q want %q", got, canonical)
	}
	if got, want := realPathForWrite(nested+string(filepath.Separator)+".."+string(filepath.Separator)+"future"), filepath.Join(canonical, "future"); got != want {
		t.Fatalf("symlink parent with missing leaf: got %q want %q", got, want)
	}
	file := filepath.Join(real, "file")
	if err := os.WriteFile(file, []byte("data"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := realPathForWrite(file + string(filepath.Separator) + ".." + string(filepath.Separator) + "future"); got != "" {
		t.Fatalf("traversed through regular file: %q", got)
	}
	dangling := filepath.Join(root, "dangling")
	if err := os.Symlink(filepath.Join(outside, "missing"), dangling); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{dangling, filepath.Join(dangling, "child")} {
		if got := realPathForWrite(p); got != "" {
			t.Fatalf("dangling link %q resolved as %q", p, got)
		}
	}
	loop := filepath.Join(root, "loop")
	if err := os.Symlink(loop, loop); err != nil {
		t.Fatal(err)
	}
	if got := realPathForWrite(loop); got != "" {
		t.Fatalf("symlink loop: %q", got)
	}
}
