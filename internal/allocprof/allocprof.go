package allocprof

// MAGALLOC churn instrumentation — env-gated, zero overhead when unset.
//
//	MAGALLOC=path  write a cumulative heap profile (alloc_space/alloc_objects
//	               are lifetime totals since process start) to path at exit.
//	               Read with: go tool pprof -sample_index=alloc_space -top BIN PATH
//	MAGSTAT=1      print lifetime MemStats totals to stderr at exit:
//	               TotalAlloc (bytes allocated since start), Mallocs (object
//	               count since start), HeapAlloc (live at exit).
//
// Deferred from main(): fires on normal return. os.Exit and external kill
// (timeout SIGKILL) bypass it — profiling runs must complete the workload.

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
)

// AtExit writes the opt-in allocation profile and statistics on normal exit.
func AtExit() {
	if p := os.Getenv("MAGALLOC"); p != "" {
		if f, err := os.Create(p); err == nil {
			runtime.GC()
			pprof.Lookup("heap").WriteTo(f, 0)
			f.Close()
		}
	}
	if os.Getenv("MAGSTAT") != "" {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		fmt.Fprintf(os.Stderr, "MAGSTAT TotalAlloc=%d Mallocs=%d HeapAlloc=%d\n",
			ms.TotalAlloc, ms.Mallocs, ms.HeapAlloc)
	}
}
