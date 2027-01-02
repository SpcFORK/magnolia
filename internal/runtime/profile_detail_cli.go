package runtime

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"
	"time"
)

type detailedProfileOptions struct {
	fileFilter, scopeFilter, jsonPath string
	limit                             int
	vm, pprof                         bool
	programArgs                       []string
}

type detailedProfileReport struct {
	Version     int                `json:"version"`
	Mode        string             `json:"mode"`
	Source      string             `json:"source"`
	Timing      string             `json:"timing"`
	Limitations []string           `json:"limitations"`
	PhasesNs    map[string]int64   `json:"phases_ns"`
	FileFilter  string             `json:"file_filter,omitempty"`
	ScopeFilter string             `json:"scope_filter,omitempty"`
	Rows        []detailProfileRow `json:"rows"`
	Error       string             `json:"error,omitempty"`
	VMTotalNs   *int64             `json:"vm_total_ns,omitempty"`
	VMError     string             `json:"vm_error,omitempty"`
}

func runDetailedProfile(path string, opts detailedProfileOptions) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	src, err := os.ReadFile(abs)
	if err != nil {
		return err
	}
	if opts.jsonPath != "" {
		output, err := filepath.Abs(opts.jsonPath)
		if err != nil {
			return err
		}
		if output == abs {
			return fmt.Errorf("JSON output must not overwrite the source")
		}
		if a, e := os.Stat(abs); e == nil {
			if b, e := os.Stat(output); e == nil && os.SameFile(a, b) {
				return fmt.Errorf("JSON output must not overwrite the source")
			}
		}
	}
	ctx := NewContext(filepath.Dir(abs))
	ctx.currentFile = abs
	ctx.eng.argsOverride = append([]string{os.Args[0], path}, opts.programArgs...)
	ctx.eng.entryFile = abs
	ctx.eng.entryDone = make(chan struct{})
	defer ctx.Wait()
	defer ctx.eng.markEntryDone()
	ctx.LoadBuiltins()

	phases := make(map[string]int64)
	started := time.Now()
	tokenizer := newTokenizer(string(src), abs)
	tokens := tokenizer.tokenize()
	phases["tokenize"] = time.Since(started).Nanoseconds()
	started = time.Now()
	expanded, declarations, err := ctx.preprocessMacros(string(src), tokens, abs)
	if err != nil {
		return err
	}
	if expanded != string(src) {
		tokenizer = newTokenizer(expanded, abs)
		tokens = tokenizer.tokenize()
	}
	phases["macro_expand"] = time.Since(started).Nanoseconds()
	started = time.Now()
	parser := newParser(tokens)
	nodes, err := parser.parse()
	if err != nil {
		return err
	}
	phases["parse"] = time.Since(started).Nanoseconds()
	if declarations != nil {
		ctx.macroDeclarations = declarations
	}
	started = time.Now()
	nodes = optimizeAST(nodes)
	phases["optimize"] = time.Since(started).Nanoseconds()
	profiler := newDetailProfiler()
	started = time.Now()
	profiler.indexNodes(nodes)
	phases["index"] = time.Since(started).Nanoseconds()

	var cpu *os.File
	var cpuPath, heapPath string
	if opts.pprof {
		base := strings.TrimSuffix(abs, ".oak")
		cpuPath, heapPath = base+".cpu.pprof", base+".heap.pprof"
		if opts.jsonPath != "" {
			out, _ := filepath.Abs(opts.jsonPath)
			if out == cpuPath || out == heapPath {
				return fmt.Errorf("JSON output conflicts with pprof output")
			}
		}
		cpu, err = os.Create(cpuPath)
		if err != nil {
			return err
		}
		if err = pprof.StartCPUProfile(cpu); err != nil {
			cpu.Close()
			return err
		}
	}
	ctx.eng.detailProfile.Store(profiler)
	fmt.Printf("profile detail: %s (%d bytes)\n", abs, len(src))
	started = time.Now()
	_, runErr := ctx.evalNodes(nodes)
	phases["eval"] = time.Since(started).Nanoseconds()
	ctx.eng.markEntryDone()
	started = time.Now()
	ctx.Wait()
	phases["wait"] = time.Since(started).Nanoseconds()
	if cpu != nil {
		pprof.StopCPUProfile()
		if err := cpu.Close(); err != nil {
			return err
		}
		hf, err := os.Create(heapPath)
		if err != nil {
			return err
		}
		runtime.GC()
		writeErr := pprof.WriteHeapProfile(hf)
		closeErr := hf.Close()
		if writeErr != nil {
			return writeErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	report := detailedProfileReport{
		Version: 1, Mode: "interpreter", Source: abs, Timing: "inclusive_wall_ns",
		Limitations: []string{
			"Includes profiling overhead and nested evaluations; rows overlap and must not be summed.",
			"Tail-call thunks may return before the callee is evaluated; callee rows are separate.",
			"Only interpreter AST nodes actually dispatched are counted; optimized and inlined nodes may be absent.",
			"Concurrent work can overlap and cause totals to exceed elapsed wall time.",
			"Macro-expanded positions refer to expanded source; native builtins and bytecode instructions are not broken down.",
			"Parent IDs describe lexical AST containment, not a dynamic call graph; filtered or unexecuted parents may be absent.",
		},
		PhasesNs: phases, FileFilter: opts.fileFilter, ScopeFilter: opts.scopeFilter,
		Rows: profiler.snapshot(opts.fileFilter, opts.scopeFilter),
	}
	if runErr != nil {
		report.Error = runErr.Error()
	}
	if opts.vm && runErr == nil {
		vctx := NewContext(filepath.Dir(abs))
		vctx.currentFile = abs
		vctx.eng.argsOverride = append([]string{os.Args[0], path}, opts.programArgs...)
		vctx.eng.entryFile = abs
		vctx.eng.entryDone = make(chan struct{})
		vctx.LoadBuiltins()
		started = time.Now()
		_, vmErr := vctx.EvalBytecode(strings.NewReader(string(src)))
		vctx.eng.markEntryDone()
		vctx.Wait()
		vmNs := time.Since(started).Nanoseconds()
		report.VMTotalNs = &vmNs
		if vmErr != nil {
			report.VMError = vmErr.Error()
		}
	}
	fmt.Printf("\n  phases (ms): tokenize %.3f  macro %.3f  parse %.3f  optimize %.3f  index %.3f  eval %.3f  wait %.3f\n",
		float64(phases["tokenize"])/1e6, float64(phases["macro_expand"])/1e6,
		float64(phases["parse"])/1e6, float64(phases["optimize"])/1e6,
		float64(phases["index"])/1e6, float64(phases["eval"])/1e6, float64(phases["wait"])/1e6)
	fmt.Printf("  interpreter AST sites: %d (inclusive wall time; overlapping; instrumentation adds overhead)\n", len(report.Rows))
	count := len(report.Rows)
	if opts.limit > 0 && count > opts.limit {
		count = opts.limit
	}
	for _, r := range report.Rows[:count] {
		mean := float64(r.TotalNs) / float64(r.Calls) / 1000
		fmt.Printf("  #%d parent=%d %s:%d:%d scope=%s %s/%s %s calls=%d total=%.3fms avg=%.2fus max=%.2fus\n",
			r.ID, r.ParentID, r.File, r.Line, r.Column, r.Scope, r.Category, r.Kind, r.Label,
			r.Calls, float64(r.TotalNs)/1e6, mean, float64(r.MaxNs)/1000)
	}
	if count < len(report.Rows) {
		fmt.Printf("  ... %d more; use --limit=0 or --json=FILE\n", len(report.Rows)-count)
	}
	if report.VMTotalNs != nil {
		fmt.Printf("  VM comparison: %.3fms (includes parse, compile and wait; separate uninstrumented run)", float64(*report.VMTotalNs)/1e6)
		if report.VMError != "" {
			fmt.Printf(" error: %s", report.VMError)
		}
		fmt.Println()
	}
	if cpuPath != "" {
		fmt.Printf("  pprof: %s %s\n", cpuPath, heapPath)
	}
	if opts.jsonPath != "" {
		data, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(opts.jsonPath, append(data, '\n'), 0644); err != nil {
			return err
		}
		fmt.Printf("  JSON: %s\n", opts.jsonPath)
	}
	if runErr != nil {
		return runErr
	}
	if report.VMError != "" {
		return fmt.Errorf("VM comparison: %s", report.VMError)
	}
	return nil
}
