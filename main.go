package main

import (
	"embed"
	"log"
	"runtime"

	"github.com/tuanta7/ekko/internal/adapter/ffmpeg"
	"github.com/tuanta7/ekko/internal/adapter/whisper"
	"github.com/tuanta7/ekko/internal/transcribe"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/dock"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/tray.png
var trayGlyph []byte

//go:embed build/appicon.png
var appIcon []byte

func init() {
	application.RegisterEvent[transcribe.PhaseEvent](transcribe.EventPhase)
	application.RegisterEvent[transcribe.TranscriptEvent](transcribe.EventPartial)
	application.RegisterEvent[transcribe.TranscriptEvent](transcribe.EventFinal)
	application.RegisterEvent[transcribe.ErrorEvent](transcribe.EventError)
}

func newTranscriber() (transcribe.Transcriber, error) {
	return whisper.New(whisper.ModelPath())
}

func main() {
	app := application.New(application.Options{
		Name:        "Ekko",
		Description: "Local audio transcriber",
		Services: []application.Service{
			application.NewService(transcribe.NewService(ffmpeg.NewRecorder(), newTranscriber)),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
	})

	dockService := dock.NewWithOptions(dock.BadgeOptions{})

	// GTK4 windows are painted opaque by the theme, so drop that background once
	// GTK is up (on the main thread) or the transparent webview shows grey.
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		application.InvokeSync(transparentWindows)
		// Wails' Dock service synchronously dispatches to Cocoa's main queue.
		go dockService.HideAppIcon()
	})

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:       "Ekko",
		Frameless:   true,
		AlwaysOnTop: true,
		Width:       480,
		MinWidth:    400,
		Height:      200,
		MinHeight:   150,
		// best effort: macOS 15+ ScreenCaptureKit may still capture it, no-op on Linux
		ContentProtectionEnabled: true,
		BackgroundType:           application.BackgroundTypeTransparent,
		BackgroundColour:         application.NewRGBA(0, 0, 0, 0),
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			DisableShadow:           true,
			Backdrop:                application.MacBackdropTransparent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		URL: "/",
	})

	menu := application.NewMenu()
	menu.Add("Hide").OnClick(func(*application.Context) { window.Hide() })
	menu.Add("Show").OnClick(func(*application.Context) { window.Show() })
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(*application.Context) { app.Quit() })

	tray := app.SystemTray.New().SetMenu(menu)
	if runtime.GOOS == "darwin" {
		tray.SetTemplateIcon(trayGlyph)
	} else {
		tray.SetIcon(appIcon) // Linux shows template icons untinted
	}
	tray.OnClick(tray.ShowMenu)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
