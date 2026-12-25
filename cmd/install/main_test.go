package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInstallFromCheckout(t *testing.T) {
	if testing.Short() {
		t.Skip("builds Magnolia")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "bin with spaces")
	var output bytes.Buffer
	if err := install(root, bin, false, &output); err != nil {
		t.Fatalf("%v\n%s", err, &output)
	}
	name := "magnolia"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	executable := filepath.Join(bin, name)
	version, err := exec.Command(executable, "--no-hints", "version").CombinedOutput()
	if err != nil || !strings.Contains(string(version), "Magnolia") {
		t.Fatalf("installed executable: %v: %s", err, version)
	}
	notices, err := os.ReadFile(filepath.Join(bin, "magnolia-licenses.txt"))
	if err != nil || !strings.Contains(string(notices), "Gorilla WebSocket Authors") {
		t.Fatalf("missing license notices: %v", err)
	}
	if err := install(root, bin, false, &output); err == nil {
		t.Fatal("existing install overwritten without -force")
	}
	if err := install(root, bin, true, &output); err != nil {
		t.Fatalf("replace: %v\n%s", err, &output)
	}
}

func TestInstallRejectsNonregularDestination(t *testing.T) {
	bin := t.TempDir()
	path := filepath.Join(bin, "existing")
	if err := os.Mkdir(path, 0755); err != nil {
		t.Fatal(err)
	}
	if err := checkDestination(path, true); err == nil {
		t.Fatal("accepted directory with -force")
	}
	if runtime.GOOS != "windows" {
		link := filepath.Join(bin, "link")
		if err := os.Symlink(path, link); err != nil {
			t.Fatal(err)
		}
		if err := checkDestination(link, true); err == nil {
			t.Fatal("accepted symlink with -force")
		}
	}
}

func TestInvalidSourceDoesNotCreateDestination(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "bin")
	if err := install(t.TempDir(), bin, false, &bytes.Buffer{}); err == nil {
		t.Fatal("accepted invalid source")
	}
	if _, err := os.Stat(bin); !os.IsNotExist(err) {
		t.Fatalf("destination unexpectedly created: %v", err)
	}
}

func TestFailedBuildPreservesExistingFiles(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a Unix shell fixture")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	fake := t.TempDir()
	if err := os.WriteFile(filepath.Join(fake, "go"), []byte("#!/bin/sh\nexit 1\n"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", fake)
	bin := t.TempDir()
	for _, name := range []string{"magnolia", "magnolia-licenses.txt"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("old "+name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := install(root, bin, true, &bytes.Buffer{}); err == nil {
		t.Fatal("expected failed build")
	}
	for _, name := range []string{"magnolia", "magnolia-licenses.txt"} {
		got, err := os.ReadFile(filepath.Join(bin, name))
		if err != nil || string(got) != "old "+name {
			t.Fatalf("%s changed: %q, %v", name, got, err)
		}
	}
	entries, err := os.ReadDir(bin)
	if err != nil || len(entries) != 2 {
		t.Fatalf("staging not cleaned up: %v, %v", entries, err)
	}
}

func TestModuleHeaderSupportsWindowsLineEndings(t *testing.T) {
	if !isMagnoliaModule([]byte("module github.com/spcfork/magnolia\r\n\r\ngo 1.26\r\n")) {
		t.Fatal("CRLF module rejected")
	}
	if isMagnoliaModule([]byte("module github.com/spcfork/magnolia-elsewhere\n")) {
		t.Fatal("incorrect module accepted")
	}
}
