package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestFailureAnnotationIncludesEscapedTestOutput(t *testing.T) {
	var out bytes.Buffer
	r := newReporter(&out)
	r.handle(event{Action: "output", Package: "example/pkg", Test: "TestFail", Output: "::warning::untrusted%\nexpected 1, got 2\n"})
	r.handle(event{Action: "fail", Package: "example/pkg", Test: "TestFail"})
	text := out.String()
	for _, want := range []string{"> ::warning::untrusted%", "::error title=Go test failure::example/pkg / TestFail", "%25", "%0Aexpected 1, got 2"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in %q", want, text)
		}
	}
	if strings.Contains(text, "\n::warning::untrusted") {
		t.Fatal("untrusted output became an Actions command")
	}
}

func TestLongFailureAnnotationRetainsBothEnds(t *testing.T) {
	var out bytes.Buffer
	r := newReporter(&out)
	r.handle(event{Action: "output", Package: "p", Test: "bad", Output: "FIRST " + strings.Repeat("x", 4000) + " LAST\n"})
	r.handle(event{Action: "fail", Package: "p", Test: "bad"})
	annotation := out.String()[strings.Index(out.String(), "::error title="):]
	for _, want := range []string{"FIRST ", "[...long line truncated...]", " LAST"} {
		if !strings.Contains(annotation, want) {
			t.Fatalf("annotation missing %q: %q", want, annotation)
		}
	}
	if len(annotation) > 2200 {
		t.Fatalf("annotation unbounded: %d bytes", len(annotation))
	}
}

func TestGeneratedSourceDoesNotHideException(t *testing.T) {
	var out bytes.Buffer
	r := newReporter(&out)
	output := "    macro_test.go:77: generated JavaScript failed\n" + strings.Repeat("x", 100000) + "\n" + strings.Repeat(" ", 10000) + "^\nReferenceError: missingHelper is not defined\n    at generated.js:1:10000\n"
	r.handle(event{Action: "output", Package: "p", Test: "TestMacro", Output: output})
	r.handle(event{Action: "fail", Package: "p", Test: "TestMacro"})
	text := out.String()
	annotation := text[strings.Index(text, "::error title="):]
	for _, want := range []string{"generated JavaScript failed", "[...long line truncated...]", "ReferenceError: missingHelper is not defined", "generated.js:1:10000"} {
		if !strings.Contains(annotation, want) {
			t.Fatalf("annotation missing %q: %s", want, annotation)
		}
	}
	if len(annotation) > 6500 {
		t.Fatalf("annotation unbounded: %d bytes", len(annotation))
	}
}

func TestPassClearsOutputAndFailuresAreBounded(t *testing.T) {
	var out bytes.Buffer
	r := newReporter(&out)
	r.handle(event{Action: "output", Package: "p", Test: "ok", Output: "secret old output\n"})
	r.handle(event{Action: "pass", Package: "p", Test: "ok"})
	if len(r.tails) != 0 {
		t.Fatalf("retained passed test: %v", r.tails)
	}
	for i := 0; i < 35; i++ {
		r.handle(event{Action: "fail", Package: "p", Test: "bad"})
	}
	if got := strings.Count(out.String(), "::error title="); got != 30 {
		t.Fatalf("got %d annotations", got)
	}
}

func TestPackageFailureReportsUnfinishedTests(t *testing.T) {
	var out bytes.Buffer
	r := newReporter(&out)
	r.handle(event{Action: "run", Package: "p", Test: "TestStalled/sub%"})
	r.handle(event{Action: "run", Package: "p", Test: "TestPassed"})
	r.handle(event{Action: "pass", Package: "p", Test: "TestPassed"})
	r.handle(event{Action: "run", Package: "other", Test: "TestOther"})
	r.handle(event{Action: "output", Package: "p", Output: "panic: test timed out\n"})
	r.handle(event{Action: "fail", Package: "p"})
	text := out.String()
	if !strings.Contains(text, "Tests still active (1): TestStalled/sub%25") || strings.Contains(text, "TestPassed") || strings.Contains(text, "TestOther") {
		t.Fatalf("wrong active tests: %q", text)
	}
	if _, ok := r.active["p"]; ok {
		t.Fatal("failed package retained active tests")
	}
	if !r.active["other"]["TestOther"] {
		t.Fatal("other package's active tests were discarded")
	}
}

func TestPackageTimeoutRetainsStackStart(t *testing.T) {
	var out bytes.Buffer
	r := newReporter(&out)
	r.handle(event{Action: "run", Package: "p", Test: "TestStalled"})
	r.handle(event{Action: "output", Package: "p", Output: "panic: test timed out\ngoroutine 19 [running]:\nactiveOperation()\n"})
	for i := 0; i < 100; i++ {
		r.handle(event{Action: "output", Package: "p", Output: "outer caller\n"})
	}
	r.handle(event{Action: "fail", Package: "p"})
	annotation := out.String()[strings.Index(out.String(), "::error title="):]
	if !strings.Contains(annotation, "activeOperation()") || !strings.Contains(annotation, "TestStalled") {
		t.Fatalf("missing timeout stack start: %q", annotation)
	}
	if len(r.timeoutHead) != 0 {
		t.Fatal("timeout details retained after failure")
	}
}

func TestStderrTailIsBoundedAndSanitized(t *testing.T) {
	var out bytes.Buffer
	writer := &stderrTail{out: &out}
	text := strings.Repeat("x", 9000) + "\n::error::unsafe\r\n"
	if _, err := writer.Write([]byte(text)); err != nil {
		t.Fatal(err)
	}
	if len(writer.last) > 8192 {
		t.Fatalf("retained %d bytes", len(writer.last))
	}
	if strings.Contains(out.String(), "\n::error::") || strings.Contains(out.String(), "\r") {
		t.Fatalf("unsafe output: %q", out.String())
	}
}

func TestModes(t *testing.T) {
	short, err := testArgs("short")
	if err != nil || !strings.Contains(strings.Join(short, " "), "-short") {
		t.Fatalf("short mode: %v %v", short, err)
	}
	full, err := testArgs("full")
	if err != nil || strings.Contains(strings.Join(full, " "), "-short") || !strings.Contains(strings.Join(full, " "), "-timeout 35m") {
		t.Fatalf("full mode: %v %v", full, err)
	}
	presenter, err := testArgs("gui-presenter")
	if err != nil || !strings.Contains(strings.Join(presenter, " "), "-json") || !strings.Contains(strings.Join(presenter, " "), "^TestGUIWin32PresenterFrames$") {
		t.Fatalf("presenter mode: %v %v", presenter, err)
	}
	renderer, err := testArgs("gui-renderer")
	if err != nil || !strings.Contains(strings.Join(renderer, " "), "-json") || !strings.Contains(strings.Join(renderer, " "), "^TestGUIRenderer") {
		t.Fatalf("renderer mode: %v %v", renderer, err)
	}
	for _, mode := range []string{"gui-portable", "installer-parity"} {
		args, err := testArgs(mode)
		if err != nil || !strings.Contains(strings.Join(args, " "), "-json") || !strings.Contains(strings.Join(args, " "), "-timeout=4m") {
			t.Fatalf("%s mode: %v %v", mode, args, err)
		}
	}
	if _, err := testArgs("anything else"); err == nil {
		t.Fatal("invalid mode accepted")
	}
}
