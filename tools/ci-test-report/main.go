// ci-test-report streams go test output and exposes bounded failure details as
// GitHub check annotations, which remain accessible when raw log downloads
// are unavailable. It preserves the test command's failure status.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strings"
)

type event struct {
	Action  string
	Package string
	Test    string
	Output  string
}

type reporter struct {
	out         io.Writer
	tails       map[string][]string
	timeoutHead map[string][]string
	active      map[string]map[string]bool
	annotations int
}

func newReporter(out io.Writer) *reporter {
	return &reporter{out: out, tails: make(map[string][]string), timeoutHead: make(map[string][]string), active: make(map[string]map[string]bool)}
}

func key(e event) string { return e.Package + "\x00" + e.Test }

// Keep logical lines, not whole test2json events: one event can contain both
// a huge generated-source line and the useful exception that follows it.
// Shortening each line before maintaining the tail preserves nearby errors
// and bounds memory even when Node prints a single multi-megabyte line.
func appendDiagnosticLines(tail []string, text string) []string {
	for _, line := range strings.SplitAfter(text, "\n") {
		if line == "" {
			continue
		}
		chars := []rune(line)
		if len(chars) > 320 {
			line = string(chars[:150]) + " [...long line truncated...] " + string(chars[len(chars)-150:])
		}
		tail = append(tail, line)
		if len(tail) > 16 {
			tail = tail[len(tail)-16:]
		}
	}
	return tail
}

func (r *reporter) handle(e event) {
	k := key(e)
	switch e.Action {
	case "run":
		if e.Test != "" {
			if r.active[e.Package] == nil {
				r.active[e.Package] = make(map[string]bool)
			}
			r.active[e.Package][e.Test] = true
		}
	case "output":
		// Prefix every line so test output cannot issue workflow commands.
		for _, line := range strings.SplitAfter(strings.ReplaceAll(e.Output, "\r", `\r`), "\n") {
			if line != "" {
				fmt.Fprint(r.out, "> ", line)
			}
		}
		r.tails[k] = appendDiagnosticLines(r.tails[k], e.Output)
		// Retain the start of a timeout stack, where the active operation is;
		// the ordinary bounded tail contains only deeply nested callers.
		if _, collecting := r.timeoutHead[k]; collecting || strings.Contains(e.Output, "panic: test timed out") {
			for _, line := range strings.SplitAfter(e.Output, "\n") {
				if len(r.timeoutHead[k]) >= 40 {
					break
				}
				if line != "" {
					short := appendDiagnosticLines(nil, line)
					r.timeoutHead[k] = append(r.timeoutHead[k], short...)
				}
			}
		}
	case "pass", "skip":
		delete(r.tails, k)
		delete(r.timeoutHead, k)
		if e.Test != "" {
			delete(r.active[e.Package], e.Test)
		} else {
			delete(r.active, e.Package)
		}
	case "fail":
		if r.annotations < 30 {
			detail := e.Package
			if e.Test != "" {
				detail += " / " + e.Test
			} else if len(r.active[e.Package]) > 0 {
				// A panic or timeout may terminate a package without emitting
				// a test-level fail event. Keep active names in annotations.
				names := make([]string, 0, len(r.active[e.Package]))
				for name := range r.active[e.Package] {
					names = append(names, name)
				}
				sort.Strings(names)
				total := len(names)
				if total > 10 {
					names = names[:10]
				}
				for i, name := range names {
					runes := []rune(name)
					if len(runes) > 120 {
						names[i] = string(runes[:120]) + "..."
					}
				}
				detail += fmt.Sprintf("\nTests still active (%d): %s", total, strings.Join(names, ", "))
			}
			if head := []rune(strings.Join(r.timeoutHead[k], "")); len(head) > 0 {
				if len(head) > 5000 {
					head = head[:5000]
				}
				detail += "\nTimeout stack start:\n" + string(head)
			}
			tail := []rune(strings.Join(r.tails[k], ""))
			if len(tail) > 6000 {
				// Protect the annotation size even for unusual Unicode output.
				detail += "\n" + string(tail[:3000]) + "\n[...truncated...]\n" + string(tail[len(tail)-3000:])
			} else {
				detail += "\n" + string(tail)
			}
			detail = strings.ReplaceAll(detail, "%", "%25")
			detail = strings.ReplaceAll(detail, "\r", "%0D")
			detail = strings.ReplaceAll(detail, "\n", "%0A")
			fmt.Fprintf(r.out, "\n::error title=Go test failure::%s\n", detail)
			r.annotations++
		}
		delete(r.tails, k)
		delete(r.timeoutHead, k)
		if e.Test != "" {
			delete(r.active[e.Package], e.Test)
		} else {
			delete(r.active, e.Package)
		}
	}
}

