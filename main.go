package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/nsvl/kary/internal/assets"
	"github.com/nsvl/kary/internal/core"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const AppVersion = "0.1.0"

var coreVersion = assets.CoreVersion

//go:embed all:frontend/dist
var embeddedFS embed.FS

func main() {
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
			Handler: application.AssetFileServerFS(embeddedFS),
		},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: false,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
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
			Theme:       application.Dark,
			DisableIcon: true,
		},
	})

	if err := app.Run(); err != nil {
		log.Printf("app: %v", err)
	}
	svc.stopAutoUpdate()
	mgr.Shutdown()
}
