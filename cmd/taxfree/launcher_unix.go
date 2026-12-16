//go:build darwin || linux

package main

import (
	"os/exec"
	"syscall"
)

func configureLauncher(cmd *exec.Cmd) {
	// Give the supervisor a chance to tear down the new session's process
	// group on MCP cancellation. WaitDelay bounds the grace period.
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
}
