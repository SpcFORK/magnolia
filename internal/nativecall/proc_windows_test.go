//go:build windows

package nativecall

import (
	"os"
	"testing"
)

func TestWindowsSysprocResolutionAndCall(t *testing.T) {
	addr, err := Lookup("kernel32.dll", "GetCurrentProcessId")
	if err != nil || addr == 0 {
		t.Fatalf("resolve GetCurrentProcessId: addr=%#x err=%v", addr, err)
	}
	again, err := Lookup("kernel32.dll", "GetCurrentProcessId")
	if err != nil || again != addr {
		t.Fatalf("cached address: %#x, %v", again, err)
	}
	pid, _, _ := Call(addr)
	if int(pid) != os.Getpid() {
		t.Fatalf("got pid %d, want %d", pid, os.Getpid())
	}
	if _, err := Lookup("kernel32.dll", "MagnoliaMissingTestSymbol"); err == nil {
		t.Fatal("missing procedure unexpectedly resolved")
	}
}
