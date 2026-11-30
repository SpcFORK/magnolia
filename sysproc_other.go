//go:build !windows && (!linux || !cgo)

package main

import "fmt"

// lookupSysProc is the stub for platforms without cgo-backed dynamic library
// loading. Native shared-library sysproc requires Windows or Linux with cgo.
func lookupSysProc(library, name string) (uintptr, error) {
	return 0, fmt.Errorf("native shared-library sysproc requires Windows or Linux with cgo enabled")
}