// stderrTail both sanitizes streamed tool output and retains a bounded tail
// for failures that occur before test2json can emit structured events.
type stderrTail struct {
	out  io.Writer
	last []byte
}

func (w *stderrTail) Write(p []byte) (int, error) {
	w.last = append(w.last, p...)
	if len(w.last) > 8192 {
		w.last = append([]byte(nil), w.last[len(w.last)-8192:]...)
	}
	text := strings.ReplaceAll(string(p), "\r", `\r`)
	for _, line := range strings.SplitAfter(text, "\n") {
		if line != "" {
			fmt.Fprint(w.out, "> ", line)
		}
	}
	return len(p), nil
}

func testArgs(mode string) ([]string, error) {
	switch mode {
	case "short":
		return []string{"test", "-short", "-json", "./..."}, nil
	case "full":
		return []string{"test", "-json", "./...", "-timeout", "35m"}, nil
	case "gui-presenter":
		return []string{"test", "-json", "-count=1", "-timeout=3m", "-run", "^TestGUIWin32PresenterFrames$", "."}, nil
	case "gui-renderer":
		return []string{"test", "-json", "-count=1", "-timeout=6m", "-run", "^TestGUIRenderer", "./test/go"}, nil
	case "gui-portable":
		return []string{"test", "-json", "-count=1", "-timeout=4m", "-run", "^TestGUI(RenderBufferReferenceParity|PixelRunReferenceParity|PixelValidationAndPlanning|PixelMaximumRunPlanning|ShaderWebGLContextProgramReuse)$", "./test/go"}, nil
	case "installer-parity":
		return []string{"test", "-json", "-count=1", "-timeout=4m", "-run", "^TestInstaller(BackgroundOptimizedParityAndContourCache|RetainedUIOverlayCache)$", "."}, nil
	default:
		return nil, fmt.Errorf("unknown test mode %q", mode)
	}
}

func execute(out io.Writer, stderr io.Writer, mode string) error {
	args, err := testArgs(mode)
	if err != nil {
		return err
	}
	cmd := exec.Command("go", args...)
	diagnostics := &stderrTail{out: stderr}
	cmd.Stderr = diagnostics
	stream, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	report := newReporter(out)
	scanner := bufio.NewScanner(stream)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for scanner.Scan() {
		var e event
		if err := json.Unmarshal(scanner.Bytes(), &e); err != nil {
			// Build/tool diagnostics may not be JSON; never treat them as
			// workflow commands or discard the command's eventual exit code.
			fmt.Fprintf(out, "> %s\n", scanner.Text())
			continue
		}
		report.handle(e)
	}
	if err := scanner.Err(); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return err
	}
	err = cmd.Wait()
	if err != nil && len(diagnostics.last) > 0 {
		e := event{Package: "go test toolchain", Action: "fail"}
		report.tails[key(e)] = []string{string(diagnostics.last)}
		report.handle(e)
	}
	return err
}

func main() {
	mode := "short"
	if len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "usage: ci-test-report [short|full|gui-presenter|gui-renderer|gui-portable|installer-parity]")
		os.Exit(2)
	}
	if len(os.Args) == 2 {
		mode = os.Args[1]
	}
	if err := execute(os.Stdout, os.Stderr, mode); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
