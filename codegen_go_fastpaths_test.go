package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Compile a real bundle, not a copy of the runtime helpers. This also
// exercises one-expression block rendering and the assignment/push fallbacks.
func TestGoCodegenFastPaths(t *testing.T) {
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go compiler not on PATH")
	}
	dir := t.TempDir()
	run := func(cwd, cmd string, args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		c := exec.CommandContext(ctx, cmd, args...)
		c.Dir = cwd
		var stdout, stderr bytes.Buffer
		c.Stdout = &stdout
		c.Stderr = &stderr
		err := c.Run()
		if err != nil {
			t.Fatalf("%s %v: %v\nstdout:\n%s\nstderr:\n%s", cmd, args, err, stdout.String(), stderr.String())
		}
		// Diagnostics (the pre-run hints pass) go to stderr; assertions
		// compare program stdout only.
		return stdout.String()
	}
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	bin := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	run(".", goCmd, "build", "-o", bin, ".")
	write("case.oak", `
xs := []
fn appendOne() { xs << 3 }
fn local() { only := 7 }
fn emptyBlock() {}
fn identity(x) (x)
fn scopedArg() (identity(bound := 5))
appendOne()
keys := {}
keys.(0) <- 11
keys.(8191) <- 13
keys.(8192) <- 17
keys.(-1) <- 19
keys.('0') <- keys.(0) + 1
print('regress=' + string((identity(xs.(0))) + local() + keys.(0) + keys.(8191) + keys.(8192) + keys.(-1)))
print('empty=' + string(emptyBlock() = ?))
print('scope=' + string(scopedArg()))
`)
	want := run(".", bin, "-b", filepath.Join(dir, "case.oak"))
	if !strings.Contains(want, "regress=71") || !strings.Contains(want, "empty=true") || !strings.Contains(want, "scope=5") {
		t.Fatalf("unexpected interpreter oracle: %s", want)
	}
	run(".", bin, "build", "--entry", filepath.Join(dir, "case.oak"), "--output", filepath.Join(dir, "bundle.go"), "--go")
	write("go.mod", "module codegenregression\n\ngo 1.21\n")
	got := run(dir, goCmd, "run", "bundle.go")
	if got != want {
		t.Fatalf("bundle output %q differs from interpreter %q", got, want)
	}
	write("runtime_test.go", goFastPathRuntimeTests)
	run(dir, goCmd, "test", "-count=1", ".")
}

const goFastPathRuntimeTests = `package main
import (
    "math"
    "reflect"
    "strconv"
    "sync"
    "testing"
)
func TestEqualityMatchesDeepEqual(t *testing.T) {
    var typedNil *int
    values := []OakValue{nil, typedNil, 0, 1, -1, int64(0), int64(1),
        false, true, "", "0", "x", float64(0), math.NaN(),
        OakList(nil), __mgL(), __mgL(1, "x"),
        OakObject(nil), OakObject{}, OakObject{"a": __mgL(1)},
        OakFn(func(...OakValue) OakValue { return nil })}
    for _, a := range values {
        for _, b := range values {
            want := reflect.DeepEqual(a, b)
            // Oak numbers compare by value across int/float (native 0 = 0.0)
            if x, ok := a.(int); ok {
                if y, ok := b.(float64); ok {
                    want = float64(x) == y
                }
            }
            if x, ok := a.(float64); ok {
                if y, ok := b.(int); ok {
                    want = x == float64(y)
                }
            }
            // a nil-backed and an empty list (or object) are both the Oak
            // value [] ({}): Oak equality is by content, not Go representation
            if x, ok := a.(OakList); ok {
                if y, ok := b.(OakList); ok && len(x.S()) == 0 && len(y.S()) == 0 {
                    want = true
                }
            }
            // functions compare by reference: the single fn equals itself
            if _, ok := a.(OakFn); ok {
                if _, ok := b.(OakFn); ok {
                    want = true
                }
            }
            if x, ok := a.(OakObject); ok {
                if y, ok := b.(OakObject); ok && len(x) == 0 && len(y) == 0 {
                    want = true
                }
            }
            if got := __oak_eq(a, b); got != want {
                t.Fatalf("eq(%#v, %#v) = %v, want %v", a, b, got, want)
            }
        }
    }
}
func TestObjectKeyConversions(t *testing.T) {
    for _, key := range []OakValue{-8193, -1, 0, 1, 8191, 8192, 999999,
        int64(-1), int64(8192), int64(1)<<40, float64(1), "1", true, nil} {
        obj := OakObject{}
        __oak_setv(obj, key, "value")
        if obj[__as_oak_string(key)] != "value" || __oak_acc(obj, key) != "value" {
            t.Fatalf("key conversion changed for %T(%v): %v", key, key, obj)
        }
    }
    obj := OakObject{}
    __oak_setv(obj, 1, "one")
    if __oak_acc(obj, "1") != "one" { t.Fatal("int/string key alias lost") }
    __oak_setv(obj, "1", nil)
    if __oak_acc(obj, 1) != nil { t.Fatal("null write lost") }
    if got := testing.AllocsPerRun(100, func() { _ = mgIntStr(4096) }); got != 0 {
        t.Fatalf("cached integer key allocates: %v", got)
    }
}
// Can also be run with go test -race in the generated temporary module.
// Each goroutine owns its object; only the immutable key table is shared.
func TestConcurrentIntegerKeys(t *testing.T) {
    var wg sync.WaitGroup
    for worker := 0; worker < 8; worker++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            obj := OakObject{}
            for k := -1; k <= 8192; k++ {
                if got := mgIntStr(k); got != strconv.Itoa(k) {
                    t.Errorf("key %d = %q", k, got)
                    return
                }
                __oak_setv(obj, k, k)
                if __oak_acc(obj, k) != k { t.Errorf("round trip %d", k); return }
            }
        }()
    }
    wg.Wait()
}
`
