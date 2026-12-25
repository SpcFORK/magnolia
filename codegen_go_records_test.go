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

func TestGoCodegenRecordStorage(t *testing.T) {
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go compiler not on PATH")
	}
	dir := t.TempDir()
	run := func(t *testing.T, env []string, cmd string, args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		c := exec.CommandContext(ctx, cmd, args...)
		c.Env = append(os.Environ(), env...)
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
	bin := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	run(t, nil, goCmd, "build", "-o", bin, ".")
	const base = "rows := []\nrows << { a: 1, b: 2 }\n"
	tests := []struct {
		name, source string
		admitted     bool
	}{
		{"native", base + `rows.(0).a <- 7; print(string(rows.(0).a + rows.(0).b) + ':' + string(len(rows)))`, true},
		{"reordered-fields", base + `rows << { b: 8, a: 9 }; print(string(rows.(1).a) + ':' + string(rows.(1).b))`, true},
		{"exported-functions", base + `fn change() rows.(0).a <- 7; fn reset() { rows <- []; rows << { a: 8, b: 9 } }; fn read() rows.(0).a; print(string(read()))`, true},
		{"record-alias", base + `alias := rows.(0); alias.a <- 9; rows.(0).b <- 8; print(string(rows.(0).a) + ':' + string(alias.b))`, true},
		{"list-alias", base + `alias := rows; alias.(0).a <- 9; rows.(0).b <- 8; print(string(rows.(0).a) + ':' + string(alias.(0).b))`, true},
		{"row-replacement", base + `alias := rows; alias.(0) <- { a: 6, b: 7 }; print(string(rows.(0).a)); rows.(0).a <- 8; print(string(alias.(0).a))`, true},
		{"reset-after-escape", base + `alias := rows; rows <- []; rows << { a: 4, b: 5 }; alias.(0).a <- 9; print(string(rows.(0).a) + ':' + string(alias.(0).a))`, true},
		{"reset-loop", base + `fn loop(i) if i < 4 { true -> { rows <- []; rows << { a: i, b: i + 1 }; loop(i + 1) }, _ -> ? }; loop(0); print(string(rows.(0).a) + ':' + string(len(rows)))`, true},
		{"whole-row-write", base + `rows.(0) <- { a: 11, b: 12 }; print(string(rows.(0).a)); rows.(0).b <- 13; print(string(rows.(0).b))`, true},
		{"unknown-read", base + `print(string(rows.(0).missing = ?)); rows.(0).a <- 7; print(string(rows.(0).a))`, true},
		{"unknown-write", base + `rows.(0).other <- 4; print(string(rows.(0).other)); rows.(0).a <- 7; print(string(rows.(0).a))`, true},
		{"different-shape", base + `rows << { other: 4 }; print(string(rows.(1).other)); rows.(0).a <- 7; print(string(rows.(0).a))`, true},
		{"nonrecord-push", base + `rows << 4; print(string(rows.(1))); print(string(rows.(0).a))`, true},
		{"effectful-write", base + `fn value() { rows <- []; rows << { a: 8, b: 9 }; 10 }; rows.(0).a <- value(); print(string(rows.(0).a))`, false},
		{"effectful-index", base + `fn index() { rows <- []; rows << { a: 8, b: 9 }; 0 }; print(string(rows.(index()).a)); print(string(rows.(0).a))`, false},
		{"effectful-push", base + `fn value() { rows <- []; rows << { a: 8, b: 9 }; { a: 4, b: 5 } }; alias := rows; rows << value(); print(string(len(rows)) + ':' + string(len(alias)) + ':' + string(rows.(0).a) + ':' + string(alias.(1).a))`, false},
		{"effectful-field", base + `fn value() { print('field'); 3 }; rows << { a: value(), b: 4 }; print(string(rows.(1).a))`, false},
		{"tail-push", base + `fn add() rows << { a: 3, b: 4 }; alias := add(); rows.(1).a <- 8; print(string(alias.(1).a) + ':' + string(len(rows)))`, true},
		{"two-stores", `left := []; right := []; left << { x: 1 }; right << { y: 2 }; left.(0).x <- right.(0).y + 3; print(string(left.(0).x) + ':' + string(right.(0).y))`, true},
		{"nullable-fields", `rows := []; rows << { a: ?, b: false }; print(string(rows.(0).a = ?) + ':' + string(rows.(0).b))`, true},
		{"container-type", base + `print(string(type(rows))); rows.(0).a <- 6; print(string(rows.(0).a))`, true},
		{"nested-local-shadow", base + `fn local() { rows := []; rows << { a: 8, b: 9 }; rows.(0).a }; print(string(local()) + ':' + string(rows.(0).a))`, false},
		{"parameter-shadow", base + `fn local(rows) rows.(0).a; print(string(local([{ a: 8, b: 9 }])) + ':' + string(rows.(0).a))`, false},
		{"destructuring-shadow", base + `fn local() { { value: rows } := { value: [{ a: 8, b: 9 }] }; rows.(0).a }; print(string(local()) + ':' + string(rows.(0).a))`, false},
		{"rebind-alias", base + `other := []; rows <- other; rows << { a: 8, b: 9 }; print(string(rows.(0).a))`, false},
		{"nonlist-rebind", base + `rows <- 4; print(string(rows << 1))`, false},
		{"builtin-shadow", base + `fn len(xs) 10; print(string(len(rows)))`, false},
		{"expression-push", base + `print(string(len(rows << { a: 3, b: 4 })))`, false},
		{"helper-shadow", base + `__mg_records_0_box := 5; print(string(rows.(0).a) + ':' + string(__mg_records_0_box))`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry := filepath.Join(dir, tt.name+".oak")
			bundle := filepath.Join(dir, tt.name+".go")
			// Oak uses newlines; compact fixture semicolons are separators here.
			if err := os.WriteFile(entry, []byte(strings.ReplaceAll(tt.source, ";", "\n")), 0600); err != nil {
				t.Fatal(err)
			}
			// Reentrant append remains a known cross-engine disagreement.
			// All other conservative rejections also execute differentially.
			emissionOnly := tt.name == "effectful-push"
			want := run(t, nil, bin, "-b", entry)
			if tree := run(t, nil, bin, "-n", entry); tree != want {
				t.Fatalf("tree-walker output %q, bytecode output %q", tree, want)
			}
			if emissionOnly && want != "1:2:8:4" {
				t.Fatalf("reentrant push interpreter oracle %q, want 1:2:8:4", want)
			}
			run(t, nil, bin, "build", "--entry", entry, "--output", bundle, "--go")
			src, err := os.ReadFile(bundle)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(string(src), "_state struct { rows []["); got != tt.admitted {
				t.Fatalf("record storage = %v, want %v", got, tt.admitted)
			}
			if emissionOnly {
				return
			}
			if got := run(t, nil, goCmd, "run", bundle); got != want {
				t.Fatalf("native storage output %q, oracle %q", got, want)
			}
			if tt.name == "native" {
				unit := filepath.Join(dir, "storage_test.go")
				if err := os.WriteFile(unit, []byte(goRecordStorageUnitTests), 0600); err != nil {
					t.Fatal(err)
				}
				run(t, nil, goCmd, "test", bundle, unit)
			}
			if tt.name == "exported-functions" {
				unit := filepath.Join(dir, "exports_test.go")
				if err := os.WriteFile(unit, []byte(goRecordExportTests), 0600); err != nil {
					t.Fatal(err)
				}
				run(t, nil, goCmd, "test", bundle, unit)
			}
			if tt.admitted {
				run(t, []string{"MGO_NO_RECORDS=1"}, bin, "build", "--entry", entry, "--output", bundle, "--go")
				fallback, err := os.ReadFile(bundle)
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(fallback), "_state struct { rows [][") {
					t.Fatal("MGO_NO_RECORDS did not disable the pass")
				}
				if got := run(t, nil, goCmd, "run", bundle); got != want {
					t.Fatalf("boxed output %q, oracle %q", got, want)
				}
			}
		})
	}
}

