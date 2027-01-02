package main

import (
	"embed"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"strings"

	"github.com/shigure-ruiseki/umajpvpn/internal/app"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/icons"
	"github.com/wailsapp/wails/v3/pkg/updater"
	githubprovider "github.com/wailsapp/wails/v3/pkg/updater/providers/github"
	"golang.org/x/mod/semver"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed packaging/linux/umajpvpn.png
var trayIcon []byte

// version is injected by release builds. Development builds intentionally disable updates.
var version = "0.0.0-dev"

func main() {
	runHelperMode()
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

	if semver.IsValid("v"+version) && !strings.Contains(version, "-dev") {
		provider, err := githubprovider.New(githubprovider.Config{
			Repository:    "Shigure-Ruiseki/umajpvpn",
			ChecksumAsset: "SHA256SUMS.txt",
			AssetMatcher:  updaterAssetMatcher,
		})
		if err != nil {
			slog.Error("configure update provider", "error", err)
			os.Exit(1)
		}
		if err := desktop.Updater.Init(updater.Config{
			CurrentVersion: version,
			Providers:      []updater.Provider{provider},
		}); err != nil {
			slog.Error("initialize updater", "error", err)
			os.Exit(1)
		}
	}
	desktop.RegisterService(application.NewService(app.NewUpdateService(desktop.Updater, version)))
	window := desktop.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "UmaJPVPN",
		Width:  1180,
		Height: 780,
		URL:    "/",
		// Experimental: disable WebKit hardware acceleration on Linux to
		// measure whether the GPU-backed renderer materially affects idle RSS.
		Linux: application.LinuxWindow{
			WebviewGpuPolicy: application.WebviewGpuPolicyNever,
		},
	})
	// Keep the VPN backend alive while allowing the frontend to stop producing
	// unnecessary React updates when the native window is minimised.
	window.OnWindowEvent(events.Common.WindowMinimise, func(_ *application.WindowEvent) {
		desktop.Event.Emit("app:window-state", true)
	})
	window.OnWindowEvent(events.Common.WindowUnMinimise, func(_ *application.WindowEvent) {
		desktop.Event.Emit("app:window-state", false)
	})
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if !service.GetPreferences().MinimizeOnClose {
			return
		}
		window.Hide()
		event.Cancel()
	})

	tray := desktop.SystemTray.New()
	tray.SetIcon(trayIcon)
	tray.SetTooltip("UmaJPVPN")
	if runtime.GOOS == "darwin" {
		tray.SetTemplateIcon(icons.SystrayMacTemplate)
	}
	trayMenu := desktop.Menu.New()
	trayMenu.Add("Show UmaJPVPN").OnClick(func(_ *application.Context) {
		tray.ShowWindow()
	})
	trayMenu.AddSeparator()
	trayMenu.Add("Quit").OnClick(func(_ *application.Context) {
		desktop.Quit()
	})
	tray.AttachWindow(window).WindowOffset(5).SetMenu(trayMenu)

	if err := desktop.Run(); err != nil {
		slog.Error("UmaJPVPN exited with error", "error", err)
		os.Exit(1)
	}
}

// updaterAssetMatcher selects a single payload for Wails-managed portable
// installations. Package-managed installations use the release installer scripts.
func updaterAssetMatcher(req updater.CheckRequest, assets []githubprovider.ReleaseAsset) int {
	platform := req.Platform
	if platform == "darwin" {
		platform = "macos"
	}
	var suffix string
	switch platform {
	case "linux":
		if os.Getenv("APPIMAGE") != "" {
			suffix = fmt.Sprintf("-linux-%s.AppImage", req.Arch)
		} else {
			suffix = fmt.Sprintf("-linux-%s-updater.tar.gz", req.Arch)
		}
	case "windows":
		suffix = fmt.Sprintf("-windows-%s-updater.zip", req.Arch)
	case "macos":
		suffix = fmt.Sprintf("-macos-%s-updater.tar.gz", req.Arch)
	default:
		return -1
	}
	for i, asset := range assets {
		if strings.HasSuffix(strings.ToLower(asset.Name), strings.ToLower(suffix)) {
			return i
		}
	}
	return -1
}
