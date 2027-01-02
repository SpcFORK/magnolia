package runtime

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func readDetailReport(t *testing.T, path string) detailedProfileReport {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var report detailedProfileReport
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	return report
}

func TestDetailedProfileFunctionsMacrosAndImports(t *testing.T) {
	dir := t.TempDir()
	entry := filepath.Join(dir, "entry.oak")
	imported := filepath.Join(dir, "helper.oak")
	jsonPath := filepath.Join(dir, "report.json")
	if err := os.WriteFile(imported, []byte("fn compute(x) { result := x * 2, result + 1 }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	source := `mc twice(n) string(n * 2)
h := import('./helper.oak')
a := twice(3)
b := h.compute(a)
c := h.compute(b)
c`
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	if err := runDetailedProfile(entry, detailedProfileOptions{jsonPath: jsonPath, limit: 1, vm: true}); err != nil {
		t.Fatal(err)
	}
	report := readDetailReport(t, jsonPath)
	if report.Error != "" || report.VMError != "" || report.VMTotalNs == nil {
		t.Fatalf("report errors: %+v", report)
	}
	var foundDecl, foundCall bool
	for _, row := range report.Rows {
		if row.File == imported && row.Scope == "compute" && row.Kind == "declaration" && row.Label == "result" {
			foundDecl = true
			// Short operations can measure zero on platforms with a coarser
			// monotonic clock; durations must still be internally consistent.
			if row.Calls != 2 || row.Line != 1 || row.TotalNs < 0 || row.MaxNs < 0 || row.MaxNs > row.TotalNs || row.ParentID == 0 {
				t.Fatalf("bad declaration row: %+v", row)
			}
		}
		if row.File == entry && row.Kind == "call" && row.Label == "compute" {
			foundCall = true
		}
	}
	if !foundDecl || !foundCall {
		t.Fatalf("missing imported declaration or call: %+v", report.Rows)
	}
}

func TestDetailedProfileReportsRuntimeErrors(t *testing.T) {
	dir := t.TempDir()
	entry, out := filepath.Join(dir, "error.oak"), filepath.Join(dir, "out.json")
	if err := os.WriteFile(entry, []byte("a := 5\nmissingFunction(a)"), 0600); err != nil {
		t.Fatal(err)
	}
	err := runDetailedProfile(entry, detailedProfileOptions{jsonPath: out})
	if err == nil {
		t.Fatal("expected evaluation error")
	}
	report := readDetailReport(t, out)
	if report.Error == "" || len(report.Rows) == 0 {
		t.Fatalf("missing partial report: %+v", report)
	}
	if err := runDetailedProfile(entry, detailedProfileOptions{jsonPath: entry}); err == nil {
		t.Fatal("source overwrite allowed")
	}
	data, _ := os.ReadFile(entry)
	if !strings.Contains(string(data), "missingFunction") {
		t.Fatal("source overwritten")
	}
}

func TestDetailedProfileConcurrentAggregation(t *testing.T) {
	profiler := newDetailProfiler()
	tokenizer := newTokenizer("x := 1", "thread.oak")
	parser := newParser(tokenizer.tokenize())
	nodes, err := parser.parse()
	if err != nil {
		t.Fatal(err)
	}
	profiler.indexNodes(nodes)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := NewContext(t.TempDir())
			ctx.LoadBuiltins()
			ctx.eng.detailProfile.Store(profiler)
			for j := 0; j < 30; j++ {
				if _, rerr := ctx.evalNodes(nodes); rerr != nil {
					t.Error(rerr)
					return
				}
			}
		}()
	}
	wg.Wait()
	rows := profiler.snapshot("thread.oak", "")
	for _, row := range rows {
		if row.Kind == "declaration" && row.Label == "x" {
			if row.Calls != 240 {
				t.Fatalf("got %d calls, want 240", row.Calls)
			}
			return
		}
	}
	t.Fatalf("declaration missing: %+v", rows)
}

func TestDetailedProfileWorker(t *testing.T) {
	dir := t.TempDir()
	entry, out := filepath.Join(dir, "worker.oak"), filepath.Join(dir, "out.json")
	src := `worker := import('worker')
worker.task(:answer, fn(_) { value := 42, value })
if worker.main?() -> {
 w := worker.spawn()
 w.run(:answer, ?, fn(result) w.terminate())
}`
	if err := os.WriteFile(entry, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	if err := runDetailedProfile(entry, detailedProfileOptions{jsonPath: out, limit: 1}); err != nil {
		t.Fatal(err)
	}
	report := readDetailReport(t, out)
	for _, row := range report.Rows {
		if row.File == entry && row.Kind == "declaration" && row.Label == "value" && row.Calls > 0 {
			return
		}
	}
	t.Fatalf("worker task declaration missing: %+v", report.Rows)
}
