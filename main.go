package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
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
	lan := flag.Bool("lan", false, "listen for speakers on the active private IPv4 address and gather media on it (UDP 50000-50100); off: loopback only")
	timingLog := flag.String("timing-log", "", "append timing lines of a speaker's arrival to this file (off when empty)")
	flag.Parse()
	attachParentConsole()

	var timing *os.File
	if *timingLog != "" {
		f, err := os.OpenFile(*timingLog, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		timing = f
	}
	cfg := host.Config{Log: os.Stdout, LAN: *lan}
	if timing != nil {
		cfg.TimingLog = timing
	}

	// Without -lan only loopback sockets are opened: the speaker link on 8443 and the OBS page on
	// 8090. With -lan the speaker link and the media use the active LAN address. The app adds no
	// firewall rule before Phase 4.
	srv, err := host.Start(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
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
