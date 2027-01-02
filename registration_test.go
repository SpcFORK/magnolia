package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Command helpers
// ---------------------------------------------------------------------------

func TestIsStdinReadableWithRegularFile(t *testing.T) {
	original := os.Stdin
	t.Cleanup(func() {
		os.Stdin = original
	})

	tmp, err := os.CreateTemp(t.TempDir(), "stdin-*")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer tmp.Close()

	os.Stdin = tmp
	if !isStdinReadable() {
		t.Fatalf("expected stdin to be readable when using regular file")
	}
}

func TestPerformCommandIfExistsUnknownCommand(t *testing.T) {
	if performCommandIfExists("definitely-not-a-real-command") {
		t.Fatalf("expected unknown command to return false")
	}
}

// ---------------------------------------------------------------------------
// Stdlib registration
// ---------------------------------------------------------------------------

func TestStdlibRegistryCoversLibDirectory(t *testing.T) {
	// The registry is derived from the embedded lib/ tree at init; this test
	// pins the invariant from the DISK side: every lib/*.oak on disk must be
	// present in stdlibs under its path-derived name, and the compat aliases
	// must resolve.
	onDisk := make(map[string]struct{})
	err := filepath.WalkDir("lib", func(path string, d os.DirEntry, werr error) error {
		if werr != nil || d.IsDir() || !strings.HasSuffix(path, ".oak") {
			return werr
		}
		name := strings.TrimPrefix(strings.TrimSuffix(filepath.ToSlash(path), ".oak"), "lib/")
		onDisk[name] = struct{}{}
		return nil
	})
	if err != nil {
		t.Fatalf("failed to walk lib directory: %v", err)
	}

	for name := range onDisk {
		program, ok := stdlibSource(name)
		if !ok {
			t.Fatalf("lib file lib/%s.oak missing from stdlibs registry", name)
		}
		if len(program) == 0 {
			t.Fatalf("stdlib source %q is empty", name)
		}
	}

	for _, alias := range []string{"bmp", "ico", "ppm", "tga", "qoi", "gui", "linux", "async/event-bus"} {
		if !stdlibExists(alias) {
			t.Fatalf("compat alias %q missing from stdlibs registry", alias)
		}
	}

	if stdlibExists("definitely-not-a-lib") {
		t.Fatalf("isStdLib reported true for a nonexistent library")
	}
}

func missingKeys(expected map[string]struct{}, actual map[string]struct{}) []string {
	missing := make([]string, 0)
	for key := range expected {
		if _, ok := actual[key]; !ok {
			missing = append(missing, key)
		}
	}
	sort.Strings(missing)
	return missing
}
