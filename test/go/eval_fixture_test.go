package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// The relocated value-only tests run a tagged test executable that invokes
// the production evaluation API without changing the shipped CLI.
var evalProbeOnce sync.Once
var evalProbeDir, evalProbeCLI string
var evalProbeErr error

func buildEvalProbe() {
	evalProbeDir, evalProbeErr = os.MkdirTemp("", "magnolia-eval-probe-")
	if evalProbeErr != nil {
		return
	}
	evalProbeCLI = filepath.Join(evalProbeDir, "magnolia-eval-probe")
	if runtime.GOOS == "windows" {
		evalProbeCLI += ".exe"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "build", "-tags=magnolia_testprobe", "-o", evalProbeCLI, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		evalProbeErr = fmt.Errorf("build evaluation probe: %w\n%s", err, out)
	}
}

type evalProbeValue string

func (v evalProbeValue) String() string { return string(v) }

func evalInstaller(t *testing.T, source string, bytecode bool) evalProbeValue {
	t.Helper()
	return evalFixture(t, source, bytecode, false)
}

func evalFixture(t *testing.T, source string, bytecode, rawString bool) evalProbeValue {
	t.Helper()
	evalProbeOnce.Do(buildEvalProbe)
	if evalProbeErr != nil {
		t.Fatal(evalProbeErr)
	}
	dir := t.TempDir()
	resultPath := filepath.Join(dir, "result")
	mode := "0"
	if bytecode {
		mode = "1"
	}
	budget := time.Minute
	if runtime.GOOS == "windows" {
		// Hosted Windows runners can be much slower to start the probe and
		// import native GUI modules. Keep a firm per-probe limit.
		budget = 2 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	cmd := exec.CommandContext(ctx, evalProbeCLI)
	cmd.Stdin = strings.NewReader(source)
	stringMode := "0"
	if rawString {
		stringMode = "1"
	}
	cmd.Env = append(os.Environ(), "MAGNOLIA_TEST_EVAL_PROBE=1", "MAGNOLIA_TEST_EVAL_ROOT="+dir,
		"MAGNOLIA_TEST_EVAL_BYTECODE="+mode, "MAGNOLIA_TEST_EVAL_STRING="+stringMode,
		"MAGNOLIA_TEST_EVAL_RESULT="+resultPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			t.Fatalf("evaluate bytecode=%v timed out: %v\n%s", bytecode, ctx.Err(), out)
		}
		t.Fatalf("evaluate bytecode=%v: %v\n%s", bytecode, err, out)
	}
	result, err := os.ReadFile(resultPath)
	if err != nil {
		t.Fatal(err)
	}
	return evalProbeValue(result)
}

func oakQuote(s string) string {
	return "'" + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), "'", `\'`) + "'"
}

func TestEvalFixtureProbeModes(t *testing.T) {
	for _, bytecode := range []bool{false, true} {
		got := evalInstaller(t, "print('program output')\n6 * 7", bytecode)
		if got.String() != "42" {
			t.Fatalf("bytecode=%v: got %q", bytecode, got)
		}
		raw := evalFixture(t, "'Magnolia \\'quoted\\''", bytecode, true)
		if raw.String() != "Magnolia 'quoted'" {
			t.Fatalf("bytecode=%v: raw string got %q", bytecode, raw)
		}
	}
}
