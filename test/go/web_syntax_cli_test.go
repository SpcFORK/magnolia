package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWebSyntaxCatCLI(t *testing.T) {
	cli := buildFixtureCLI(t)
	dir := t.TempDir()
	tests := []struct{ name, source, class string }{
		{"sample.HTML", `<p title="a & b">hi</p>`, `class="oak-tag"`},
		{"sample.xml", `<x a="1"/>`, `class="oak-attribute"`},
		{"sample.css", `/* a */ .x {color:red}`, `class="oak-comment"`},
	}
	for _, tc := range tests {
		path := filepath.Join(dir, tc.name)
		if err := os.WriteFile(path, []byte(tc.source), 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(cli, "--no-hints", "cat", path, "--html")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), tc.class) {
			t.Fatalf("%s: %v output %q", tc.name, err, out)
		}
	}
	cmd := exec.Command(cli, "--no-hints", "cat", "--stdin", "--lang", "html", "--html")
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(`<script>x & y</script>`)
	out, err := cmd.CombinedOutput()
	if err != nil || strings.Contains(string(out), `<script>`) || !strings.Contains(string(out), "&amp;") {
		t.Fatalf("stdin: %v %q", err, out)
	}
	cmd = exec.Command(cli, "--no-hints", "cat", "--lang", "bogus")
	cmd.Dir = dir
	if out, err = cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "--lang must be") {
		t.Fatalf("invalid language: %v %q", err, out)
	}
}
