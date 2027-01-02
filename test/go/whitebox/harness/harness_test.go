package harness

import (
	"bytes"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

func TestOverlayDiscoversAndExecutesRuntimeTests(t *testing.T) {
	var out, stderr bytes.Buffer
	if err := Run([]string{"-list", "^TestVMFetchOperands$"}, &out, &stderr); err != nil {
		t.Fatalf("list runtime tests: %v\n%s", err, stderr.String())
	}
	if !strings.Contains(out.String(), "TestVMFetchOperands\n") {
		t.Fatalf("runtime test missing from list: %s", out.String())
	}
	out.Reset()
	stderr.Reset()
	if err := Run([]string{"-run", "^TestVMFetchOperands$", "-v", "-count=1"}, &out, &stderr); err != nil {
		t.Fatalf("execute runtime test: %v\n%s\n%s", err, out.String(), stderr.String())
	}
	if !strings.Contains(out.String(), "--- PASS: TestVMFetchOperands ") {
		t.Fatalf("runtime test did not execute: %s", out.String())
	}
}

func TestOverlayRejectsUnknownPackagesAndPropagatesFailures(t *testing.T) {
	var out, stderr bytes.Buffer
	if err := RunPackage("../outside", nil, &out, &stderr); err == nil {
		t.Fatal("unknown package accepted")
	}
	if err := Run([]string{"-run", "["}, &out, &stderr); err == nil {
		t.Fatal("invalid test pattern did not fail")
	}
}

func TestEverySeparatedPackageIsRegistered(t *testing.T) {
	root, err := Root()
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(root, "test", "go", "packages", "_whitebox")
	found := map[string]bool{}
	err = filepath.WalkDir(base, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), "_test.go") {
			relative, err := filepath.Rel(base, filepath.Dir(path))
			if err != nil {
				return err
			}
			found[filepath.ToSlash(relative)] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range Packages() {
		if pkg == "internal/runtime" {
			continue
		}
		if !found[pkg] {
			t.Errorf("registered package %s has no test files", pkg)
		}
		delete(found, pkg)
	}
	for pkg := range found {
		t.Errorf("test package %s is not registered", pkg)
	}
}
