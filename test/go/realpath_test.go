package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spcfork/magnolia/internal/pathresolve"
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
	if got, want := pathresolve.ForWrite(filepath.Join(real, "missing", "leaf")), filepath.Join(canonical, "missing", "leaf"); got != want {
		t.Fatalf("missing leaf: got %q want %q", got, want)
	}
	if got := pathresolve.ForWrite(""); got != "" {
		t.Fatalf("empty input: %q", got)
	}
	if got := pathresolve.ForWrite(real + string(filepath.Separator) + "missing" + string(filepath.Separator) + ".." + string(filepath.Separator) + "leaf"); got != "" {
		t.Fatalf("unresolved parent traversal: %q", got)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if got, want := pathresolve.ForWrite(filepath.Join(link, "new", "leaf")), filepath.Join(canonical, "new", "leaf"); got != want {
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
	if got := pathresolve.ForWrite(nested + string(filepath.Separator) + ".."); got != canonical {
		t.Fatalf("symlink parent traversal: got %q want %q", got, canonical)
	}
	if got, want := pathresolve.ForWrite(nested+string(filepath.Separator)+".."+string(filepath.Separator)+"future"), filepath.Join(canonical, "future"); got != want {
		t.Fatalf("symlink parent with missing leaf: got %q want %q", got, want)
	}
	file := filepath.Join(real, "file")
	if err := os.WriteFile(file, []byte("data"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := pathresolve.ForWrite(file + string(filepath.Separator) + ".." + string(filepath.Separator) + "future"); got != "" {
		t.Fatalf("traversed through regular file: %q", got)
	}
	dangling := filepath.Join(root, "dangling")
	if err := os.Symlink(filepath.Join(outside, "missing"), dangling); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{dangling, filepath.Join(dangling, "child")} {
		if got := pathresolve.ForWrite(p); got != "" {
			t.Fatalf("dangling link %q resolved as %q", p, got)
		}
	}
	loop := filepath.Join(root, "loop")
	if err := os.Symlink(loop, loop); err != nil {
		t.Fatal(err)
	}
	if got := pathresolve.ForWrite(loop); got != "" {
		t.Fatalf("symlink loop: %q", got)
	}
}
