//go:build windows

package core

import (
	"os"

	"golang.org/x/sys/windows"
)

var (
	kernel32          = windows.NewLazySystemDLL("kernel32.dll")
	procAttachConsole = kernel32.NewProc("AttachConsole")
	procFreeConsole   = kernel32.NewProc("FreeConsole")
)

// signalCoreGraceful asks sing-box to shut down cleanly. The child is started
// in its own process group and with a hidden console, so KARY temporarily
// attaches to that console and sends CTRL_BREAK to the child's group only.
func signalCoreGraceful(proc *os.Process) error {
	attached := false
	if r1, _, err := procAttachConsole.Call(uintptr(proc.Pid)); r1 != 0 {
		attached = true
	} else if err != nil && err != windows.ERROR_ACCESS_DENIED {
		return err
	}
	if attached {
		defer procFreeConsole.Call()
	}
	return windows.GenerateConsoleCtrlEvent(windows.CTRL_BREAK_EVENT, uint32(proc.Pid))
}
