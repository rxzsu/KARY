//go:build windows

package core

import (
	"os"

	"golang.org/x/sys/windows"
)

// signalCoreGraceful asks sing-box to shut down cleanly. The child is started
// in its own process group, so the event cannot reach KARY itself.
func signalCoreGraceful(proc *os.Process) error {
	return windows.GenerateConsoleCtrlEvent(windows.CTRL_BREAK_EVENT, uint32(proc.Pid))
}
