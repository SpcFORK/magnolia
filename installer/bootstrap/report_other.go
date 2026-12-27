//go:build !windows

package main

import (
	"fmt"
	"os"
)

func reportError(message string) { fmt.Fprintln(os.Stderr, "Magnolia Setup:", message) }

func withProgress(fn func() error) error {
	fmt.Fprintln(os.Stderr, "Downloading verified Magnolia installer; this may take a few minutes...")
	return fn()
}
