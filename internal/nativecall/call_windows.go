//go:build windows

package nativecall

import "syscall"

// JITCallSupported reports whether Call can invoke an arbitrary
// native function pointer (required by the ___runtime_jit_call builtin).
const JITCallSupported = true

func Call(trap uintptr, args ...uintptr) (uintptr, uintptr, syscall.Errno) {
	return syscall.SyscallN(trap, args...)
}
