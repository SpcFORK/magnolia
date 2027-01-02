package runtime

import (
	"fmt"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()

	original := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create stderr pipe: %v", err)
	}

	os.Stderr = w
	defer func() {
		os.Stderr = original
	}()

	fn()

	if err := w.Close(); err != nil {
		t.Fatalf("failed to close write pipe: %v", err)
	}
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("failed to read captured stderr: %v", err)
	}
	return string(data)
}

func TestDefaultErrorConfig(t *testing.T) {
	config := DefaultErrorConfig()
	// v2: color defaults to TTY detection — redirected stderr (tests, CI,
	// logs) must stay free of escape sequences.
	if config.UseColor != stderrIsTerminal() {
		t.Fatalf("UseColor default must track stderrIsTerminal(), got %v (tty=%v)", config.UseColor, stderrIsTerminal())
	}
	if !config.ShowContext {
		t.Fatalf("expected ShowContext to default to true")
	}
	if config.ContextLines != 2 {
		t.Fatalf("expected ContextLines to be 2, got %d", config.ContextLines)
	}
	if !config.ShowStackTrace {
		t.Fatalf("expected ShowStackTrace to default to true")
	}
}

func TestFormatError(t *testing.T) {
	if got := FormatError(nil); got != "" {
		t.Fatalf("expected empty string for nil error, got %q", got)
	}

	pe := parseError{
		reason: "unexpected token",
		pos: pos{
			fileName: "sample.oak",
			line:     3,
			col:      7,
		},
	}
	if got := FormatError(pe); got != "Parse Error in sample.oak at [3:7]: unexpected token" {
		t.Fatalf("unexpected parse error format: %q", got)
	}

	re := &runtimeError{
		reason: "bad call",
		pos: pos{
			line: 9,
			col:  2,
		},
		stackTrace: []stackEntry{
			{name: "outer", pos: pos{line: 1, col: 1}},
			{name: "", pos: pos{line: 2, col: 5}},
		},
	}
	formatted := FormatError(re)
	if !strings.Contains(formatted, "Runtime Error at [9:2]: bad call") {
		t.Fatalf("unexpected runtime error header: %q", formatted)
	}
	if !strings.Contains(formatted, "in fn outer [1:1]") {
		t.Fatalf("missing named stack entry: %q", formatted)
	}
	if !strings.Contains(formatted, "in anonymous fn [2:5]") {
		t.Fatalf("missing anonymous stack entry: %q", formatted)
	}

	generic := errors.New("plain failure")
	if got := FormatError(generic); got != "plain failure" {
		t.Fatalf("unexpected generic error format: %q", got)
	}
}

func TestDisplayError_Generic(t *testing.T) {
	output := captureStderr(t, func() {
		DisplayError(errors.New("generic boom"), ErrorDisplayConfig{UseColor: false})
	})

	if !strings.Contains(output, "generic boom") {
		t.Fatalf("expected generic error output, got: %q", output)
	}
}

func TestDisplayError_Nil(t *testing.T) {
	output := captureStderr(t, func() {
		DisplayError(nil, ErrorDisplayConfig{UseColor: false})
	})
	if output != "" {
		t.Fatalf("expected no output for nil error, got: %q", output)
	}
}

