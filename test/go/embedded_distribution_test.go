package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// The runtime's in-process tests use an on-disk filesystem. Independently
// check every standard-library byte in the actual built, embedded CLI from a
// working directory outside the checkout.
func TestEmbeddedStdlibMatchesCheckout(t *testing.T) {
	var names []string
	err := filepath.WalkDir("lib", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.HasSuffix(path, ".oak") {
			names = append(names, filepath.ToSlash(path))
		}
		return nil
	})
	if err != nil || len(names) == 0 {
		t.Fatalf("discover standard libraries: %v (%d files)", err, len(names))
	}
	sort.Strings(names)
	var program strings.Builder
	var expected bytes.Buffer
	program.WriteString("libs := ___stdlibs()\n")
	for _, path := range names {
		name := strings.TrimSuffix(strings.TrimPrefix(path, "lib/"), ".oak")
		data, err := os.ReadFile(filepath.FromSlash(path))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&program, "print(libs.('%s'))\n", strings.ReplaceAll(strings.ReplaceAll(name, `\`, `\\`), `'`, `\'`))
		expected.Write(data)
	}
	cli := buildFixtureCLI(t)
	got := runFixtureCLI(t, cli, program.String(), false, 90*time.Second)
	if !bytes.Equal([]byte(got), expected.Bytes()) {
		t.Fatalf("embedded standard library inventory or bytes differ: got %d bytes, want %d", len(got), expected.Len())
	}
}
