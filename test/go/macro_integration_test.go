package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Exercise the embedded modules through the actual build CLI and generated code.
func TestMacroBuildIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the CLI and a JavaScript fixture")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go toolchain unavailable")
	}
	dir := t.TempDir()
	run := func(name string, args ...string) ([]byte, error) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
		if ctx.Err() != nil {
			t.Fatalf("%s timed out: %s", name, out)
		}
		return out, err
	}
	cli := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		cli += ".exe"
	}
	if out, err := run(goTool, "build", "-o", cli, "."); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	bundle := filepath.Join(dir, "output.oak")
	build := func(entry string) ([]byte, error) {
		return run(cli, "--no-hints", "build", "--entry", entry, "--output", bundle)
	}
	controlOut := "['Ada', 'healthy', 'open', [1, 16, 0], 'using example', ['example']]\n"
	if out, err := build("samples/builtin-macros.oak"); err != nil {
		t.Fatalf("built-in control macro bundle: %v\n%s", err, out)
	}
	if out, err := run(cli, "--no-hints", bundle); err != nil || string(out) != controlOut {
		t.Fatalf("built-in control macro bundle execution: %v\n%s", err, out)
	}
	controlGo := filepath.Join(dir, "builtin-control.go")
	if out, err := run(cli, "--no-hints", "build", "--go", "--entry", "samples/builtin-macros.oak", "--output", controlGo); err != nil {
		t.Fatalf("built-in control Go build: %v\n%s", err, out)
	}
	if out, err := run(goTool, "run", controlGo); err != nil || string(out) != controlOut {
		t.Fatalf("built-in control Go execution: %v\n%s", err, out)
	}
	if gcc, err := exec.LookPath("gcc"); err == nil && runtime.GOOS != "windows" {
		controlC, exe := filepath.Join(dir, "builtin-control.c"), filepath.Join(dir, "builtin-control")
		if out, err := run(cli, "--no-hints", "build", "--c", "--entry", "samples/builtin-macros.oak", "--output", controlC); err != nil {
			t.Fatalf("built-in control C build: %v\n%s", err, out)
		}
		if out, err := run(gcc, "-O0", controlC, "-o", exe, "-lm", "-pthread"); err != nil {
			t.Fatalf("built-in control C compile: %v\n%s", err, out)
		}
		if out, err := run(exe); err != nil || string(out) != controlOut {
			t.Fatalf("built-in control C execution: %v\n%s", err, out)
		}
	}
	// The tree walker and native bytecode VM expand declarations before execution.
	for _, flags := range [][]string{{"--no-hints"}, {"--no-hints", "--bytecode"}} {
		args := append(append([]string{}, flags...), "samples/macro-schema.oak")
		if out, err := run(cli, args...); err != nil || string(out) != "[true, true, false, false, false, false]\n" {
			t.Fatalf("direct mc execution %v: %v\n%s", flags, err, out)
		}
	}
	// Ignored macro parameters preserve runtime-dependent syntax without
	// evaluating it in Virtual, including its side effects and unary context.
	raw := filepath.Join(dir, "raw-macro.oak")
	rawSource := `mc inline(_) __macroArgAst(0)
mc discard(_) '7'
mc mixed(n, _) { a := __macroArgAst(1), { type: :binary, op: :plus, left: { type: :int, val: n }, right: a } }
x := 0
fn next() { x <- x + 1, x }
print(string([inline(next()), x, mixed(2, x), !inline(x = 2), discard(next())]))
`
	if err := os.WriteFile(raw, []byte(rawSource), 0644); err != nil {
		t.Fatal(err)
	}
	for _, flags := range [][]string{{"--no-hints"}, {"--no-hints", "--bytecode"}} {
		out, err := run(cli, append(append([]string{}, flags...), raw)...)
		if err != nil || string(out) != "[1, 1, 3, true, 7]" {
			t.Fatalf("raw macro %v: %v\n%s", flags, err, out)
		}
	}
	if out, err := build(raw); err != nil {
		t.Fatalf("raw macro build: %v\n%s", err, out)
	}
	if out, err := run(cli, "--no-hints", bundle); err != nil || string(out) != "[1, 1, 3, true, 7]" {
		t.Fatalf("raw macro bundle: %v\n%s", err, out)
	}
	inspect := filepath.Join(dir, "inspect-errors.oak")
	inspectSource := "r := import('macro-runtime').expandSource(import('fs').readFile('lib/errors.oak'), 'lib/errors.oak', [])\nprint(r.source)\n"
	if err := os.WriteFile(inspect, []byte(inspectSource), 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := run(cli, "--no-hints", inspect); err != nil || strings.Count(string(out), "err?(") != 1 || strings.Contains(string(out), "__errors_is_error") {
		t.Fatalf("error predicate not inlined or public function missing: %v\n%s", err, out)
	}
	ordinary := filepath.Join(dir, "ordinary.oak")
	if err := os.WriteFile(ordinary, []byte("fn macro_old(v) v + 1\nprint(string(macro_old(5)) + '|' + string(:mc))\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := run(cli, "--no-hints", ordinary); err != nil || string(out) != "6|mc" {
		t.Fatalf("ordinary macro_ function: %v\n%s", err, out)
	}
	if out, err := build(ordinary); err != nil {
		t.Fatalf("ordinary function build: %v\n%s", err, out)
	}
	if out, err := run(cli, "--no-hints", bundle); err != nil || string(out) != "6|mc" {
		t.Fatalf("ordinary function bundle: %v\n%s", err, out)
	}
	if out, err := build("samples/macro-schema.oak"); err != nil {
		t.Fatalf("schema build: %v\n%s", err, out)
	}
	data, err := os.ReadFile(bundle)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "xy_schema") {
		t.Fatal("compile-time macro definition was retained")
	}
	if out, err := run(cli, "--no-hints", bundle); err != nil || string(out) != "[true, true, false, false, false, false]\n" {
		t.Fatalf("schema execution: %v\n%s", err, out)
	}
	if out, err := build("samples/macro-record-schema.oak"); err != nil {
		t.Fatalf("record schema build: %v\n%s", err, out)
	}
	if out, err := run(cli, "--no-hints", bundle); err != nil || string(out) != "[true, false, false, false, false]\n" {
		t.Fatalf("record schema execution: %v\n%s", err, out)
	}
	schemaSource, err := os.ReadFile("samples/macro-record-schema.oak")
	if err != nil {
		t.Fatal(err)
	}
	schemaDefs, _, ok := strings.Cut(string(schemaSource), "// The macro definition above")
	if !ok {
		t.Fatal("record schema fixture marker missing")
	}
	// Boundary case: sixteen fields and a maximum-length field name.
	var specs, assignments []string
	for i := 0; i < 16; i++ {
		name := fmt.Sprintf("f%d", i)
		if i == 15 {
			name = strings.Repeat("a", 64)
		}
		specs = append(specs, fmt.Sprintf("['%s', -1, 1]", name))
		assignments = append(assignments, fmt.Sprintf("v.('%s') <- 0", name))
	}
	boundaryEntry := filepath.Join(dir, "schema-boundary.oak")
	boundarySource := schemaDefs + "\nf := int_record([" + strings.Join(specs, ",") + "])\nv := {}\n" + strings.Join(assignments, "\n") + "\nprint(string(f(v)) + '|')\nv.('" + strings.Repeat("a", 64) + "') <- 2\nprint(string(f(v)))\n"
	if err := os.WriteFile(boundaryEntry, []byte(boundarySource), 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := build(boundaryEntry); err != nil {
		t.Fatalf("boundary schema build: %v\n%s", err, out)
	}
	if out, err := run(cli, "--no-hints", bundle); err != nil || string(out) != "true|false" {
		t.Fatalf("boundary schema execution: %v\n%s", err, out)
	}
	badSchemas := []string{
		"?", "[]", "[1]", "[['x', 2, 1]]", "[['x', 0, '1']]", "[['', 0, 1]]",
		"[['bad-name', 0, 1]]", "[['X', 0, 1]]", "[['x\\' + abort(1) + \\'y', 0, 1]]",
		"[['" + strings.Repeat("a", 65) + "', 0, 1]]",
		"[" + strings.Repeat("['a', 0, 1],", 16) + "['z', 0, 1]]",
	}
	for i, spec := range badSchemas {
		entry := filepath.Join(dir, fmt.Sprintf("bad-schema-%d.oak", i))
		if err := os.WriteFile(entry, []byte(schemaDefs+"\nint_record("+spec+")\n"), 0644); err != nil {
			t.Fatal(err)
		}
		if out, err := build(entry); err == nil || (!strings.Contains(string(out), "invalid integer field specification") && !strings.Contains(string(out), "schema must be a list")) {
			t.Fatalf("bad schema %q accepted or wrong error: %v\n%s", spec, err, out)
		}
	}
	// An unused macro declaration must not change ordinary Oak semantics.
	programs := []string{
		"[a,b] := [3,4]\n{x:x,y:y} := {x:5,y:6}\nprint(string([a,b,x,y]))\n",
		"cs Pair(a,b) { { left: a, sum: fn() a + b } }\np := Pair(2,3)\nprint(string([p.left,p.sum()]))\n",
		"items := [1,2,3]\nprint(string(if 2 { 1 -> items.(0), 2 -> items.(1), _ -> 0 }))\n",
		"print(string([0x10, 0b101, 1.25e2, -3, 2 ** 3]))\n",
		"fn apply(f, args...) f(args...)\nprint(string(apply(fn(a,b) a+b, 1, 2)))\n",
		"o := { foo: 3, 'with dash': 4, 1: 5 }\nprint(string([o.foo, o.('with dash'), o.(1)]))\n",
	}
	for i, program := range programs {
		plain, expanded := filepath.Join(dir, fmt.Sprintf("plain-%d.oak", i)), filepath.Join(dir, fmt.Sprintf("mc-%d.oak", i))
		if err := os.WriteFile(plain, []byte(program), 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(expanded, []byte("mc unused() '1'\n"+program), 0644); err != nil {
			t.Fatal(err)
		}
		for _, flags := range [][]string{{"--no-hints"}, {"--no-hints", "--bytecode"}} {
			base, baseErr := run(cli, append(append([]string{}, flags...), plain)...)
			got, gotErr := run(cli, append(append([]string{}, flags...), expanded)...)
			if baseErr != nil || gotErr != nil || string(base) != string(got) {
				t.Fatalf("program %d (%v): baseline %v %s; expanded %v %s", i, flags, baseErr, base, gotErr, got)
			}
		}
	}
	// Imports independently expand their own declarations, in both native modes.
	module := filepath.Join(dir, "mc-module.oak")
	if err := os.WriteFile(module, []byte("mc twice(n) string(n * 2)\nresult := twice(9)\n"), 0644); err != nil {
		t.Fatal(err)
	}
	importer := filepath.Join(dir, "importer.oak")
	if err := os.WriteFile(importer, []byte("m := import('./mc-module.oak')\nprint(string(m.result))\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, flags := range [][]string{{"--no-hints"}, {"--no-hints", "--bytecode"}} {
		if out, err := run(cli, append(append([]string{}, flags...), importer)...); err != nil || string(out) != "18" {
			t.Fatalf("imported mc module %v: %v\n%s", flags, err, out)
		}
	}
	// Calls in macro bodies are evaluated by Virtual, not rewritten as
	// runtime call sites. Calls inside class bodies do need expansion.
	entry := filepath.Join(dir, "recursive-helper.oak")
	source := "mc down(n) if n = 0 { true -> '42', _ -> down(n - 1) }\nmc relay(n) down(n)\ncs Thing() { { get: fn() relay(3) } }\nprint(string(Thing().get()))\n"
	if err := os.WriteFile(entry, []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := build(entry); err != nil {
		t.Fatalf("recursive helper/class build: %v\n%s", err, out)
	}
	if out, err := run(cli, "--no-hints", bundle); err != nil || string(out) != "42" {
		t.Fatalf("recursive helper/class execution: %v\n%s", err, out)
	}
	cases := []struct{ name, source, message string }{
		{"nested", "fn f() { mc hidden() '1' }\n", "mc declarations must be top-level"},
		{"nested-object", "x := { a: mc hidden() '1' }\n", "mc declarations must be top-level"},
		{"nested-in-macro", "mc outer() { mc hidden() '1' }\n", "mc declarations must be top-level"},
		{"anonymous", "mc () '1'\n", "expected identifier"},
		{"no-params", "mc name '1'\n", "parenthesized parameter list"},
		{"duplicate", "mc same() '1'\nmc same() '2'\nprint(same())\n", "duplicate macro declaration"},
		{"recursive", "mc loop(v) 'loop(1)'\nprint(loop(1))\n", "macro expansion limit exceeded"},
		{"invalid", "mc bad(v) 5\nprint(bad(1))\n", "macro must return source text or AST"},
		{"invalid-source", "mc bad(v) 'fn ('\nprint(bad(1))\n", "expansion does not parse"},
		{"multiple-nodes", "mc bad(v) '1\n2'\nprint(bad(1))\n", "macro must return one AST node"},
		{"unknown-node", "mc bad(v) { type: :unknown }\nprint(bad(1))\n", "macro must return one AST node"},
		{"malformed-child", "mc bad(v) { type: :binary, op: :plus, left: {type: :int, val: 1} }\nprint(bad(1))\n", "malformed macro AST at $.right"},
		{"spread", "mc bad(v) string(v)\nvalues := [1]\nprint(bad(values...))\n", "spread arguments are not supported"},
		{"explicit-error", "mc bad(v) { type: :error, error: 'bad bounds' }\nprint(bad(1))\n", "bad bounds"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry := filepath.Join(dir, tc.name+".oak")
			if err := os.WriteFile(entry, []byte(tc.source), 0644); err != nil {
				t.Fatal(err)
			}
			if out, err := build(entry); err == nil || !strings.Contains(string(out), tc.message) {
				t.Fatalf("expected failed build containing %q: %v\n%s", tc.message, err, out)
			}
			for _, flags := range [][]string{{"--no-hints"}, {"--no-hints", "--bytecode"}} {
				out, err := run(cli, append(append([]string{}, flags...), entry)...)
				if err == nil || !strings.Contains(string(out), tc.message) {
					t.Fatalf("expected failed direct execution %v containing %q: %v\n%s", flags, tc.message, err, out)
				}
			}
		})
	}
	// Comprehensions exercise raw argument lists, nested runtime imports,
	// entity constructors and callbacks across all executable backends.
	const comprehensionOut = "[[4, 16], 9, '2', 50, 'Ada']\n"
	for _, flags := range [][]string{{"--no-hints"}, {"--no-hints", "--bytecode"}} {
		if out, err := run(cli, append(append([]string{}, flags...), "samples/comprehensions.oak")...); err != nil || string(out) != comprehensionOut {
			t.Fatalf("comprehension %v: %v\n%s", flags, err, out)
		}
	}
	if out, err := build("samples/comprehensions.oak"); err != nil {
		t.Fatalf("comprehension bundle build: %v\n%s", err, out)
	}
	if out, err := run(cli, "--no-hints", bundle); err != nil || string(out) != comprehensionOut {
		t.Fatalf("comprehension bundle execution: %v\n%s", err, out)
	}
	cmpBin := filepath.Join(dir, "comprehensions.mgb")
	if out, err := run(cli, "--no-hints", "build", "--bin", "--entry", "samples/comprehensions.oak", "--output", cmpBin); err != nil {
		t.Fatalf("comprehension bytecode build: %v\n%s", err, out)
	}
	if out, err := run(cli, "--no-hints", cmpBin); err != nil || string(out) != comprehensionOut {
		t.Fatalf("comprehension bytecode execution: %v\n%s", err, out)
	}
	cmpGo := filepath.Join(dir, "comprehensions.go")
	if out, err := run(cli, "--no-hints", "build", "--go", "--entry", "samples/comprehensions.oak", "--output", cmpGo); err != nil {
		t.Fatalf("comprehension Go build: %v\n%s", err, out)
	}
	if out, err := run(goTool, "run", cmpGo); err != nil || string(out) != comprehensionOut {
		t.Fatalf("comprehension Go execution: %v\n%s", err, out)
	}
	if gcc, err := exec.LookPath("gcc"); err == nil && runtime.GOOS != "windows" {
		cmpC, exe := filepath.Join(dir, "comprehensions.c"), filepath.Join(dir, "comprehensions")
		if out, err := run(cli, "--no-hints", "build", "--c", "--entry", "samples/comprehensions.oak", "--output", cmpC); err != nil {
			t.Fatalf("comprehension C build: %v\n%s", err, out)
		}
		if out, err := run(gcc, "-O0", cmpC, "-o", exe, "-lm", "-pthread"); err != nil {
			t.Fatalf("comprehension C compile: %v\n%s", err, out)
		}
		if out, err := run(exe); err != nil || string(out) != comprehensionOut {
			t.Fatalf("comprehension C execution: %v\n%s", err, out)
		}
	}
	// Low-level forms must match the direct Oak operations after compilation.
	const lowOut = "[7, 5, 2, -1, 'yes', 9, 3, [65, 66], 16]\n"
	for _, flags := range [][]string{{"--no-hints"}, {"--no-hints", "--bytecode"}} {
		if out, err := run(cli, append(append([]string{}, flags...), "samples/comprehend-low-level.oak")...); err != nil || string(out) != lowOut {
			t.Fatalf("low-level %v: %v\n%s", flags, err, out)
		}
	}
	lowBin := filepath.Join(dir, "low-level.mgb")
	if out, err := run(cli, "--no-hints", "build", "--bin", "--entry", "samples/comprehend-low-level.oak", "--output", lowBin); err != nil {
		t.Fatalf("low-level bytecode build: %v\n%s", err, out)
	}
	if out, err := run(cli, "--no-hints", lowBin); err != nil || string(out) != lowOut {
		t.Fatalf("low-level bytecode execution: %v\n%s", err, out)
	}
	lowGo := filepath.Join(dir, "low-level.go")
	if out, err := run(cli, "--no-hints", "build", "--go", "--entry", "samples/comprehend-low-level.oak", "--output", lowGo); err != nil {
		t.Fatalf("low-level Go build: %v\n%s", err, out)
	}
	if out, err := run(goTool, "run", lowGo); err != nil || string(out) != lowOut {
		t.Fatalf("low-level Go execution: %v\n%s", err, out)
	}
	if gcc, err := exec.LookPath("gcc"); err == nil && runtime.GOOS != "windows" {
		lowC, exe := filepath.Join(dir, "low-level.c"), filepath.Join(dir, "low-level")
		if out, err := run(cli, "--no-hints", "build", "--c", "--entry", "samples/comprehend-low-level.oak", "--output", lowC); err != nil {
			t.Fatalf("low-level C build: %v\n%s", err, out)
		}
		if out, err := run(gcc, "-O0", lowC, "-o", exe, "-lm", "-pthread"); err != nil {
			t.Fatalf("low-level C compile: %v\n%s", err, out)
		}
		if out, err := run(exe); err != nil || string(out) != lowOut {
			t.Fatalf("low-level C execution: %v\n%s", err, out)
		}
	}
	// Verify code generated from the same expansion on executable backends.
	goSource := filepath.Join(dir, "macro-target.go")
	if out, err := run(cli, "--no-hints", "build", "--go", "--entry", "samples/macro-schema.oak", "--output", goSource); err != nil {
		t.Fatalf("Go target build: %v\n%s", err, out)
	}
	if out, err := run(goTool, "run", goSource); err != nil || string(out) != "[true, true, false, false, false, false]\n" {
		t.Fatalf("Go target execution: %v\n%s", err, out)
	}
	if gcc, err := exec.LookPath("gcc"); err == nil && runtime.GOOS != "windows" {
		cSource, exe := filepath.Join(dir, "macro-target.c"), filepath.Join(dir, "macro-target")
		if out, err := run(cli, "--no-hints", "build", "--c", "--entry", "samples/macro-schema.oak", "--output", cSource); err != nil {
			t.Fatalf("C target build: %v\n%s", err, out)
		}
		if out, err := run(gcc, "-O0", cSource, "-o", exe, "-lm", "-pthread"); err != nil {
			t.Fatalf("C target compile: %v\n%s", err, out)
		}
		if out, err := run(exe); err != nil || string(out) != "[true, true, false, false, false, false]\n" {
			t.Fatalf("C target execution: %v\n%s", err, out)
		}
	} else {
		t.Log("C compiler unavailable or unsupported; C target test skipped")
	}
	// The standard-library use of raw syntax also reaches compiled targets.
	errorEntry := filepath.Join(dir, "errors-target.oak")
	if err := os.WriteFile(errorEntry, []byte("e := import('errors')\nv := e.of('io', 'problem')\nprint(string([e.ok?(4), e.err?(v), e.kind(v), e.pick(v, 9)]))\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := run(cli, "--no-hints", "build", "--go", "--entry", errorEntry, "--output", goSource); err != nil {
		t.Fatalf("Go errors build: %v\n%s", err, out)
	}
	if out, err := run(goTool, "run", goSource); err != nil || string(out) != "[true, true, :io, 9]" {
		t.Fatalf("Go errors execution: %v\n%s", err, out)
	}
	if gcc, err := exec.LookPath("gcc"); err == nil && runtime.GOOS != "windows" {
		cSource, exe := filepath.Join(dir, "errors-target.c"), filepath.Join(dir, "errors-target")
		if out, err := run(cli, "--no-hints", "build", "--c", "--entry", errorEntry, "--output", cSource); err != nil {
			t.Fatalf("C errors build: %v\n%s", err, out)
		}
		if out, err := run(gcc, "-O0", cSource, "-o", exe, "-lm", "-pthread"); err != nil {
			t.Fatalf("C errors compile: %v\n%s", err, out)
		}
		if out, err := run(exe); err != nil || string(out) != "[true, true, :io, 9]" {
			t.Fatalf("C errors execution: %v\n%s", err, out)
		}
	}
	// Also execute the builder's serialized bytecode target.
	binary := filepath.Join(dir, "macro-schema.mgb")
	if out, err := run(cli, "--no-hints", "build", "--bin", "--entry", "samples/macro-schema.oak", "--output", binary); err != nil {
		t.Fatalf("bytecode target build: %v\n%s", err, out)
	}
	if out, err := run(cli, "--no-hints", binary); err != nil || string(out) != "[true, true, false, false, false, false]\n" {
		t.Fatalf("bytecode target execution: %v\n%s", err, out)
	}
	if node, err := exec.LookPath("node"); err == nil {
		schemaJS := filepath.Join(dir, "macro-record-schema.js")
		if out, err := run(cli, "--no-hints", "build", "--web", "--entry", "samples/macro-record-schema.oak", "--output", schemaJS); err != nil {
			t.Fatalf("web schema build: %v\n%s", err, out)
		}
		if out, err := run(node, schemaJS); err != nil || string(out) != "[true, false, false, false, false]\n" {
			t.Fatalf("web schema execution: %v\n%s", err, out)
		}
		classJS := filepath.Join(dir, "macro-class.js")
		if out, err := run(cli, "--no-hints", "build", "--web", "--entry", entry, "--output", classJS); err != nil {
			t.Fatalf("web class build: %v\n%s", err, out)
		}
		if out, err := run(node, classJS); err != nil || string(out) != "42" {
			t.Fatalf("web class execution: %v\n%s", err, out)
		}
		controlJS := filepath.Join(dir, "builtin-control.js")
		if out, err := run(cli, "--no-hints", "build", "--web", "--entry", "samples/builtin-macros.oak", "--output", controlJS); err != nil {
			t.Fatalf("built-in control web build: %v\n%s", err, out)
		}
		if out, err := run(node, controlJS); err != nil || string(out) != controlOut {
			t.Fatalf("built-in control web execution: %v\n%s", err, out)
		}
		lowJS := filepath.Join(dir, "low-level.js")
		if out, err := run(cli, "--no-hints", "build", "--web", "--entry", "samples/comprehend-low-level.oak", "--output", lowJS); err != nil {
			t.Fatalf("low-level web build: %v\n%s", err, out)
		}
		if out, err := run(node, lowJS); err != nil || string(out) != lowOut {
			t.Fatalf("low-level web execution: %v\n%s", err, out)
		}
		cmpJS := filepath.Join(dir, "comprehensions.js")
		if out, err := run(cli, "--no-hints", "build", "--web", "--entry", "test/comprehensions-web.integration.oak", "--output", cmpJS); err != nil {
			t.Fatalf("web comprehension build: %v\n%s", err, out)
		}
		if out, err := run(node, cmpJS); err != nil || string(out) != "OK" {
			t.Fatalf("web comprehension execution: %v\n%s", err, out)
		}
		virtualJS := filepath.Join(dir, "mc-virtual.js")
		if out, err := run(cli, "--no-hints", "build", "--web", "--entry", "test/mc-virtual-web.integration.oak", "--output", virtualJS); err != nil {
			t.Fatalf("web Virtual build: %v\n%s", err, out)
		}
		if out, err := run(node, virtualJS); err != nil || string(out) != "OK" {
			t.Fatalf("web Virtual execution: %v\n%s", err, out)
		}
		js := filepath.Join(dir, "macro-web.js")
		if out, err := run(cli, "--no-hints", "build", "--web", "--entry", "test/macro-web.integration.oak", "--output", js); err != nil {
			t.Fatalf("web build: %v\n%s", err, out)
		}
		if out, err := run(node, js); err != nil || string(out) != "OK" {
			t.Fatalf("web macro validation: %v\n%s", err, out)
		}
	} else {
		t.Log("Node unavailable; JS macro validation test skipped")
	}
}

// Target branches must be removed before import discovery, not merely skipped
// at runtime. Exercise the exposed field and chain macros on generated targets.
func TestPlatformAndSugarMacros(t *testing.T) {
	if testing.Short() {
		t.Skip("builds CLI and generated targets")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go toolchain unavailable")
	}
	dir := t.TempDir()
	run := func(name string, args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", name, err, out)
		}
		return string(out)
	}
	cli := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		cli += ".exe"
	}
	run(goTool, "build", "-o", cli, ".")
	entry := filepath.Join(dir, "platform.oak")
	source := `target := target_if(:web, 'web', target_if(:go, 'go', target_if(:interpreter, 'interpreter', import('missing-not-selected'))))
fn counter(n) class_fields(['n'], {value := n, bump := fn(d) value <- value + d})
c := counter(4)
c.bump(3)
e := object_chain({}, [[1, 'asd'], ['asd', 1]])
v := {readFile: fn(_) 'echo not executed'}
shell := foreign(:shell, v, 'demo.sh')
parsed := foreign(:args, ['program', 'main.oak', 'run', '--name', 'Ada'])
runtimeMatch := platform_if(:linux, true, false) = (import('runtime').sysInfo().os = 'linux')
print(string([target, c.value, e.1, e.asd, shell.value, parsed.opts.name, runtimeMatch]))`
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	if got := run(cli, "--no-hints", entry); got != "['interpreter', 7, 'asd', 1, 'echo not executed', 'Ada', true]" {
		t.Fatal(got)
	}
	goSource := filepath.Join(dir, "program.go")
	run(cli, "--no-hints", "build", "--go", "--entry", entry, "--output", goSource)
	if got := run(goTool, "run", goSource); got != "['go', 7, 'asd', 1, 'echo not executed', 'Ada', true]" {
		t.Fatal(got)
	}
	if node, err := exec.LookPath("node"); err == nil {
		js := filepath.Join(dir, "program.js")
		run(cli, "--no-hints", "build", "--web", "--entry", entry, "--output", js)
		if got := run(node, js); got != "['web', 7, 'asd', 1, 'echo not executed', 'Ada', true]" {
			t.Fatal(got)
		}
	}
}
