package runtime

import (
	"syscall"

	"github.com/spcfork/magnolia/internal/nativecall"
)

// Keep the runtime's native-call interface small while platform-specific
// symbol resolution and call trampolines live together in internal/nativecall.
const oakJITCallSupported = nativecall.JITCallSupported

func lookupSysProc(library, name string) (uintptr, error) {
	return nativecall.Lookup(library, name)
}

func oakSyscallN(trap uintptr, args ...uintptr) (uintptr, uintptr, syscall.Errno) {
	return nativecall.Call(trap, args...)
}
