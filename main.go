package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"lanterncast/internal/host"
)

// The frontend is plain files in frontend/dist, embedded into the binary. There is no node build.
//
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Loopback listeners only (roadmap, Phase 2 steps 1 to 6): the speaker link on 8443 and the
	// OBS page on 8090. The app adds no firewall rule before Phase 4.
	srv, err := host.Start(host.Config{Log: os.Stdout})
	if err != nil {
		log.Fatal(err)
	}

	static, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name:        "LanternCast",
		Description: "A LAN link for speakers and a source for OBS Studio",
		Assets: application.AssetOptions{
			Handler: host.WindowHandler(srv, static),
		},
		OnShutdown: func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := srv.Close(ctx); err != nil {
				log.Println("host shutdown:", err)
			}
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "LanternCast",
		Width:  1180,
		Height: 760,
		URL:    "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
