package main

import (
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/pkg/updater"
	githubprovider "github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

func TestUpdaterAssetMatcher(t *testing.T) {
	tests := []struct {
		name    string
		request updater.CheckRequest
		assets  []githubprovider.ReleaseAsset
		want    int
	}{
		{
			name:    "Linux portable archive",
			request: updater.CheckRequest{Platform: "linux", Arch: "amd64"},
			assets:  []githubprovider.ReleaseAsset{{Name: "umajpvpn-v1.0.0-linux-amd64.tar.gz"}, {Name: "umajpvpn-v1.0.0-linux-amd64-updater.tar.gz"}},
			want:    1,
		},
		{
			name:    "Linux AppImage",
			request: updater.CheckRequest{Platform: "linux", Arch: "arm64"},
			assets:  []githubprovider.ReleaseAsset{{Name: "umajpvpn-v1.0.0-linux-arm64.AppImage"}},
			want:    0,
		},
		{
			name:    "Windows portable archive",
			request: updater.CheckRequest{Platform: "windows", Arch: "amd64"},
			assets:  []githubprovider.ReleaseAsset{{Name: "umajpvpn-v1.0.0-windows-amd64.msi"}, {Name: "umajpvpn-v1.0.0-windows-amd64-updater.zip"}},
			want:    1,
		},
		{
			name:    "macOS portable archive",
			request: updater.CheckRequest{Platform: "darwin", Arch: "arm64"},
			assets:  []githubprovider.ReleaseAsset{{Name: "umajpvpn-v1.0.0-macos-arm64.pkg"}, {Name: "umajpvpn-v1.0.0-macos-arm64-updater.tar.gz"}},
			want:    1,
		},
		{
			name:    "unsupported architecture",
			request: updater.CheckRequest{Platform: "freebsd", Arch: "amd64"},
			assets:  []githubprovider.ReleaseAsset{{Name: "umajpvpn-v1.0.0-freebsd-amd64.tar.gz"}},
			want:    -1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("APPIMAGE", "")
			if tt.name == "Linux AppImage" {
				t.Setenv("APPIMAGE", "/tmp/umajpvpn.AppImage")
			}
			if got := updaterAssetMatcher(tt.request, tt.assets); got != tt.want {
				t.Fatalf("updaterAssetMatcher() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestValidateFrontendAssetsRejectsPlaceholder(t *testing.T) {
	fsys := fstest.MapFS{
		"frontend/dist/index.html": &fstest.MapFile{
			Data: []byte(`<!doctype html><html><body><div id="root"></div></body></html>`),
		},
	}

	if err := validateFrontendAssets(fsys); err == nil {
		t.Fatal("expected an unbuilt frontend placeholder to be rejected")
	}
}

func TestValidateFrontendAssetsRequiresReferencedFiles(t *testing.T) {
	fsys := fstest.MapFS{
		"frontend/dist/index.html": &fstest.MapFile{
			Data: []byte(`<script type="module" src="/assets/app.js"></script><link rel="stylesheet" href="/assets/app.css">`),
		},
		"frontend/dist/assets/app.js":  &fstest.MapFile{Data: []byte("/* app */")},
		"frontend/dist/assets/app.css": &fstest.MapFile{Data: []byte("/* styles */")},
	}

	if err := validateFrontendAssets(fsys); err != nil {
		t.Fatalf("expected valid frontend assets, got: %v", err)
	}
}

func TestValidateFrontendAssetsRejectsMissingReferencedFile(t *testing.T) {
	fsys := fstest.MapFS{
		"frontend/dist/index.html": &fstest.MapFile{
			Data: []byte(`<script type="module" src="/assets/app.js"></script><link rel="stylesheet" href="/assets/app.css">`),
		},
		"frontend/dist/assets/app.js": &fstest.MapFile{Data: []byte("/* app */")},
	}

	if err := validateFrontendAssets(fsys); err == nil {
		t.Fatal("expected a missing referenced asset to be rejected")
	}
}
