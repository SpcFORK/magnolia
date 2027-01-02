package runtime

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

func TestRawMemoryRangeValidation(t *testing.T) {
	ctx := NewContext(".")
	// These are deliberately invalid integer addresses. A rejected range must
	// never be converted to an unsafe pointer or dereferenced.
	nearEnd := PointerValue(^uintptr(0) - 1)
	if _, err := ctx.oakMemRead([]Value{nearEnd, IntValue(4)}); err == nil || !strings.Contains(err.reason, "range exceeds") {
		t.Fatalf("wrapping read was not rejected: %v", err)
	}
	if _, err := ctx.oakMemWrite([]Value{nearEnd, MakeString("abcd")}); err == nil || !strings.Contains(err.reason, "range exceeds") {
		t.Fatalf("wrapping write was not rejected: %v", err)
	}
	if _, err := ctx.oakMemRead([]Value{IntValue(0), IntValue(0)}); err != nil {
		t.Fatalf("zero-length read changed: %v", err)
	}
	if got, err := ctx.oakMemWrite([]Value{IntValue(0), MakeString("")}); err != nil || got != IntValue(0) {
		t.Fatalf("zero-length write changed: %v, %v", got, err)
	}
	if rawMemoryRangeOK(^uintptr(0)-1, 4) || !rawMemoryRangeOK(1, 1) {
		t.Fatal("range arithmetic is incorrect")
	}
	if strconv.IntSize == 32 {
		if _, err := ctx.oakMemRead([]Value{IntValue(1), IntValue(1 << 31)}); err == nil || !strings.Contains(err.reason, "range exceeds") {
			t.Fatalf("oversize 32-bit read was not rejected: %v", err)
		}
		if _, err := ctx.oakMemRead([]Value{IntValue(math.MaxInt64), IntValue(1)}); err == nil || !strings.Contains(err.reason, "address exceeds") {
			t.Fatalf("unrepresentable read address was not rejected: %v", err)
		}
		if _, err := ctx.oakMemWrite([]Value{IntValue(math.MaxInt64), MakeString("a")}); err == nil || !strings.Contains(err.reason, "address exceeds") {
			t.Fatalf("unrepresentable write address was not rejected: %v", err)
		}
	}
}
