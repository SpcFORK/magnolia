package main

import (
	"os"
	"strings"
	"testing"
)

func TestGoTestsAreNotAtRepositoryRoot(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), "_test.go") {
			t.Errorf("root test %s belongs in test/go or the package it tests", entry.Name())
		}
	}
}
