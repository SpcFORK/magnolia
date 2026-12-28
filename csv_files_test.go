package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCSVFilesHostAndBoundaries(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "records.csv")
	large := filepath.Join(dir, "large.csv")
	if err := os.WriteFile(good, []byte("name,city\nAda,Barrie\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(large, []byte(strings.Repeat("x", 1048577)), 0600); err != nil {
		t.Fatal(err)
	}
	headers := make([]string, 257)
	for i := range headers {
		headers[i] = fmt.Sprintf("h%d", i)
	}
	src := `c := import('csv-files')
 schema := { name: [:string, :required], city: [:string, :required] }
 host := c.loadChecked(` + oakQuote(filepath.ToSlash(good)) + `, schema)
 big := c.loadChecked(` + oakQuote(filepath.ToSlash(large)) + `, schema)
 badVFS := c.loadChecked('x', schema, {})
 files := { blank: 'name,\nAda,Barrie\n', header: 'name,city\n', one: 'name,city\nAda,Barrie\n', max: ` + oakQuote(strings.Join(headers[:256], ",")) + `, wide: ` + oakQuote(strings.Join(headers, ",")) + ` }
 vfs := { readFile: fn(p) files.(p) }
 blank := c.loadChecked('blank', schema, vfs)
 // With zero data rows there is nothing to validate, even for an invalid schema.
 header := c.loadChecked('header', [], vfs)
 badSchema := c.loadChecked('one', [], vfs)
 max := c.loadChecked('max', schema, vfs)
 wide := c.loadChecked('wide', schema, vfs)
 [host.type = :ok, host.value.0.value.name = 'Ada',
 big.kind = :foreign, badVFS.kind = :foreign, blank.kind = :csv_files,
 header.type = :ok, len(header.value) = 0, badSchema.value.0.kind = :validation,
 max.type = :ok, wide.kind = :csv_files]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}
