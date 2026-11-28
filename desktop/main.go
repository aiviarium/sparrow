package main

import (
	"context"
	"embed"
	"flag"
	"log"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	var flags CLIFlags
	flag.StringVar(&flags.ConfigPath, "config", "", "path to desktop config JSON (default: ~/.config/sparrow-desktop/config.json)")
	flag.StringVar(&flags.HubURL, "hub", "", "connect directly to a remote Sparrow hub HTTP base URL (e.g. https://hub.example.com)")
	flag.StringVar(&flags.Token, "token", "", "bearer token for -hub")
	flag.StringVar(&flags.RootKey, "root-key", "", "hex-encoded 32-byte Ed25519 root public key for signed web.modules")
	flag.BoolVar(&flags.Recovery, "recovery", false, "start on the embedded hub with the stock UI and no shell modules (also Ctrl+Alt+Shift+R)")
	flag.Parse()

	for _, arg := range flag.Args() {
		if strings.HasPrefix(strings.TrimSpace(arg), "sparrow://") {
			flags.ConnectURI = strings.TrimSpace(arg)
			break
		}
	}

	app := NewApp(flags)
	err := wails.Run(&options.App{
		Title:            "Sparrow",
		Width:            1280,
		Height:           800,
		BackgroundColour: &options.RGBA{R: 12, G: 12, B: 12, A: 255}, // matches the page background, so the window opens dark
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:  app.startup,
		OnDomReady: func(context.Context) { installHotkey(app) },
		OnShutdown: app.shutdown,
		Bind: []any{
			app,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
