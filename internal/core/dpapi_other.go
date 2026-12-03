//go:build !windows

package core

// On non-Windows platforms secrets stay as-is: the app only ships for Windows.
func protectSecret(s string) (string, error)   { return s, nil }
func unprotectSecret(s string) (string, error) { return s, nil }
