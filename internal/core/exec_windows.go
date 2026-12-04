//go:build windows

package core

import (
	"os/exec"
	"syscall"
)

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

// HideWindow hides the console window when starting a child process.
func HideWindow(cmd *exec.Cmd) { hideWindow(cmd) }
