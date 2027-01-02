package runtime

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"sort"
	"strconv"
	"strings"
	"time"
)

// profile — magnolia profile <file.oak> [--vm] [--pprof]
//
// Phase timings (tokenize / parse / optimize / eval) plus a per-top-level
// statement wall table, slowest first. Complements the dev-side cost lab
// (bench/cost) with an Oak-facing command:
//
//	--vm      additionally run the program through the bytecode VM on a
//	          fresh context and report interpreter-vs-VM wall times
//	--pprof   capture runtime/pprof CPU + heap profiles next to the input
//	          (<file>.cpu.pprof / <file>.heap.pprof) for `go tool pprof`
//
// Legacy mode evaluates top-level statements individually and preloads libraries.
// Detailed mode uses normal macro preprocessing and a single evaluator run.
func runProfile() {
	args := os.Args[2:]
	useVM := false
	doPprof := false
	detail := false
	detailOptions := detailedProfileOptions{limit: 50}
	detailFlag := false
	path := ""
	for i, a := range args {
		if a == "--" {
			detailOptions.programArgs = append([]string(nil), args[i+1:]...)
			detailFlag = true
			break
		}
		switch a {
		case "--vm":
			useVM = true
		case "--pprof":
			doPprof = true
		case "--detail":
			detail = true
		default:
			if strings.HasPrefix(a, "--file=") {
				detailOptions.fileFilter = strings.TrimPrefix(a, "--file=")
				detailFlag = true
				continue
			}
			if strings.HasPrefix(a, "--scope=") {
				detailOptions.scopeFilter = strings.TrimPrefix(a, "--scope=")
				detailFlag = true
				continue
			}
			if strings.HasPrefix(a, "--json=") {
				detailOptions.jsonPath = strings.TrimPrefix(a, "--json=")
				if detailOptions.jsonPath == "" {
					fmt.Println("profile: --json requires a file path")
					os.Exit(2)
				}
				detailFlag = true
				continue
			}
			if strings.HasPrefix(a, "--limit=") {
				n, err := strconv.Atoi(strings.TrimPrefix(a, "--limit="))
				if err != nil || n < 0 {
					fmt.Println("profile: --limit must be a nonnegative integer")
					os.Exit(2)
				}
				detailOptions.limit = n
				detailFlag = true
				continue
			}
			if strings.HasPrefix(a, "--") {
				fmt.Println("profile: unknown flag " + a)
				os.Exit(2)
			}
			if path != "" {
				fmt.Println("profile: one file at a time")
				os.Exit(2)
			}
			path = a
		}
	}
	if path == "" {
		fmt.Println("usage: magnolia profile <file.oak> [--vm] [--pprof] [--detail] [--file=TEXT] [--scope=TEXT] [--limit=N] [--json=FILE] [-- ARG...]")
		os.Exit(2)
	}
	if detailFlag && !detail {
		fmt.Println("profile: --file, --scope, --limit, --json and -- arguments require --detail")
		os.Exit(2)
	}
	if detail {
		detailOptions.vm, detailOptions.pprof = useVM, doPprof
		if err := runDetailedProfile(path, detailOptions); err != nil {
			fmt.Fprintln(os.Stderr, "profile:", err)
			os.Exit(1)
		}
		return
	}
	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("profile:", err)
		os.Exit(1)
	}

	cpuFile := ""
	heapFile := ""
	if doPprof {
		base := strings.TrimSuffix(path, ".oak")
		cpuFile = base + ".cpu.pprof"
		heapFile = base + ".heap.pprof"
	}

	fmt.Printf("profile: %s (%d bytes)\n", path, len(src))

	ctx := NewContextWithCwd()
	defer ctx.Wait()
	ctx.LoadBuiltins()
	ctx.mustLoadAllLibs()
	ctx.currentFile = path

	t0 := time.Now()
	tokenizer := newTokenizer(string(src), path)
	tokens := tokenizer.tokenize()
	t1 := time.Now()
	parser := newParser(tokens)
	nodes, perr := parser.parse()
	if perr != nil {
		DisplayError(perr, DefaultErrorConfig())
		os.Exit(1)
	}
	t2 := time.Now()
	nodes = optimizeAST(nodes)
	t3 := time.Now()

	type row struct {
		line int
		kind string
		d    time.Duration
	}
	rows := make([]row, 0, len(nodes))
	var evalTotal time.Duration

	if cpuFile != "" {
		if cf, ce := os.Create(cpuFile); ce == nil {
			if he := pprof.StartCPUProfile(cf); he == nil {
				defer cf.Close()
			} else {
				cf.Close()
				cpuFile = ""
			}
		} else {
			cpuFile = ""
		}
	}

	ctx.Lock()
	runErr := error(nil)
	for _, nd := range nodes {
		st := time.Now()
		_, rerr := ctx.evalNodes([]astNode{nd})
		d := time.Since(st)
		evalTotal += d
		kind := fmt.Sprintf("%T", nd)
		if i := strings.Index(kind, "."); i >= 0 {
			kind = kind[i+1:]
		}
		kind = strings.TrimSuffix(kind, "Node")
		rows = append(rows, row{line: nd.pos().line, kind: kind, d: d})
		if rerr != nil {
			runErr = rerr
			break
		}
	}
	ctx.Unlock()

	if cpuFile != "" {
		pprof.StopCPUProfile()
		if heapFile != "" {
			if hf, he := os.Create(heapFile); he == nil {
				runtime.GC()
				pprof.WriteHeapProfile(hf)
				hf.Close()
			} else {
				heapFile = ""
			}
		}
	}

	if runErr != nil {
		DisplayError(runErr, DefaultErrorConfig())
		os.Exit(1)
	}

	total := t3.Sub(t0) + evalTotal
	msf := func(d time.Duration) float64 {
		return float64(d) / float64(time.Millisecond)
	}
	fmt.Printf("\n  %-10s %12s\n", "phase", "time")
	fmt.Printf("  %-10s %10.1fms\n", "tokenize", msf(t1.Sub(t0)))
	fmt.Printf("  %-10s %10.1fms\n", "parse", msf(t2.Sub(t1)))
	fmt.Printf("  %-10s %10.1fms\n", "optimize", msf(t3.Sub(t2)))
	fmt.Printf("  %-10s %10.1fms\n", "eval", msf(evalTotal))
	fmt.Printf("  %-10s %10.1fms\n", "total", msf(total))

	if len(rows) > 0 {
		sorted := make([]row, len(rows))
		copy(sorted, rows)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].d > sorted[j].d })
		fmt.Printf("\n  statements (slowest first, %d total):\n", len(sorted))
		for i := 0; i < len(sorted) && i < 15; i++ {
			r := sorted[i]
			pct := 0.0
			if evalTotal > 0 {
				pct = 100 * float64(r.d) / float64(evalTotal)
			}
			fmt.Printf("  %2d. line %4d  %10.1fms  %5.1f%%  %s\n", i+1, r.line, msf(r.d), pct, r.kind)
		}
	}

	if cpuFile != "" {
		fmt.Printf("\n  pprof: %s %s\n", cpuFile, heapFile)
	}

	if useVM {
		vctx := NewContextWithCwd()
		defer vctx.Wait()
		vctx.LoadBuiltins()
		vctx.mustLoadAllLibs()
		vctx.currentFile = path
		tv := time.Now()
		_, verr := vctx.EvalBytecode(strings.NewReader(string(src)))
		vmD := time.Since(tv)
		label := "vm total"
		if verr != nil {
			label = "vm total (errored)"
		}
		ratio := ""
		if vmD > 0 && evalTotal > 0 {
			ratio = fmt.Sprintf("  (%.2fx vs eval)", float64(evalTotal)/float64(vmD))
		}
		fmt.Printf("\n  %-10s %10.1fms%s\n", label, msf(vmD), ratio)
	}
}
