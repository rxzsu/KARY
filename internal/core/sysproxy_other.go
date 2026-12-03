//go:build !windows

package core

// SetSystemProxy is a no-op outside Windows for now.
func SetSystemProxy(host string, port int, enable bool) error { return nil }
