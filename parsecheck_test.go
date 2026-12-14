package main

import (
	"os"
	"testing"
)

// TestParseFileQuick parses the file named by PFILE and reports the first
// parse error with line/col — used by the dialect-repair loop.
func TestParseFileQuick(t *testing.T) {
	path := os.Getenv("PFILE")
	if path == "" {
		t.Skip("PFILE not set")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	tk := newTokenizer(string(data), path)
	tokens := tk.tokenize()
	p := newParser(tokens)
	_, perr := p.parse()
	if perr != nil {
		t.Fatalf("PARSE ERR: %v", perr)
	}
}
