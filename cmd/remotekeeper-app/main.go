// AI Remote Keeper desktop app: a window and a tray icon on top of the same
// supervisor as the `remotekeeper` command.
package main

import (
	"crypto/sha256"
	"embed"
	"log"
	"os"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/lets2009/ai-remote-keeper/internal/config"
)

//go:embed frontend
var assets embed.FS

var (
	//go:embed icons/appicon.png
	appIcon []byte
	//go:embed icons/tray-template.png
	trayTemplate []byte
	//go:embed icons/tray-light.png
	trayLight []byte
	//go:embed icons/tray-dark.png
	trayDark []byte
)

var version = "0.2.0-dev"

func main() {
	logger := log.New(os.Stderr, "remotekeeper-app ", log.LstdFlags)
	fixPath()
	if moved, err := config.MigrateLegacy(); moved {
		logger.Printf("copied settings from the old name (deskkeeper or machiuke) to %s", config.DefaultPath())
	} else if err != nil {
		logger.Printf("could not copy old settings: %v", err)
	}
	removeLegacyApps(logger)
	svc := newAppService(config.DefaultPath(), config.StateDir(), logger)

	var window *application.WebviewWindow
	showWindow := func() {
		if window != nil {
			window.Show()
			window.Restore()
			window.Focus()
		}
	}

	app := application.New(application.Options{
		Name:        "AI Remote Keeper",
		Description: "Keep AI coding agents' Remote Control hosts running",
		Icon:        appIcon,
		Services:    []application.Service{application.NewService(svc)},
		Assets: application.AssetOptions{
			Handler: application.BundledAssetFileServer(mustSub(assets, "frontend")),
		},
		Mac: application.MacOptions{
			ActivationPolicy: application.ActivationPolicyRegular,
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:      "dev.remotekeeper.app",
			EncryptionKey: sha256.Sum256([]byte("dev.remotekeeper.app single instance")),
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				showWindow()
			},
		},
		OnShutdown: svc.shutdown,
	})
	svc.app = app

	window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      "main",
		Title:     "AI Remote Keeper",
		Width:     860,
		Height:    620,
		MinWidth:  640,
		MinHeight: 420,
		URL:       "/",
		Hidden:    startHidden(),
	})
	// Closing the window keeps the hosts running; quit from the tray menu.
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		window.Hide()
		e.Cancel()
	})
	if runtime.GOOS == "darwin" {
		app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) {
			showWindow()
		})
	}

	tray := app.SystemTray.New()
	if runtime.GOOS == "darwin" {
		tray.SetTemplateIcon(trayTemplate)
	} else {
		tray.SetIcon(trayLight)
		tray.SetDarkModeIcon(trayDark)
	}
	tray.SetTooltip("AI Remote Keeper")
	menu := app.NewMenu()
	status := menu.Add("…").SetEnabled(false)
	menu.AddSeparator()
	menu.Add(tr("Open AI Remote Keeper", "AI Remote Keeper を開く")).OnClick(func(*application.Context) { showWindow() })
	menu.Add(tr("Start all", "すべて開始")).OnClick(func(*application.Context) { svc.StartAll() })
	menu.Add(tr("Stop all", "すべて停止")).OnClick(func(*application.Context) { svc.StopAll() })
	menu.AddSeparator()
	menu.Add(tr("Quit (stops all hosts)", "終了（待ち受けもすべて止める）")).OnClick(func(*application.Context) { app.Quit() })
	tray.SetMenu(menu)
	tray.OnClick(func() { tray.OpenMenu() })
	svc.onSummary = func(text string) {
		status.SetLabel(text)
		menu.Update()
		tray.SetTooltip("AI Remote Keeper — " + text)
	}

	svc.startup()
	if err := app.Run(); err != nil {
		logger.Fatal(err)
	}
}

// startHidden keeps the window hidden when the app was launched at login.
func startHidden() bool {
	for _, a := range os.Args[1:] {
		if a == "--hidden" {
			return true
		}
	}
	return false
}
