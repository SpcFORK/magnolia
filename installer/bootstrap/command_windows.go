package main

import (
	"os/exec"
	"syscall"
)

// The downloaded runtime is a console executable. Its built-in setup creates
// a GUI when no arguments are given, so avoid an extra console flashing open.
func configureInstallerCommand(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}
