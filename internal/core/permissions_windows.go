//go:build windows

package core

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

func restrictFile(path string, directory bool) error {
	// Resolve the current account SID so only it and administrators can access app data.
	perms := "F"
	if directory {
		perms = "(OI)(CI)F"
	}
	ps := `$sid=[System.Security.Principal.WindowsIdentity]::GetCurrent().User.Value; icacls.exe ` + quotePowerShell(filepath.Clean(path)) + ` /inheritance:r /grant:r ("*${sid}:` + perms + `") "*S-1-5-18:` + perms + `" "*S-1-5-32-544:` + perms + `"`
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", ps)
	hideWindow(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ограничить ACL %q: %w (%s)", path, err, out)
	}
	return nil
}

func quotePowerShell(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
