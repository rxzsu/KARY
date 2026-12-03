//go:build !windows

package core

// SetLaunchAtLogin is a no-op outside Windows: autorun is a registry feature.
func SetLaunchAtLogin(enabled bool) error { return nil }
