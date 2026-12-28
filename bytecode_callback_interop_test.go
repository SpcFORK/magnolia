package main

import (
	"strings"
	"testing"
)

func TestBytecodeBridgedCallbackReentrantAndRetained(t *testing.T) {
	const src = `std := import('std')
fn nested(n) if n = 0 { true -> 10, _ -> std.map([n - 1], nested).0 + 1 }
fn makeCounter(start) {
 state := { n: start }
 fn cb(x) { state.n <- state.n + x, state.n }
 cb
}
cb := makeCounter(10)
[nested(4), std.map([1, 2], cb), std.map([3], cb), nested(2)]`
	for _, bytecode := range []bool{false, true} {
		ctx := NewContext(t.TempDir())
		ctx.LoadBuiltins()
		var result Value
		var err error
		if bytecode {
			result, err = ctx.EvalBytecode(strings.NewReader(src))
		} else {
			result, err = ctx.Eval(strings.NewReader(src))
		}
		if err != nil {
			t.Fatalf("bytecode=%v: %v", bytecode, err)
		}
		if got := result.String(); got != "[14, [11, 13], [16], 12]" {
			t.Fatalf("bytecode=%v: got %s", bytecode, got)
		}
	}
}

func TestBytecodeBridgedCallbackSmallSlabFallback(t *testing.T) {
	const src = `std := import('std')
fn deep(n) if n = 0 { true -> 0, _ -> 1 + deep(n - 1) }
std.map([1100, 1101], deep)`
	ctx := NewContext(t.TempDir())
	ctx.LoadBuiltins()
	got, err := ctx.EvalBytecode(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "[1100, 1101]" {
		t.Fatalf("unexpected result: %s", got)
	}
}

func TestBytecodeBridgedCallbackEscapingClosures(t *testing.T) {
	const src = `std := import('std')
fn maker(n) fn() n
fns := std.map([4, 8], maker)
[fns.0(), fns.1()]`
	ctx := NewContext(t.TempDir())
	ctx.LoadBuiltins()
	got, err := ctx.EvalBytecode(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "[4, 8]" {
		t.Fatalf("unexpected result: %s", got)
	}
}

func TestBytecodeBridgedCallbackReentrantWithDispatchTrace(t *testing.T) {
	previous := traceDispatchEnabled
	traceDispatchEnabled = true
	defer func() { traceDispatchEnabled = previous }()
	ctx := NewContext(t.TempDir())
	ctx.LoadBuiltins()
	result, err := ctx.EvalBytecode(strings.NewReader(`std := import('std')
fn nested(n) if n = 0 { true -> 10, _ -> std.map([n - 1], nested).0 + 1 }
nested(4)`))
	if err != nil {
		t.Fatal(err)
	}
	if result.String() != "14" {
		t.Fatalf("unexpected result: %s", result)
	}
}
