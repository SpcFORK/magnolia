package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// CLI integration fixtures and their subprocesses use repository-relative
// paths. The Go test runner starts this package in test/go, so restore the
// repository working directory once before running any of the tests.
func TestMain(m *testing.M) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		fmt.Fprintln(os.Stderr, "resolve repository root:", err)
		os.Exit(1)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		fmt.Fprintln(os.Stderr, "repository go.mod not found:", err)
		os.Exit(1)
	}
	if err := os.Chdir(root); err != nil {
		fmt.Fprintln(os.Stderr, "change to repository root:", err)
		os.Exit(1)
	}
	code := m.Run()
	if evalProbeDir != "" {
		if err := os.RemoveAll(evalProbeDir); err != nil {
			fmt.Fprintln(os.Stderr, "clean up evaluation probe:", err)
			if code == 0 {
				code = 1
			}
		}
	}
	os.Exit(code)
}
