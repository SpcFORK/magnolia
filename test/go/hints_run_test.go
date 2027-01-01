package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunHintsDiagnostics(t *testing.T) {
	cli := buildFixtureCLI(t)
	entry := filepath.Join(t.TempDir(), "hint's program.oak")
	source := "fn twice(x) { x + 1 }\nprint(string(twice(2)) + '\\n')\n"
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	for _, vm := range []bool{false, true} {
		for _, disabled := range []bool{false, true} {
			args := []string{}
			if disabled {
				args = append(args, "--no-hints")
			}
			if vm {
				args = append(args, "-b")
			}
			args = append(args, entry)
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			cmd := exec.CommandContext(ctx, cli, args...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			cancel()
			if err != nil || stdout.String() != "3\n" {
				t.Fatalf("vm=%v disabled=%v: stdout=%q stderr=%q err=%v", vm, disabled, stdout.String(), stderr.String(), err)
			}
			if disabled && stderr.Len() != 0 {
				t.Fatalf("vm=%v: disabled hints wrote stderr: %q", vm, stderr.String())
			}
			if !disabled && (!strings.Contains(stderr.String(), "[fn-brace]") || !strings.HasSuffix(stderr.String(), "\n")) {
				t.Fatalf("vm=%v: missing or unterminated hint: %q", vm, stderr.String())
			}
		}
	}
	large := filepath.Join(t.TempDir(), "large.oak")
	largeSource := strings.Repeat("// filler\n", 7000) + "print('large')\n"
	if err := os.WriteFile(large, []byte(largeSource), 0600); err != nil {
		t.Fatal(err)
	}
	for _, vm := range []bool{false, true} {
		args := []string{}
		if vm {
			args = append(args, "-b")
		}
		args = append(args, large)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		cmd := exec.CommandContext(ctx, cli, args...)
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		cancel()
		if err != nil || stdout.String() != "large" || !strings.Contains(stderr.String(), "automatic scan skipped") {
			t.Fatalf("large vm=%v: stdout=%q stderr=%q err=%v", vm, stdout.String(), stderr.String(), err)
		}
	}
}
