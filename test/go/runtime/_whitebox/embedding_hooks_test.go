package runtime

// embedding_hooks_test.go — P0b embedding surface: host print/input hooks and
// the instruction budget, exercised through the public Context API exactly as
// an embedding host would use them.

import (
	"strings"
	"testing"
)

func TestEmbeddingPrintHook(t *testing.T) {
	c := NewContextWithCwd()
	defer c.Wait()
	c.LoadBuiltins()
	var got []string
	c.SetPrintHook(func(b []byte) int {
		got = append(got, string(b))
		return len(b)
	})
	r := strings.NewReader("print('hello')\nprint('world')\n")
	if _, err := c.Eval(r); err != nil {
		t.Fatalf("eval: %v", err)
	}
	if len(got) != 2 || got[0] != "hello" || got[1] != "world" {
		t.Fatalf("print hook captured %q, want [hello world]", got)
	}
}

func TestEmbeddingInputHook(t *testing.T) {
	c := NewContextWithCwd()
	defer c.Wait()
	c.LoadBuiltins()
	lines := []string{"first", "second"}
	idx := 0
	c.SetInputHook(func() (string, bool) {
		if idx >= len(lines) {
			return "", false
		}
		s := lines[idx]
		idx++
		return s, true
	})
	var got []string
	c.SetPrintHook(func(b []byte) int {
		got = append(got, string(b))
		return len(b)
	})
	// input() returns {type: :error/:data, data: ...}; concat the data fields
	r := strings.NewReader("a := input()\nb := input()\nprint(a.data + '|' + b.data)\n")
	if _, err := c.Eval(r); err != nil {
		t.Fatalf("eval: %v", err)
	}
	if len(got) != 1 || got[0] != "first|second" {
		t.Fatalf("input hook fed %q, want [first|second]", got)
	}
	// EOF path: third input() surfaces the standard error object
	idx = len(lines)
	r2 := strings.NewReader("z := input()\nprint(string(z.type))\n")
	if _, err := c.Eval(r2); err != nil {
		t.Fatalf("eval2: %v", err)
	}
	if len(got) != 2 || got[1] != "error" {
		t.Fatalf("EOF surfaced as %q, want [error]", got)
	}
}

func TestEmbeddingStepBudget(t *testing.T) {
	c := NewContextWithCwd()
	defer c.Wait()
	c.LoadBuiltins()
	c.SetStepBudget(500)
	r := strings.NewReader("fn loop(n) loop(n + 1)\nloop(0)\n")
	_, err := c.Eval(r)
	if err == nil {
		t.Fatal("expected runaway recursion to abort with the budget error")
	}
	if !strings.Contains(err.Error(), "instruction budget exceeded") {
		t.Fatalf("wrong error: %v", err)
	}
	// the counter resets per SetStepBudget call: the same context runs a
	// fresh bounded program afterwards
	c.SetStepBudget(1000000)
	r2 := strings.NewReader("1 + 1\n")
	if _, err := c.Eval(r2); err != nil {
		t.Fatalf("post-reset eval: %v", err)
	}
	// a generous budget does not hamper ordinary programs
	c.SetStepBudget(0)
	r3 := strings.NewReader("x := 0\nx <- x + 1\nx <- x + 1\nprint(string(x))\n")
	var got []string
	c.SetPrintHook(func(b []byte) int {
		got = append(got, string(b))
		return len(b)
	})
	if _, err := c.Eval(r3); err != nil {
		t.Fatalf("unbounded eval: %v", err)
	}
	if len(got) != 1 || got[0] != "2" {
		t.Fatalf("unbounded program printed %q, want [2]", got)
	}
}
