package main

import (
	"testing"
	"time"
)

func TestSMTPImportDoesNotRecurse(t *testing.T) {
	cli := buildFixtureCLI(t)
	source := `a := import('email-smtp')
b := import('email')
print(string([type(a.connect), type(b.smtp.connect), type(b.pop.connect), type(b.imap.connect)]) + '\n')`
	for _, bytecode := range []bool{false, true} {
		if got := runFixtureCLI(t, cli, source, bytecode, 10*time.Second); got != "[:function, :function, :function, :function]\n" {
			t.Fatalf("SMTP imports did not resolve (bytecode=%v): %q", bytecode, got)
		}
	}
}
