package main

import (
	"embed"
	"log/slog"
	"os"

	"github.com/shigure-ruiseki/umajpvpn/internal/app"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))

	service, err := app.NewService()
	if err != nil {
		slog.Error("initialize UmaJPVPN", "error", err)
		os.Exit(1)
	}

	desktop := application.New(application.Options{
		Name:        "UmaJPVPN",
		Description: "VPN Gate client for Uma Musume JP",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Services: []application.Service{
			application.NewService(service),
		},
	})
	desktop.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "UmaJPVPN",
		Width:  1180,
		Height: 780,
		URL:    "/",
	})

	if err := desktop.Run(); err != nil {
		slog.Error("UmaJPVPN exited with error", "error", err)
		os.Exit(1)
	}
}
