//go:build windows

package core

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/windows/registry"
)

const (
	autostartKey  = `Software\Microsoft\Windows\CurrentVersion\Run`
	autostartName = "KARY"
)

// SetLaunchAtLogin registers or removes KARY in the current user's autorun.
func SetLaunchAtLogin(enabled bool) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, autostartKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("открыть автозапуск: %w", err)
	}
	defer k.Close()

	if !enabled {
		err := k.DeleteValue(autostartName)
		if err != nil && !errors.Is(err, registry.ErrNotExist) {
			return fmt.Errorf("убрать из автозапуска: %w", err)
		}
		return nil
	}

	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("путь до kary.exe: %w", err)
	}
	return k.SetStringValue(autostartName, autostartCommand(exe))
}

// autostartCommand quotes the executable path so spaces in %APPDATA% work and
// asks the app to boot into the tray: at login the tunnel matters, not the window.
// Windows paths cannot contain a double quote, so no escaping is needed.
func autostartCommand(exe string) string {
	return `"` + exe + `" --hidden`
}
