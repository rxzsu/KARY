//go:build windows

package core

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

func hideWindow(cmd *exec.Cmd) {
	// CREATE_NEW_PROCESS_GROUP lets Stop() send CTRL_BREAK_EVENT to sing-box
	// only, so the core can close its TUN interface before exiting.
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: windows.CREATE_NO_WINDOW | windows.CREATE_NEW_PROCESS_GROUP,
	}
}

// HideWindow hides the console window when starting a child process.
func HideWindow(cmd *exec.Cmd) { hideWindow(cmd) }
