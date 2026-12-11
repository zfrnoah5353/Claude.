package main

import (
	"embed"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Keep the embedded browser (WebView2) as small as possible.
	os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS",
		"--disable-features=msSmartScreenProtection,msWebOOUI,msPdfOOUI,Translate,AutofillServerCommunication,MediaRouter,OptimizationHints "+
			"--disable-background-networking --disable-component-update --disable-sync --disable-extensions "+
			"--renderer-process-limit=1 --no-first-run --disable-breakpad")

	for _, a := range os.Args[1:] {
		if a == veilleArg { // light watcher during a game: no window at all
			runVeille(NewApp())
			return
		}
	}
	// Lumen opened during a game: take the running games back from the watcher (before reading the data file).
	stopVeille(lumenDataDir())
	app := NewApp()
	state := options.Normal
	for _, a := range os.Args[1:] {
		if a == "--minimized" || (a == "--autostart" && app.store.Settings().StartMinimized) {
			state = options.Minimised
		}
	}

	err := wails.Run(&options.App{
		Title:            "Lumen",
		Width:            1320,
		Height:           820,
		MinWidth:         980,
		MinHeight:        620,
		Frameless:        true,
		WindowStartState: state,
		BackgroundColour: &options.RGBA{R: 7, G: 7, B: 11, A: 255},
		AssetServer:      &assetserver.Options{Assets: assets, Handler: app},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId:               "7c1f6a52-lumen-game-launcher",
			OnSecondInstanceLaunch: func(options.SecondInstanceData) { app.onSecondInstance(nil) },
		},
		Bind: []interface{}{app},
		Windows: &windows.Options{
			Theme:                windows.Dark,
			WebviewUserDataPath:  filepath.Join(app.cacheDir, "WebView2"),
			DisablePinchZoom:     true,
			IsZoomControlEnabled: false,
		},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
