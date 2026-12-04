//go:build !windows

package core

import "os"

// IsAdmin reports whether the current process is running as root.
func IsAdmin() bool {
	return os.Geteuid() == 0
}
