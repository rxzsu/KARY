package main

import (
	"embed"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/nsvl/kary/internal/assets"
	"github.com/nsvl/kary/internal/core"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// AppVersion and BuildVersion are injected by the release workflows through
// -ldflags "-X main.AppVersion=... -X main.BuildVersion=...". Local builds keep
// "dev", which never looks like a published release.
var (
	AppVersion   = "dev"
	BuildVersion = "dev"
)

var coreVersion = assets.CoreVersion

//go:embed all:frontend/dist
var embeddedFS embed.FS

//go:embed build/windows/icon.ico
var trayIcon []byte

func main() {
	defer func() {
		_ = core.SetSystemProxy("", 0, false)
	}()
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	dataDir := filepath.Join(configDir, "KARY")

	var logFile *os.File
	if f, err := os.OpenFile(filepath.Join(dataDir, "kary.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
		logFile = f
		defer f.Close()
		log.SetOutput(io.MultiWriter(os.Stderr, f))
	}

	store := core.NewStore(dataDir)
	corePath, err := assets.ExtractCore(filepath.Join(dataDir, "bin"))
	if err != nil {
		log.Fatalf("не удалось распаковать ядро: %v", err)
	}

	var app *application.App
	emit := func(name string, data any) {
		if logFile != nil {
			if entry, ok := data.(core.LogEntry); ok && name == "core:log" {
				fmt.Fprintf(logFile, "[%s] %s\n", entry.Level, entry.Message)
			}
		}
		if app != nil {
			app.Event.Emit(name, data)
		}
	}

	mgr := core.NewManager(store, corePath, emit)
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		_ = mgr.Stop()
		os.Exit(0)
	}()
	if err := mgr.Load(); err != nil {
		log.Printf("настройки не загрузились: %v", err)
	}
	if err := mgr.ApplyLaunchAtLogin(); err != nil {
		log.Printf("автозапуск: %v", err)
	}

	svc := NewCoreService(mgr)
	svc.startAutoUpdate()
	if mgr.Settings().AutoConnect {
		go func() {
			if err := mgr.Start(); err != nil {
				log.Printf("автоподключение: %v", err)
			}
		}()
	}

	// Started by the autorun entry or StartMinimized setting: stay in the tray.
	startHidden := mgr.Settings().StartMinimized
	for _, arg := range os.Args[1:] {
		if arg == "--hidden" {
			startHidden = true
			break
		}
	}

	options := application.Options{
		Name:        "KARY",
		Description: "KARY — клиент на базе sing-box",
		Services: []application.Service{
			application.NewService(svc),
		},
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(embeddedFS),
			Middleware: compressedAssetMiddleware(embeddedFS),
		},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: false,
		},
	}
	if singleInstanceEnabled {
		// A second launch must focus the running window instead of failing with
		// "port is already in use".
		options.SingleInstance = &application.SingleInstanceOptions{
			UniqueID: "com.kary.desktop",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				// The callback arrives on a reader goroutine; window creation has to
				// happen on the main thread or the app can die under the race.
				application.InvokeSync(func() { svc.ShowMainWindow() })
			},
		}
	}
	app = application.New(options)

	mainWin := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "KARY",
		Width:            1120,
		Height:           740,
		MinWidth:         940,
		MinHeight:        620,
		Frameless:        true,
		Hidden:           startHidden,
		BackgroundColour: application.NewRGB(9, 10, 16),
		InitialPosition:  application.WindowCentered,
		URL:              "/",
		Windows: application.WindowsWindow{
			Theme: application.Dark,
		},
	})
	svc.app = app
	svc.mainWin = mainWin
	if startHidden {
		// WebviewWindowOptions.Hidden is only honoured on macOS, and the native
		// window is built inside app.Run, so hide once now and once more when it
		// actually exists.
		mainWin.Hide()
		go func() {
			for _, delay := range []time.Duration{50, 150, 400, 900} {
				time.Sleep(delay * time.Millisecond)
				mainWin.Hide()
			}
		}()
	}

	menu := app.NewMenu()
	menu.Add("Подключить / Отключить").OnClick(func(_ *application.Context) {
		if mgr.State().Running {
			_ = mgr.Stop()
		} else {
			_ = mgr.Start()
		}
	})
	menu.Add("Показать окно").OnClick(func(_ *application.Context) {
		svc.ShowMainWindow()
	})
	menu.AddSeparator()
	menu.Add("Выход").OnClick(func(_ *application.Context) {
		app.Quit()
	})

	tray := app.SystemTray.New()
	tray.SetIcon(trayIcon)
	tray.SetTooltip("KARY")
	tray.SetMenu(menu)
	tray.OnClick(func() {
		svc.ShowMainWindow()
	})

	if err := app.Run(); err != nil {
		log.Printf("app: %v", err)
	}
	svc.stopAutoUpdate()
	mgr.Shutdown()
}
