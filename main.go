package main

import (
	"embed"

	"github.com/mibrahimzia/bitnet-runner/ui/backend"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

// Version is injected at build time via -ldflags "-X main.Version=..."
var Version = "0.1.1"

//go:embed all:ui/frontend/dist
var assets embed.FS

func main() {
	app := backend.NewApp(Version)

	err := wails.Run(&options.App{
		Title:  "BitNet Runner",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.Startup,
		OnShutdown:       app.Shutdown,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
