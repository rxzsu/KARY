package main

import (
	"embed"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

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

	store := core.NewStore(dataDir)
	corePath, err := assets.ExtractCore(filepath.Join(dataDir, "bin"))
	if err != nil {
		log.Fatalf("не удалось распаковать ядро: %v", err)
	}

	var app *application.App
	emit := func(name string, data any) {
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

	app = application.New(application.Options{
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
	})

	mainWin := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "KARY",
		Width:            1120,
		Height:           740,
		MinWidth:         940,
		MinHeight:        620,
		Frameless:        true,
		BackgroundColour: application.NewRGB(9, 10, 16),
		InitialPosition:  application.WindowCentered,
		URL:              "/",
		Windows: application.WindowsWindow{
			Theme: application.Dark,
		},
	})
	svc.app = app
	svc.mainWin = mainWin

	menu := app.NewMenu()
	menu.Add("Подключить / Отключить").OnClick(func(_ *application.Context) {
		if mgr.State().Running {
			_ = mgr.Stop()
		} else {
			_ = mgr.Start()
		}
	})
	menu.Add("Показать окно").OnClick(func(_ *application.Context) {
		mainWin.Show()
		mainWin.Focus()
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
		mainWin.Show()
		mainWin.Focus()
	})

	if err := app.Run(); err != nil {
		log.Printf("app: %v", err)
	}
	svc.stopAutoUpdate()
	mgr.Shutdown()
}
