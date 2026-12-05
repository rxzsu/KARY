package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ulikunitz/xz"
	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows/registry"
)

//go:embed payload/kary.exe.xz
var payloadFS embed.FS

//go:embed frontend/*
var uiFS embed.FS

var InstallerVersion = "2026.12.03"

type InstallerService struct {
	app *application.App
	win *application.WebviewWindow
}

func (s *InstallerService) DefaultDir() string {
	if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\KARY`, registry.QUERY_VALUE); err == nil {
		defer k.Close()
		if saved, _, err := k.GetStringValue("InstallDir"); err == nil && saved != "" {
			return saved
		}
	}
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		home, _ := os.UserHomeDir()
		localAppData = filepath.Join(home, "AppData", "Local")
	}
	return filepath.Join(localAppData, "KARY")
}

func (s *InstallerService) Close() {
	if s.app != nil {
		s.app.Quit()
	}
}

func hideChildConsole(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

func cleanupInstallerCopy() {
	path, err := os.Executable()
	if err != nil {
		return
	}
	go func() {
		for i := 0; i < 20; i++ {
			if err := os.Remove(path); err == nil || os.IsNotExist(err) {
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
	}()
}

func (s *InstallerService) BrowseDir(current string) string {
	ps := `[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Add-Type -AssemblyName System.Windows.Forms; $d = New-Object System.Windows.Forms.FolderBrowserDialog; $d.Description = 'Выберите папку установки KARY';`
	if current != "" {
		ps += fmt.Sprintf(` $d.SelectedPath = '%s';`, strings.ReplaceAll(current, "'", "''"))
	}
	ps += ` if ($d.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) { Write-Output $d.SelectedPath }`
	cmd := exec.Command("powershell", "-NoProfile", "-STA", "-WindowStyle", "Hidden", "-Command", ps)
	hideChildConsole(cmd)
	out, err := cmd.Output()
	if err != nil {
		return current
	}
	picked := strings.TrimSpace(string(out))
	if picked == "" {
		return current
	}
	return picked
}

var installPayload = func() ([]byte, error) { return payloadFS.ReadFile("payload/kary.exe.xz") }
var replaceFile = os.Rename

func (s *InstallerService) Install(dir string, desktopShortcut bool, waitPID int) error {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		dir = s.DefaultDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("не удалось создать папку: %w", err)
	}

	s.emitProgress(10, "Чтение архива…")
	xzData, err := installPayload()
	if err != nil {
		return err
	}
	xr, err := xz.NewReader(bytes.NewReader(xzData))
	if err != nil {
		return err
	}

	s.emitProgress(35, "Распаковка KARY…")
	s.emitProgress(75, "Установка…")
	if waitPID > 0 {
		s.emitProgress(80, "Ожидание завершения KARY…")
	}
	if err := installPayloadFile(dir, xr, waitPID); err != nil {
		return err
	}
	target := filepath.Join(dir, "kary.exe")

	s.emitProgress(90, "Создание ярлыков…")
	_ = createShortcut(target, "Programs", "KARY.lnk")
	if desktopShortcut {
		_ = createShortcut(target, "Desktop", "KARY.lnk")
	}

	if k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\KARY`, registry.SET_VALUE); err == nil {
		_ = k.SetStringValue("InstallDir", dir)
		_ = k.Close()
	}

	s.emitProgress(100, "Готово")
	cleanupInstallerCopy()
	return nil
}

func waitForProcess(pid int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		cmd := exec.Command("tasklist", "/FI", fmt.Sprintf("PID eq %d", pid), "/FO", "CSV", "/NH")
		hideChildConsole(cmd)
		out, err := cmd.Output()
		if err == nil && !strings.Contains(string(out), fmt.Sprintf("\"%d\"", pid)) {
			return nil
		}
		time.Sleep(300 * time.Millisecond)
	}
	return fmt.Errorf("KARY не завершился за отведённое время; установка отменена")
}

var waitForProcessFn = waitForProcess

