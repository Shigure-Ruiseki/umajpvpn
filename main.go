package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/shigure-ruiseki/umajpvpn/internal/app"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
	githubprovider "github.com/wailsapp/wails/v3/pkg/updater/providers/github"
	"golang.org/x/mod/semver"
)

//go:embed all:frontend/dist
var assets embed.FS

// version is injected by release builds. Development builds intentionally disable updates.
var version = "0.0.0-dev"

var frontendAssetPattern = regexp.MustCompile(`(?:src|href)="(/assets/[^"]+)"`)

// validateFrontendAssets prevents a stale Vite placeholder from producing a blank
// desktop window when someone invokes go build without building the React frontend.
func validateFrontendAssets(fsys fs.FS) error {
	index, err := fs.ReadFile(fsys, "frontend/dist/index.html")
	if err != nil {
		return fmt.Errorf("read embedded frontend index: %w", err)
	}

	var hasJavaScript, hasStylesheet bool
	for _, match := range frontendAssetPattern.FindAllStringSubmatch(string(index), -1) {
		assetURL := match[1]
		assetPath := path.Join("frontend/dist", strings.TrimPrefix(assetURL, "/"))
		if _, err := fs.Stat(fsys, assetPath); err != nil {
			return fmt.Errorf("embedded frontend references missing asset %q: %w", assetURL, err)
		}
		switch {
		case strings.HasSuffix(assetURL, ".js"):
			hasJavaScript = true
		case strings.HasSuffix(assetURL, ".css"):
			hasStylesheet = true
		}
	}
	if !hasJavaScript || !hasStylesheet {
		return fmt.Errorf("embedded frontend is an unbuilt or stale Vite placeholder (JavaScript: %t, CSS: %t); run 'npm ci && npm run build' in frontend before building UmaJPVPN", hasJavaScript, hasStylesheet)
	}
	return nil
}

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))

	// Wails dev mode serves the frontend from Vite through this environment
	// variable, so the embedded production bundle is not required there.
	if os.Getenv("FRONTEND_DEVSERVER_URL") == "" {
		if err := validateFrontendAssets(assets); err != nil {
			slog.Error("frontend assets are not ready", "error", err)
			os.Exit(1)
		}
	}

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

// updaterAssetMatcher selects a single portable payload. Managed MSI/PKG
// installations are handled by UpdateService through their native installers.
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
