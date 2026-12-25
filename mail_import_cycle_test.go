package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestSMTPImportDoesNotRecurse(t *testing.T) {
	if os.Getenv("MAGNOLIA_SMTP_IMPORT_CHILD") == "1" {
		ctx := NewContextWithCwd()
		ctx.LoadBuiltins()
		v, err := ctx.Eval(strings.NewReader(`a := import('smtp')
b := import('email-smtp')
c := import('email')
[type(a.connect), type(b.connect), type(c.smtp.connect)]`))
		if err != nil || v.String() != "[:function, :function, :function]" {
			t.Fatalf("SMTP imports: %v, %v", v, err)
		}
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestSMTPImportDoesNotRecurse$")
	cmd.Env = append(os.Environ(), "MAGNOLIA_SMTP_IMPORT_CHILD=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("SMTP imports did not finish: %v\n%s", err, out)
	}
}
