// Command package-tests runs a production package's separated Go tests.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spcfork/magnolia/test/go/whitebox/harness"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./test/go/packages/cmd <package> [go test flags]")
		os.Exit(2)
	}
	pkg := strings.TrimPrefix(os.Args[1], "./")
	if err := harness.RunPackage(pkg, os.Args[2:], os.Stdout, os.Stderr); err != nil {
		if status, ok := err.(*exec.ExitError); ok {
			os.Exit(status.ExitCode())
		}
		fmt.Fprintln(os.Stderr, "package tests:", err)
		os.Exit(1)
	}
}
