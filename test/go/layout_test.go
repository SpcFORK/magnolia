package main

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

func TestGoTestsAreInTestDirectory(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path == "." {
				return nil
			}
			name := entry.Name()
			if path == "test" || path == "tmp" || path == "build" || name == "node_modules" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(entry.Name(), "_test.go") {
			t.Errorf("test %s belongs under test/go", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
