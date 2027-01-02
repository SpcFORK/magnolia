package packagetests

import (
	"flag"
	"os"
	"testing"

	"github.com/spcfork/magnolia/test/go/whitebox/harness"
)

// Keep the separated white-box suites in ordinary go test ./... runs.
func TestWhiteBoxPackages(t *testing.T) {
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
	for _, pkg := range harness.Packages() {
		if pkg == "internal/runtime" {
			continue // The independent runtime package has its own test wrapper.
		}
		t.Run(pkg, func(t *testing.T) {
			t.Parallel()
			if err := harness.RunPackage(pkg, args, os.Stdout, os.Stderr); err != nil {
				t.Fatalf("white-box suite %s: %v", pkg, err)
			}
		})
	}
}
