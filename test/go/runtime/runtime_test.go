package runtimetests

import (
	"flag"
	"os"
	"testing"

	"github.com/spcfork/magnolia/test/go/whitebox/harness"
)

// This package keeps the white-box suite included in ordinary go test ./...
// while compiling the test files in the actual runtime package.
func TestRuntimeWhiteBox(t *testing.T) {
	args := []string{"-count=1"}
	if testing.Short() {
		args = append(args, "-short")
	}
	if testing.Verbose() {
		args = append(args, "-v")
	}
	if raceEnabled {
		args = append(args, "-race")
	}
	for _, name := range []string{"timeout", "parallel", "cpu", "failfast"} {
		if f := flag.Lookup("test." + name); f != nil && f.Value.String() != "" {
			args = append(args, "-"+name+"="+f.Value.String())
		}
	}
	if err := harness.Run(args, os.Stdout, os.Stderr); err != nil {
		t.Fatalf("runtime white-box suite: %v", err)
	}
}
