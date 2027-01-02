// Command runtime-tests runs the Go runtime white-box tests.
package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spcfork/magnolia/test/go/whitebox/harness"
)

func main() {
	if err := harness.Run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if status, ok := err.(*exec.ExitError); ok {
			os.Exit(status.ExitCode())
		}
		fmt.Fprintln(os.Stderr, "runtime tests:", err)
		os.Exit(1)
	}
}