const goRecordStorageUnitTests = `package main
import "testing"
func TestNativeRows(t *testing.T) {
    __mg_records_0_empty()
    __mg_records_0_state.rows = make([][2]OakValue, 0, 8)
    row := [2]OakValue{1, 2}
    allocs := testing.AllocsPerRun(100, func() {
        __mg_records_0_state.rows = __mg_records_0_state.rows[:0]
        __mg_records_0_push(row)
    })
    if allocs != 0 { t.Fatalf("preallocated push allocates: %v", allocs) }
    if __mg_records_0_len() != 1 { t.Fatal("length") }
    for _, k := range []OakValue{0, 0.9, -1, 1, "0", int64(0), nil} {
        // Compare to the old runtime conversion rules, including float keys.
        old := __mgL(OakObject{"a": 1, "b": 2})
        if got, want := __mg_records_0_get(k, 0), __oak_acc(__oak_acc(old, k), "a"); !__oak_eq(got, want) {
            t.Fatalf("index %T(%v): got %v, want %v", k, k, got, want)
        }
    }
    boxed := __mg_records_0_box().(OakList)
    __oak_set(boxed.V[0], "a", 7)
    if __mg_records_0_get(0, 0) != 7 { t.Fatal("escaped record mutation lost") }
    boxed.V[0] = OakObject{"a": 8, "b": 9}
    __mg_records_0_set(0, 1, 10)
    if __mg_records_0_get(0, 0) != 8 || __oak_acc(boxed.V[0], "b") != 10 { t.Fatal("row alias lost") }
    __mg_records_0_empty()
    __mg_records_0_push([2]OakValue{11,12})
    if __oak_acc(boxed.V[0], "a") != 8 || __mg_records_0_get(0, 0) != 11 { t.Fatal("reset changed escaped list") }
}
`

const goRecordExportTests = `package main
import "testing"
func TestExportedStorageAliases(t *testing.T) {
    main()
    var exports OakObject
    for _, value := range __Oak_Modules {
        if obj, ok := value.(OakObject); ok && obj["change"] != nil { exports = obj; break }
    }
    if exports == nil { t.Fatal("missing module exports") }
    saved := exports["rows"].(OakList)
    read := exports["read"].(OakFn)
    exports["change"].(OakFn)()
    if __oak_acc(saved.V[0], "a") != 7 { t.Fatal("exported list not live") }
    saved.V[0] = OakObject{"a": 10, "b": 11}
    if read() != 10 { t.Fatal("exported row replacement not visible") }
    exports["reset"].(OakFn)()
    if read() != 8 || __oak_acc(saved.V[0], "a") != 10 { t.Fatal("reset corrupted export alias") }
}
`
