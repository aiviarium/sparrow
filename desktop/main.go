package main

import (
	_ "embed"
	"flag"
	"log"
	"log/slog"
	"net/http"
	"strings"

	"github.com/aiviarium/sparrow/go/webclient"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// hostJS replaces the web client's browser host: the page reaches the App service through the Wails runtime.
//
//go:embed host.js
var hostJS []byte

func main() {
	var flags CLIFlags
	flag.StringVar(&flags.ConfigPath, "config", "", "path to desktop config JSON (default: ~/.config/sparrow-desktop/config.json)")
	flag.StringVar(&flags.HubURL, "hub", "", "connect directly to a remote Sparrow hub HTTP base URL (e.g. https://hub.example.com)")
	flag.StringVar(&flags.Token, "token", "", "bearer token for -hub")
	flag.StringVar(&flags.RootKey, "root-key", "", "hex-encoded 32-byte Ed25519 root public key for signed web.modules")
	flag.BoolVar(&flags.Recovery, "recovery", false, "start on the embedded hub with the stock UI and no shell modules (also Ctrl+Alt+Shift+R)")
	flag.Parse()
	flags.ConnectURI = connectURIArg(flag.Args())

	a := NewApp(flags)
	files := application.BundledAssetFileServer(webclient.FS())
	app := application.New(application.Options{
		Name:        "Sparrow",
		Description: "Sparrow desktop",
		LogLevel:    slog.LevelWarn, // Wails logs every asset request at info
		Services:    []application.Service{application.NewService(a)},
		Assets: application.AssetOptions{
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/host.js" {
					w.Header().Set("Content-Type", "text/javascript")
					_, _ = w.Write(hostJS)
					return
				}
				files.ServeHTTP(w, r)
			}),
		},
		// Caught before the web view sees the key, so it works on any page the window shows, including an identity
		// provider's sign-in page that has none of the app's scripts.
		KeyBindings: map[string]func(application.Window){
			"ctrl+alt+shift+r": func(application.Window) { go a.EscapeHotkey() },
		},
		// A sparrow:// link opened while the app runs goes to the window that is already open.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "dev.aiviarium.sparrow.desktop",
			OnSecondInstanceLaunch: func(d application.SecondInstanceData) {
				a.openLink(connectURIArg(d.Args))
			},
		},
		Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Event.OnApplicationEvent(events.Common.ApplicationLaunchedWithUrl, func(e *application.ApplicationEvent) {
		a.openLink(e.Context().URL())
	})

	a.window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Sparrow",
		Width:            1280,
		Height:           800,
		BackgroundColour: application.NewRGB(12, 12, 12), // matches the page background, so the window opens dark
		URL:              "/",
	})
	a.app = app

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// connectURIArg returns the first sparrow:// argument, or "".
func connectURIArg(args []string) string {
	for _, arg := range args {
		if s := strings.TrimSpace(arg); strings.HasPrefix(s, "sparrow://") {
			return s
		}
	}
	return ""
}
