//go:build !windows

package main

import (
	"fmt"
	"os"
	"strings"
)

func reportError(message string) { fmt.Fprintln(os.Stderr, "Magnolia Setup:", message) }

func withProgress(fn func(func(int64, int64)) error) error {
	last := -1
	err := fn(func(done, total int64) {
		percent, ok := progressPercent(done, total)
		if !ok {
			return
		}
		if percent != last {
			fmt.Fprintf(os.Stderr, "\rDownloading Magnolia Setup: [%-25s] %3d%%", strings.Repeat("=", percent/4), percent)
			last = percent
		}
	})
	if last >= 0 {
		fmt.Fprintln(os.Stderr)
	}
	return err
}
