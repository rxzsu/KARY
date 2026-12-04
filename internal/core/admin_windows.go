//go:build windows

package core

import "golang.org/x/sys/windows"

// IsAdmin reports whether the current process is running with elevated privileges.
func IsAdmin() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}
