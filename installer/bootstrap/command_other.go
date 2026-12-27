//go:build !windows

package main

import "os/exec"

func configureInstallerCommand(*exec.Cmd) {}