func TestDisplayError_ParseWithContext(t *testing.T) {
	tmpDir := t.TempDir()
	fileName := filepath.Join(tmpDir, "program.oak")
	content := "line 1\nline two\nline 3\n"
	if err := os.WriteFile(fileName, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	parseErr := parseError{
		reason: "expected expression",
		pos: pos{
			fileName: fileName,
			line:     2,
			col:      5,
		},
	}

	output := captureStderr(t, func() {
		DisplayError(parseErr, ErrorDisplayConfig{
			UseColor:     false,
			ShowContext:  true,
			ContextLines: 1,
		})
	})

	if !strings.Contains(output, "Parse Error") {
		t.Fatalf("missing parse header: %q", output)
	}
	if !strings.Contains(output, "expected expression") {
		t.Fatalf("missing parse reason: %q", output)
	}
	if !strings.Contains(output, "Context:") {
		t.Fatalf("missing source context block: %q", output)
	}
	if !strings.Contains(output, "line two") {
		t.Fatalf("missing highlighted source line: %q", output)
	}
	if !strings.Contains(output, "^") {
		t.Fatalf("missing error pointer: %q", output)
	}
}

func TestDisplayError_RuntimeWithStackTrace(t *testing.T) {
	err := &runtimeError{
		reason: "division by zero",
		pos: pos{
			line: 4,
			col:  11,
		},
		stackTrace: []stackEntry{{name: "compute", pos: pos{line: 1, col: 1}}},
	}

	output := captureStderr(t, func() {
		DisplayError(err, ErrorDisplayConfig{
			UseColor:       false,
			ShowContext:    false,
			ShowStackTrace: true,
		})
	})

	if !strings.Contains(output, "Runtime Error") {
		t.Fatalf("missing runtime header: %q", output)
	}
	if !strings.Contains(output, "division by zero") {
		t.Fatalf("missing runtime reason: %q", output)
	}
	if !strings.Contains(output, "Stack Trace") {
		t.Fatalf("missing stack trace header: %q", output)
	}
	if !strings.Contains(output, "in fn compute [1:1]") {
		t.Fatalf("missing stack trace entry: %q", output)
	}
}

func TestDisplayError_RuntimeWithoutStackTrace(t *testing.T) {
	err := &runtimeError{
		reason: "overflow",
		pos: pos{
			line: 1,
			col:  1,
		},
		stackTrace: []stackEntry{{name: "f", pos: pos{line: 1, col: 1}}},
	}

	output := captureStderr(t, func() {
		DisplayError(err, ErrorDisplayConfig{
			UseColor:       false,
			ShowContext:    false,
			ShowStackTrace: false,
		})
	})

	if strings.Contains(output, "Stack Trace") {
		t.Fatalf("did not expect stack trace block when disabled: %q", output)
	}
}

func TestDisplayError_ParseWithoutFileContext(t *testing.T) {
	parseErr := parseError{
		reason: "missing close brace",
		pos: pos{
			line: 5,
			col:  3,
		},
	}

	output := captureStderr(t, func() {
		DisplayError(parseErr, ErrorDisplayConfig{UseColor: false, ShowContext: true})
	})

	if strings.Contains(output, "Context:") {
		t.Fatalf("did not expect context when file name is empty: %q", output)
	}
}

func TestDisplaySourceContext_FileMissing(t *testing.T) {
	var buf strings.Builder
	displaySourceContext(&buf, "definitely-missing-file.oak", 1, 1, ErrorDisplayConfig{UseColor: false, ShowContext: true, ContextLines: 1})

	if buf.Len() != 0 {
		t.Fatalf("expected no output for missing context file, got: %q", buf.String())
	}
}

// ---- v2 refinements ----

func TestTruncateReason(t *testing.T) {
	small := strings.Repeat("x", 500)
	if got := truncateReason(small); got != small {
		t.Fatalf("short reasons must pass through untouched")
	}
	giant := strings.Repeat("y", 200000)
	got := truncateReason(giant)
	if !strings.Contains(got, "truncated") {
		t.Fatalf("giant reasons must be summarized, got %d chars", len(got))
	}
	runes := []rune(got)
	if len(runes) > maxReasonChars+200 {
		t.Fatalf("truncated reason still too large: %d runes", len(runes))
	}
	if !strings.Contains(got, "+198800 chars truncated") {
		t.Fatalf("truncation note must state the cut size: %q", got[len(got)-80:])
	}
}

func TestClassifyError(t *testing.T) {
	cases := []struct{ kind, reason, want string }{
		{"", "Unexpected token x, expected comma", "parse"},
		{"", "Parse error at [3:1]: bad", "parse"},
		{"", "Could not open markerx (.oak, .ok)", "io"},
		{"", "? is not a function and cannot be called", "type"},
		{"", "BEAM reduction budget exceeded", "domain"},
		{"", "index out of bounds: 5", "index"},
		{"", "modulo by zero", "math"},
		{"io", "anything at all", "io"},
		{"", "a perfectly unique message", ""},
	}
	for _, c := range cases {
		if got := classifyError(c.kind, c.reason); got != c.want {
			t.Errorf("classifyError(%q, %q) = %q, want %q", c.kind, c.reason, got, c.want)
		}
	}
}

func TestDisplayError_LibContext(t *testing.T) {
	// '(lib:NAME)' synthetic files must render context from the embedded
	// stdlib registry — previously lib errors lost their source excerpt.
	rerr := &runtimeError{
		reason: "synthetic lib failure",
		pos:    pos{fileName: "(lib:math)", line: 13, col: 12},
	}
	output := captureStderr(t, func() {
		DisplayError(rerr, ErrorDisplayConfig{UseColor: false, ShowContext: true, ContextLines: 1})
	})
	if !strings.Contains(output, "Context:") {
		t.Fatalf("expected embedded-lib context for (lib:math): %q", output)
	}
	if !strings.Contains(output, "   13") {
		t.Fatalf("expected the error line number in the context: %q", output)
	}
}

func TestDisplayError_StackCollapse(t *testing.T) {
	trace := make([]stackEntry, 40)
	for i := range trace {
		trace[i] = stackEntry{name: "sub", pos: pos{line: 256, col: 2}}
	}
	rerr := &runtimeError{
		reason:     "recursion depth exceeded",
		pos:        pos{line: 1, col: 1},
		stackTrace: trace,
	}
	output := captureStderr(t, func() {
		DisplayError(rerr, ErrorDisplayConfig{UseColor: false, ShowStackTrace: true})
	})
	if !strings.Contains(output, "×40") {
		t.Fatalf("expected consecutive recursion collapsed to ×40: %q", output)
	}
	if strings.Count(output, "in fn sub") > 2 {
		t.Fatalf("expected one collapsed line for 40 identical frames: %q", output)
	}
}

func TestDisplayError_StackDepthCap(t *testing.T) {
	trace := make([]stackEntry, 40)
	for i := range trace {
		trace[i] = stackEntry{name: fmt.Sprintf("fn%d", i), pos: pos{line: i + 1, col: 1}}
	}
	rerr := &runtimeError{
		reason:     "deep chain",
		pos:        pos{line: 1, col: 1},
		stackTrace: trace,
	}
	output := captureStderr(t, func() {
		DisplayError(rerr, ErrorDisplayConfig{UseColor: false, ShowStackTrace: true})
	})
	if !strings.Contains(output, "deeper frames elided") {
		t.Fatalf("expected depth cap note: %q", output)
	}
}

func TestDisplayError_ReasonContinuationIndented(t *testing.T) {
	rerr := &runtimeError{
		reason: "multi line\nreason",
		pos:    pos{line: 1, col: 1},
	}
	output := captureStderr(t, func() {
		DisplayError(rerr, ErrorDisplayConfig{UseColor: false, ShowContext: false})
	})
	if !strings.Contains(output, "│   reason") {
		t.Fatalf("expected continuation lines indented inside the box: %q", output)
	}
}

func TestDisplayError_KindBadge(t *testing.T) {
	rerr := &runtimeError{
		reason: "Could not open the config",
		pos:    pos{line: 1, col: 1},
		kind:   "network",
	}
	output := captureStderr(t, func() {
		DisplayError(rerr, ErrorDisplayConfig{UseColor: false, ShowContext: false, ShowStackTrace: false})
	})
	if !strings.Contains(output, "Runtime Error [network]") {
		t.Fatalf("expected explicit kind badge in the header: %q", output)
	}
}

func TestDisplaySourceContext_EOFClamp(t *testing.T) {
	f := filepath.Join(t.TempDir(), "unterminated.oak")
	if err := os.WriteFile(f, []byte("x := if {\ny := 2\n"), 0644); err != nil {
		t.Fatal(err)
	}
	var buf strings.Builder
	displaySourceContext(&buf, f, 0, 0, ErrorDisplayConfig{UseColor: false, ContextLines: 1})
	out := buf.String()
	// line 0 (EOF) clamps to the last meaningful line and points past it
	if !strings.Contains(out, "   2 │ y := 2") {
		t.Fatalf("expected clamped EOF context at line 2: %q", out)
	}
	if !strings.Contains(out, "^") {
		t.Fatalf("expected an end-of-line caret at EOF: %q", out)
	}
}

func TestBackfillErrorFile(t *testing.T) {
	pe := parseError{reason: "boom"}
	got := backfillErrorFile(pe, "run.oak")
	if got.(parseError).pos.fileName != "run.oak" {
		t.Fatalf("parseError file not backfilled")
	}
	re := &runtimeError{reason: "boom"}
	got = backfillErrorFile(re, "(stdin)")
	if got.(*runtimeError).pos.fileName != "(stdin)" {
		t.Fatalf("runtimeError file not backfilled")
	}
	named := parseError{reason: "boom", pos: pos{fileName: "keep.oak"}}
	if got := backfillErrorFile(named, "other.oak"); got.(parseError).pos.fileName != "keep.oak" {
		t.Fatalf("existing file names must be preserved")
	}
}
