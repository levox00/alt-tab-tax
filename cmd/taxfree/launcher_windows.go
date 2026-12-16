package main

import (
	"os/exec"

	"golang.org/x/sys/windows"
)

func configureLauncher(cmd *exec.Cmd) {
	cmd.SysProcAttr = &windows.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
}
