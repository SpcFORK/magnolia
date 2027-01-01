//go:build magnolia_testprobe

// The magnolia_testprobe build tag is solely for relocated integration tests.
// Normal Magnolia builds do not contain this entry point.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func init() {
	if os.Getenv("MAGNOLIA_TEST_EVAL_PROBE") != "1" {
		return
	}
	source, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx := NewContext(os.Getenv("MAGNOLIA_TEST_EVAL_ROOT"))
	ctx.LoadBuiltins()
	var result Value
	if os.Getenv("MAGNOLIA_TEST_EVAL_BYTECODE") == "1" {
		result, err = ctx.EvalBytecode(strings.NewReader(string(source)))
	} else {
		result, err = ctx.Eval(strings.NewReader(string(source)))
	}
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
