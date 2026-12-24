//go:build windows

package main

import "syscall"

// oakJITCallSupported reports whether oakSyscallN can invoke an arbitrary
// native function pointer (required by the ___runtime_jit_call builtin).
const oakJITCallSupported = true

func oakSyscallN(trap uintptr, args ...uintptr) (uintptr, uintptr, syscall.Errno) {
	return syscall.SyscallN(trap, args...)
}