func installPayloadFile(dir string, payload io.Reader, waitPID int) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	target := filepath.Join(dir, "kary.exe")
	tmp := target + ".new"
	backup := target + ".previous"
	_ = os.Remove(tmp)
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err = io.Copy(out, payload); err == nil {
		err = out.Sync()
	}
	closeErr := out.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	fi, err := os.Stat(tmp)
	if err != nil || fi.Size() == 0 {
		_ = os.Remove(tmp)
		return errors.New("распакованный файл KARY пуст или недоступен")
	}
	if waitPID > 0 {
		if err := waitForProcessFn(waitPID, 30*time.Second); err != nil {
			_ = os.Remove(tmp)
			return err
		}
	}
	_ = os.Remove(backup)
	hadPrevious := false
	if _, err := os.Stat(target); err == nil {
		if err = replaceFile(target, backup); err != nil {
			_ = os.Remove(tmp)
			return err
		}
		hadPrevious = true
	} else if !os.IsNotExist(err) {
		_ = os.Remove(tmp)
		return err
	}
	if err = replaceFile(tmp, target); err != nil {
		_ = os.Remove(tmp)
		if hadPrevious {
			if restoreErr := replaceFile(backup, target); restoreErr != nil {
				return fmt.Errorf("установка не удалась (%v); восстановление тоже не удалось: %w", err, restoreErr)
			}
		}
		return fmt.Errorf("замена не удалась, предыдущая версия восстановлена: %w", err)
	}
	if hadPrevious {
		_ = os.Remove(backup)
	}
	return nil
}

func (s *InstallerService) Launch(dir string) error {
	target := filepath.Join(strings.TrimSpace(dir), "kary.exe")
	cmd := exec.Command(target)
	if err := cmd.Start(); err != nil {
		return err
	}
	s.Close()
	return nil
}

func (s *InstallerService) emitProgress(pct int, text string) {
	if s.app != nil {
		s.app.Event.Emit("installer:progress", map[string]any{
			"pct":  pct,
			"text": text,
		})
	}
}

func createShortcut(target, specialFolder, name string) error {
	ps := fmt.Sprintf(
		`$dir=[Environment]::GetFolderPath('%s'); if ($dir) { $lnk=Join-Path $dir '%s'; $s=(New-Object -COM WScript.Shell).CreateShortcut($lnk); $s.TargetPath='%s'; $s.WorkingDirectory='%s'; $s.IconLocation='%s,0'; $s.Save() }`,
		specialFolder,
		strings.ReplaceAll(name, "'", "''"),
		strings.ReplaceAll(target, "'", "''"),
		strings.ReplaceAll(filepath.Dir(target), "'", "''"),
		strings.ReplaceAll(target, "'", "''"),
	)
	cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", ps)
	hideChildConsole(cmd)
	return cmd.Run()
}

func main() {
	waitPID := 0
	for i := 1; i < len(os.Args)-1; i++ {
		if os.Args[i] == "--wait-pid" {
			waitPID, _ = strconv.Atoi(os.Args[i+1])
		}
	}
	subFS, err := fs.Sub(uiFS, "frontend")
	if err != nil {
		log.Fatal(err)
	}
	svc := &InstallerService{}
	fileHandler := application.AssetFileServerFS(subFS)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/default-dir", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"dir":     svc.DefaultDir(),
			"version": InstallerVersion,
		})
	})
	mux.HandleFunc("/api/browse", func(w http.ResponseWriter, r *http.Request) {
		cur := r.URL.Query().Get("dir")
		_ = json.NewEncoder(w).Encode(map[string]string{"dir": svc.BrowseDir(cur)})
	})
	mux.HandleFunc("/api/install", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Dir      string `json:"dir"`
			Shortcut bool   `json:"shortcut"`
			WaitPID  int    `json:"waitPid"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.WaitPID == 0 {
			req.WaitPID = waitPID
		}
		if err := svc.Install(req.Dir, req.Shortcut, req.WaitPID); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})
	mux.HandleFunc("/api/launch", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Dir string `json:"dir"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		_ = svc.Launch(req.Dir)
	})
	mux.HandleFunc("/api/close", func(w http.ResponseWriter, r *http.Request) {
		svc.Close()
	})
	mux.HandleFunc("/api/move", func(w http.ResponseWriter, r *http.Request) {
		dx, _ := strconv.Atoi(r.URL.Query().Get("dx"))
		dy, _ := strconv.Atoi(r.URL.Query().Get("dy"))
		if svc.win != nil && (dx != 0 || dy != 0) {
			x, y := svc.win.Position()
			svc.win.SetPosition(x+dx, y+dy)
		}
	})
	mux.Handle("/", fileHandler)

	app := application.New(application.Options{
		Name: "KARY Installer",
		Assets: application.AssetOptions{
			Handler: mux,
		},
	})
	svc.app = app

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Установка KARY",
		Width:            520,
		Height:           420,
		DisableResize:    true,
		Frameless:        true,
		BackgroundColour: application.NewRGBA(5, 5, 6, 255),
		URL:              "/",
	})
	svc.win = win

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
