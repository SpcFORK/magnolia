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

// A non-boolean predicate must fail rather than being treated as truthy or
// silently converted by the quantifier's branch. Test both interpreters.
func TestStdQuantifierRejectsNonBoolean(t *testing.T) {
	evalProbeOnce.Do(buildEvalProbe)
	if evalProbeErr != nil {
		t.Fatal(evalProbeErr)
	}
	for _, name := range []string{"some", "every"} {
		for _, mode := range []string{"0", "1"} {
			t.Run(name+"/bytecode="+mode, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()
				cmd := exec.CommandContext(ctx, evalProbeCLI)
				cmd.Stdin = strings.NewReader("import('std')." + name + "([1], fn(x) x)")
				cmd.Env = append(os.Environ(), "MAGNOLIA_TEST_EVAL_PROBE=1", "MAGNOLIA_TEST_EVAL_ROOT="+t.TempDir(),
					"MAGNOLIA_TEST_EVAL_BYTECODE="+mode, "MAGNOLIA_TEST_EVAL_RESULT="+filepath.Join(t.TempDir(), "result"))
				out, err := cmd.CombinedOutput()
				if ctx.Err() != nil || err == nil || !strings.Contains(string(out), "incompatible values") {
					t.Fatalf("expected boolean type error; err=%v output=%s", err, out)
				}
			})
		}
	}
}
