package main

import (
	"testing"
	"time"
)

// A library imported by name is backed by embedded source, not a filesystem
// directory. Its own GUI dependencies must therefore also resolve by name,
// even when the caller has no Magnolia checkout in its working directory.
func TestEmbeddedGUIImportsWithoutCheckout(t *testing.T) {
	cli := buildFixtureCLI(t)
	source := `gui := import('GUI')
print(string(type(gui.createWindow) = :function & type(gui.backend) = :function) + '\n')`
	if got := runFixtureCLI(t, cli, source, false, 30*time.Second); got != "true\n" {
		t.Fatalf("embedded GUI facade did not expose its expected functions: %q", got)
	}
}
