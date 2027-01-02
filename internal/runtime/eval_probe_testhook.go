//go:build magnolia_testprobe

// The magnolia_testprobe build tag is solely for relocated integration tests.
// Normal Magnolia builds do not contain this entry point.
package runtime

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

func runTestProbe() {
	if os.Getenv("MAGNOLIA_TEST_EVAL_PROBE") != "1" {
		return
	}
	source, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// If an isolated evaluation stalls, report its phase and main-goroutine
	// stack before the parent test's bounded timeout terminates this process.
	var phase atomic.Value
	phase.Store("initializing")
	watchdog := time.AfterFunc(50*time.Second, func() {
		buf := make([]byte, 1<<20)
		n := runtime.Stack(buf, true)
		mainStack := "main goroutine not found"
		for _, stack := range strings.Split(string(buf[:n]), "\n\n") {
			if strings.HasPrefix(stack, "goroutine 1 [") {
				mainStack = stack
				break
			}
		}
		fmt.Fprintf(os.Stderr, "evaluation probe still running during %s\n%s\n", phase.Load(), mainStack)
	})
	defer watchdog.Stop()
	ctx := NewContext(os.Getenv("MAGNOLIA_TEST_EVAL_ROOT"))
	ctx.LoadBuiltins()
	phase.Store("evaluation")
	var result Value
	if os.Getenv("MAGNOLIA_TEST_EVAL_BYTECODE") == "1" {
		result, err = ctx.EvalBytecode(strings.NewReader(string(source)))
	} else {
		result, err = ctx.Eval(strings.NewReader(string(source)))
	}
	phase.Store("waiting for workers")
	ctx.Wait()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	output := result.String()
	if os.Getenv("MAGNOLIA_TEST_EVAL_STRING") == "1" {
		value, ok := result.(*StringValue)
		if !ok {
			fmt.Fprintf(os.Stderr, "expected string result, got %T\n", result)
			os.Exit(1)
		}
		output = string(*value)
	}
	if err = os.WriteFile(os.Getenv("MAGNOLIA_TEST_EVAL_RESULT"), []byte(output), 0600); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}
