//go:build !windows

package core

import (
	"os"
	"syscall"
)

func signalCoreGraceful(proc *os.Process) error {
	return proc.Signal(syscall.SIGTERM)
}
