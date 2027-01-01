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

// This fixture exercises nontrivial compile-time validation and generated
// control flow, including runtime evaluation by Virtual and compiled targets.
func TestAdvancedMacroStateMachine(t *testing.T) {
	if testing.Short() {
		t.Skip("builds multiple targets")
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
	write := func(name, text string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	cli := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		cli += ".exe"
	}
	if out, err := run(goTool, "build", "-o", cli, "."); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	entry := "samples/macro-state-machine.oak"
	const expected = "['closed', 'open', 'closed', 'locked', 'locked', 'closed']\n"
	for _, flags := range [][]string{{"--no-hints"}, {"--no-hints", "--bytecode"}} {
		if out, err := run(cli, append(append([]string{}, flags...), entry)...); err != nil || string(out) != expected {
			t.Fatalf("state machine %v: %v\n%s", flags, err, out)
		}
	}
	for _, target := range []struct{ flag, ext string }{{"", "oak"}, {"--bin", "mgb"}, {"--go", "go"}} {
		outFile := filepath.Join(dir, "machine."+target.ext)
		args := []string{"--no-hints", "build"}
		if target.flag != "" {
			args = append(args, target.flag)
		}
		args = append(args, "--entry", entry, "--output", outFile)
		if out, err := run(cli, args...); err != nil {
			t.Fatalf("%s build: %v\n%s", target.ext, err, out)
		}
		var out []byte
		var err error
		if target.flag == "--go" {
			out, err = run(goTool, "run", outFile)
		} else {
			out, err = run(cli, "--no-hints", outFile)
		}
		if err != nil || string(out) != expected {
			t.Fatalf("%s execution: %v\n%s", target.ext, err, out)
		}
	}
	if gcc, err := exec.LookPath("gcc"); err == nil && runtime.GOOS != "windows" {
		cFile, exe := filepath.Join(dir, "machine.c"), filepath.Join(dir, "machine")
		if out, err := run(cli, "--no-hints", "build", "--c", "--entry", entry, "--output", cFile); err != nil {
			t.Fatalf("C build: %v\n%s", err, out)
		}
		if out, err := run(gcc, "-O0", cFile, "-o", exe, "-lm", "-pthread"); err != nil {
			t.Fatalf("C compile: %v\n%s", err, out)
		}
		if out, err := run(exe); err != nil || string(out) != expected {
			t.Fatalf("C execution: %v\n%s", err, out)
		}
	}
	source, err := os.ReadFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	defs, _, ok := strings.Cut(string(source), "// Macro definition above")
	if !ok {
		t.Fatal("fixture marker missing")
	}
	bad := []struct{ args, message string }{
		{"'x', ?, []", "expects state and transition lists"},
		{"'x', [], []", "allows 1 to 16 states"},
		{"'x', ['x', 'x'], []", "invalid, duplicate, or missing states"},
		{"'missing', ['x'], []", "invalid, duplicate, or missing states"},
		{"'x-y', ['x-y'], []", "invalid, duplicate, or missing states"},
		{"'" + strings.Repeat("x", 33) + "', ['x'], []", "invalid, duplicate, or missing states"},
		{"'x', ['x'], [1]", "invalid, duplicate, or unresolved transitions"},
		{"'x', ['x'], [['x', 'e']]", "invalid, duplicate, or unresolved transitions"},
		{"'x', ['x'], [['x', 'e', 'missing']]", "invalid, duplicate, or unresolved transitions"},
		{"'x', ['x'], [['x', 'e', 'x'], ['x', 'e', 'x']]", "invalid, duplicate, or unresolved transitions"},
		{"'x', ['x'], [['x', 'bad-name', 'x']]", "invalid, duplicate, or unresolved transitions"},
		{"'x', ['x'], [['x', '\\'inject', 'x']]", "invalid, duplicate, or unresolved transitions"},
		{"'x', [" + strings.Repeat("'x',", 17) + "], []", "allows 1 to 16 states"},
		{"'x', ['x'], [" + strings.Repeat("['x','e','x'],", 65) + "]", "at most 64 transitions"},
	}
	for i, tc := range bad {
		p := write(fmt.Sprintf("bad-%d.oak", i), defs+"\nstate_machine("+tc.args+")\n")
		for _, flags := range [][]string{{"--no-hints"}, {"--no-hints", "--bytecode"}} {
			out, err := run(cli, append(append([]string{}, flags...), p)...)
			if err == nil || !strings.Contains(string(out), tc.message) {
				t.Fatalf("bad case %d %v: %v\n%s", i, flags, err, out)
			}
		}
		if i == 9 {
			out, err := run(cli, "--no-hints", "build", "--entry", p, "--output", filepath.Join(dir, "bad.oak"))
			if err == nil || !strings.Contains(string(out), tc.message) {
				t.Fatalf("build should reject duplicate: %v\n%s", err, out)
			}
		}
	}
	var states, transitions []string
	for i := 0; i < 16; i++ {
		states = append(states, fmt.Sprintf("'s%d'", i))
	}
	for i := 0; i < 64; i++ {
		transitions = append(transitions, fmt.Sprintf("['s0','e%d','s%d']", i, i%16))
	}
	boundary := write("boundary.oak", defs+"\nm := state_machine('s0',["+strings.Join(states, ",")+"],["+strings.Join(transitions, ",")+"])\nprint(string([m.initial,m.step('s0','e63'),m.step('s1','e1')]))\n")
	if out, err := run(cli, "--no-hints", boundary); err != nil || string(out) != "['s0', 's15', 's1']" {
		t.Fatalf("64-transition boundary: %v\n%s", err, out)
	}
	// Empty transition tables retain the supplied state; a raw-AST macro can
	// produce a call to state_machine that expands in the next walker step.
	empty := write("empty-machine.oak", defs+"\nmc forward(_) __macroArgAst(0)\nm := forward(state_machine('idle',['idle'],[]))\nprint(string([m.initial,m.step('idle','any')]))\n")
	if out, err := run(cli, "--no-hints", empty); err != nil || string(out) != "['idle', 'idle']" {
		t.Fatalf("empty/recursive expansion: %v\n%s", err, out)
	}
	// Macro declarations in an imported module expand inside that module.
	write("module.oak", defs+"\ndoor := state_machine('x',['x','y'],[['x','go','y']])\n")
	main := write("module-main.oak", "m := import('./module.oak')\nprint(m.door.step(m.door.initial,'go'))\n")
	if out, err := run(cli, "--no-hints", main); err != nil || string(out) != "y" {
		t.Fatalf("imported macro module: %v\n%s", err, out)
	}
	moduleBundle := filepath.Join(dir, "module-bundle.oak")
	if out, err := run(cli, "--no-hints", "build", "--entry", main, "--output", moduleBundle); err != nil {
		t.Fatalf("imported macro build: %v\n%s", err, out)
	}
	if out, err := run(cli, "--no-hints", moduleBundle); err != nil || string(out) != "y" {
		t.Fatalf("imported macro bundle: %v\n%s", err, out)
	}
	// Evaluate the full declaration and example dynamically in both Virtual VMs.
	code := string(source[:strings.LastIndex(string(source), "print(")]) + "[door.initial, a, b, c, d, e]\n"
	quote := strings.NewReplacer("\\", "\\\\", "'", "\\'", "\n", "\\n").Replace(code)
	virtual := write("virtual-machine.oak", "vm := import('Virtual').createStandardVM()\ncode := '"+quote+"'\na := vm.run(code)\nb := vm.runBytecode(code, {sync:true})\nif a == ['closed','open','closed','locked','locked','closed'] & b == a { true -> print('OK'), _ -> print(string([a,b])) }\n")
	if out, err := run(cli, "--no-hints", virtual); err != nil || string(out) != "OK" {
		t.Fatalf("Virtual evaluation: %v\n%s", err, out)
	}
	if node, err := exec.LookPath("node"); err == nil {
		for _, fixture := range []struct{ entry, want, name string }{{entry, expected, "web-machine.js"}, {virtual, "OK", "web-virtual-machine.js"}} {
			js := filepath.Join(dir, fixture.name)
			if out, err := run(cli, "--no-hints", "build", "--web", "--entry", fixture.entry, "--output", js); err != nil {
				t.Fatalf("web build: %v\n%s", err, out)
			}
			if out, err := run(node, js); err != nil || string(out) != fixture.want {
				t.Fatalf("web execution %s: %v\n%s", fixture.name, err, out)
			}
		}
	}
}
