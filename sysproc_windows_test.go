//go:build windows

package main

import (
	"os"
	"testing"
)

func TestWindowsSysprocResolutionAndCall(t *testing.T) {
	addr, err := lookupSysProc("kernel32.dll", "GetCurrentProcessId")
	if err != nil || addr == 0 {
		t.Fatalf("resolve GetCurrentProcessId: addr=%#x err=%v", addr, err)
	}
	again, err := lookupSysProc("kernel32.dll", "GetCurrentProcessId")
	if err != nil || again != addr {
		t.Fatalf("cached address: %#x, %v", again, err)
	}
	pid, _, _ := oakSyscallN(addr)
	if int(pid) != os.Getpid() {
		t.Fatalf("got pid %d, want %d", pid, os.Getpid())
	}
	if _, err := lookupSysProc("kernel32.dll", "MagnoliaMissingTestSymbol"); err == nil {
		t.Fatal("missing procedure unexpectedly resolved")
	}
}
