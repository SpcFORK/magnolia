package main

import (
	"testing"
	"time"
)

func TestSMTPImportDoesNotRecurse(t *testing.T) {
	cli := buildFixtureCLI(t)
	source := `a := import('smtp')
b := import('email-smtp')
c := import('email')
print(string([type(a.connect), type(b.connect), type(c.smtp.connect)]) + '\n')`
	if got := runFixtureCLI(t, cli, source, false, 10*time.Second); got != "[:function, :function, :function]\n" {
		t.Fatalf("SMTP imports did not resolve: %q", got)
	}
}
