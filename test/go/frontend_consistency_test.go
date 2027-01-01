package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// This is a compatibility guard, not evidence that the native and Oak
// frontends are already one implementation. Only fixed, side-effect-free
// programs are evaluated; acceptance alone cannot prove AST equivalence.
func TestFrontendCompatibilitySamples(t *testing.T) {
	cases := []struct {
		name, source, result string
	}{
		{"precedence", "1 + 2 * 3", "7"},
		{"function", "fn twice(x) x * 2\ntwice(21)", "42"},
		{"collection", "v := [4, 7, 9]\nv.1 + 2", "9"},
		{"object", "x := {value: 42}\nx.value", "42"},
		{"class", "cs Box(x) { value: x }\nBox(42).value", "42"},
		{"unicode-string", "'é' = 'é'", "true"},
		{"escape", "'a\\nb' = 'a\\nb'", "true"},
		{"comments", "a := 40 // comment\na + 2", "42"},
		{"macro", "mc double(n) string(n * 2)\ndouble(21)", "42"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, bytecode := range []bool{false, true} {
				// Check the public Oak syntax API independently of runtime
				// execution, including the AST-only macro declaration shape.
				gate := "type(import('syntax').parse(" + oakQuote(tc.source) + ")) = :list"
				if got := evalInstaller(t, gate, bytecode).String(); got != "true" {
					t.Fatalf("bytecode=%v Oak parser rejected valid source: %s", bytecode, got)
				}
				if got := evalInstaller(t, tc.source, bytecode).String(); got != tc.result {
					t.Fatalf("bytecode=%v got %q, want %q", bytecode, got, tc.result)
				}
			}
		})
	}
}

func TestFrontendRejectsIncompleteAssignment(t *testing.T) {
	const source = "value :="
	for _, bytecode := range []bool{false, true} {
		gate := "p := import('syntax').parse(" + oakQuote(source) + ")\n" +
			"if type(p) = :object { true -> p.type = :error, _ -> false }"
		if got := evalInstaller(t, gate, bytecode).String(); got != "true" {
			t.Fatalf("bytecode=%v Oak parser did not reject source: %s", bytecode, got)
		}
		evalProbeOnce.Do(buildEvalProbe)
		if evalProbeErr != nil {
			t.Fatal(evalProbeErr)
		}
		result := filepath.Join(t.TempDir(), "result")
		mode := "0"
		if bytecode {
			mode = "1"
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		cmd := exec.CommandContext(ctx, evalProbeCLI)
		cmd.Stdin = strings.NewReader(source)
		cmd.Env = append(os.Environ(), "MAGNOLIA_TEST_EVAL_PROBE=1", "MAGNOLIA_TEST_EVAL_ROOT="+t.TempDir(),
			"MAGNOLIA_TEST_EVAL_BYTECODE="+mode, "MAGNOLIA_TEST_EVAL_RESULT="+result)
		out, err := cmd.CombinedOutput()
		contextErr := ctx.Err()
		cancel()
		if contextErr != nil || err == nil || !strings.Contains(string(out), "Unexpected") {
			t.Fatalf("bytecode=%v expected parse error, got err=%v output=%s", bytecode, err, out)
		}
	}
}
