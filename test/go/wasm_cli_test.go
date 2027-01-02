package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spcfork/magnolia/internal/wasmcli"
)

func TestWasmCLI(t *testing.T) {
	// Canonical Wasm binary for (func (export "main") (result i32) i32.const 42).
	module := []byte{0, 97, 115, 109, 1, 0, 0, 0, 1, 5, 1, 96, 0, 1, 127, 3, 2, 1, 0, 7, 8, 1, 4, 109, 97, 105, 110, 0, 0, 10, 6, 1, 4, 0, 65, 42, 11}
	path := filepath.Join(t.TempDir(), "answer.wasm")
	if e := os.WriteFile(path, module, 0600); e != nil {
		t.Fatal(e)
	}
	missingPath := path + "missing"
	_, missingErr := os.Open(missingPath)
	if missingErr == nil {
		t.Fatal("expected a missing-file error")
	}
	for _, tc := range []struct {
		args     []string
		code     int
		out, err string
	}{
		{[]string{path}, 0, "42\n", ""},
		{[]string{path, "main"}, 0, "42\n", ""},
		{nil, 2, "", "usage:"},
		{[]string{path, "missing"}, 1, "", "no exported function"},
		{[]string{path, "main", "1"}, 1, "", "expects 0 arguments"},
		{[]string{missingPath}, 1, "", missingErr.Error()},
	} {
		var out, err bytes.Buffer
		code := wasmcli.Run(tc.args, &out, &err)
		if code != tc.code || out.String() != tc.out || !strings.Contains(err.String(), tc.err) {
			t.Fatalf("args=%v: code=%d out=%q err=%q", tc.args, code, out.String(), err.String())
		}
	}
	// i64 identity with signed decimal CLI input.
	module = []byte{0, 97, 115, 109, 1, 0, 0, 0, 1, 6, 1, 96, 1, 126, 1, 126, 3, 2, 1, 0, 7, 8, 1, 4, 109, 97, 105, 110, 0, 0, 10, 6, 1, 4, 0, 32, 0, 11}
	if e := os.WriteFile(path, module, 0600); e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		arg, out string
		code     int
	}{{"-9223372036854775808", "-9223372036854775808\n", 0}, {"9223372036854775808", "", 1}, {"abc", "", 1}} {
		var out, err bytes.Buffer
		code := wasmcli.Run([]string{path, "main", tc.arg}, &out, &err)
		if code != tc.code || out.String() != tc.out {
			t.Fatalf("%s: code=%d out=%q err=%q", tc.arg, code, out.String(), err.String())
		}
	}
	// Invalid input is rejected before execution with no stdout.
	if e := os.WriteFile(path, []byte("(module)"), 0600); e != nil {
		t.Fatal(e)
	}
	var out, err bytes.Buffer
	if code := wasmcli.Run([]string{path}, &out, &err); code != 1 || out.Len() != 0 || !strings.Contains(err.String(), "binary version 1") {
		t.Fatalf("code=%d out=%q err=%q", code, out.String(), err.String())
	}
}
