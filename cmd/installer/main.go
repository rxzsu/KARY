package main

import (
	"bytes"
	"embed"
	"encoding/json"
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

func (s *InstallerService) BrowseDir(current string) string {
	ps := `[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Add-Type -AssemblyName System.Windows.Forms; $d = New-Object System.Windows.Forms.FolderBrowserDialog; $d.Description = 'Выберите папку установки KARY';`
	if current != "" {
		ps += fmt.Sprintf(` $d.SelectedPath = '%s';`, strings.ReplaceAll(current, "'", "''"))
	}
	ps += ` if ($d.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) { Write-Output $d.SelectedPath }`
	cmd := exec.Command("powershell", "-NoProfile", "-STA", "-WindowStyle", "Hidden", "-Command", ps)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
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

func (s *InstallerService) Install(dir string, desktopShortcut bool) error {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		dir = s.DefaultDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("не удалось создать папку: %w", err)
	}

	s.emitProgress(10, "Чтение архива…")
	xzData, err := payloadFS.ReadFile("payload/kary.exe.xz")
	if err != nil {
		return err
	}
	xr, err := xz.NewReader(bytes.NewReader(xzData))
	if err != nil {
		return err
	}

	target := filepath.Join(dir, "kary.exe")
	tmp := target + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return fmt.Errorf("не удалось записать файл: %w", err)
	}

	s.emitProgress(35, "Распаковка KARY…")
	if _, err := io.Copy(out, xr); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)
		return err
	}
	_ = out.Close()

	s.emitProgress(75, "Установка…")
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("закройте запущенный KARY и повторите: %w", err)
	}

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
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}

func main() {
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
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if err := svc.Install(req.Dir, req.Shortcut); err != nil {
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
