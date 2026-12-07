//go:build windows

package core

import "testing"

func TestAutostartCommandQuotesPath(t *testing.T) {
	got := autostartCommand(`C:\Users\nsvl\AppData\Local\KARY\kary.exe`)
	want := `"C:\Users\nsvl\AppData\Local\KARY\kary.exe" --hidden`
	if got != want {
		t.Fatalf("command = %q, want %q", got, want)
	}
}
