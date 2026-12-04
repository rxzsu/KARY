//go:build !windows

package core

import "os/exec"

func hideWindow(cmd *exec.Cmd) {}

// HideWindow is a no-op outside Windows.
func HideWindow(cmd *exec.Cmd) {}
