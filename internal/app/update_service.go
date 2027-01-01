package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"golang.org/x/mod/semver"
)

const (
	updateRepository = "Shigure-Ruiseki/umajpvpn"
	releaseAPI       = "https://api.github.com/repos/" + updateRepository + "/releases/latest"
	maxReleaseSize   = 4 << 20
	maxChecksumSize  = 1 << 20
	maxPackageSize   = 1 << 30
)

type UpdateService struct {
	updater        *updater.Updater
	currentVersion string
	httpClient     *http.Client
}

type githubRelease struct {
	TagName string         `json:"tag_name"`
	Assets  []releaseAsset `json:"assets"`
}

type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

func NewUpdateService(u *updater.Updater, currentVersion string) *UpdateService {
	return &UpdateService{
		updater:        u,
		currentVersion: strings.TrimPrefix(currentVersion, "v"),
		httpClient:     &http.Client{Timeout: 2 * time.Minute},
	}
}

func (s *UpdateService) GetVersion() string { return s.currentVersion }

// CheckForUpdates uses the native Wails updater for portable installations.
// System-installed Windows/macOS builds are updated through their native installers.
func (s *UpdateService) CheckForUpdates() (string, error) {
	if !semver.IsValid("v"+s.currentVersion) || strings.Contains(s.currentVersion, "-dev") {
		return "", errors.New("automatic updates are unavailable in development builds")
	}
	managed, err := isPackageManagedInstall()
	if err != nil {
		return "", fmt.Errorf("detect installation type: %w", err)
	}
	if managed {
		return s.updateManagedInstall()
	}
	if s.updater == nil || s.updater.State() == updater.StateUnconfigured {
		return "", errors.New("application updater is not configured")
	}
	slog.Info("application update check started", "version", s.currentVersion, "installation", "portable")
	if err := s.updater.CheckAndInstall(context.Background()); err != nil {
		slog.Error("application update check failed", "error", err)
		return "", err
	}
	return "Update check completed. Follow the updater window for the result.", nil
}

func (s *UpdateService) updateManagedInstall() (string, error) {
	release, err := s.fetchLatestRelease()
	if err != nil {
		return "", err
	}
	latest := strings.TrimPrefix(release.TagName, "v")
	if !semver.IsValid("v" + latest) {
		return "", fmt.Errorf("GitHub returned an invalid release version %q", release.TagName)
	}
	if semver.Compare("v"+latest, "v"+s.currentVersion) <= 0 {
		return fmt.Sprintf("UmaJPVPN is up to date (v%s).", s.currentVersion), nil
	}
	assetName := packageAssetName(release.TagName)
	var asset *releaseAsset
	for i := range release.Assets {
		if release.Assets[i].Name == assetName {
			asset = &release.Assets[i]
			break
		}
	}
	if asset == nil {
		return "", fmt.Errorf("release %s does not contain package %s", release.TagName, assetName)
	}
	parsedURL, err := url.Parse(asset.BrowserDownloadURL)
	if err != nil || parsedURL.Scheme != "https" || parsedURL.Host != "github.com" ||
		!strings.HasPrefix(parsedURL.Path, "/"+updateRepository+"/releases/download/") {
		return "", errors.New("release package URL is not a trusted UmaJPVPN GitHub HTTPS URL")
	}
	checksumsURL := "https://github.com/" + updateRepository + "/releases/download/" + url.PathEscape(release.TagName) + "/SHA256SUMS.txt"
	checksums, err := s.fetchSmall(checksumsURL, maxChecksumSize)
	if err != nil {
		return "", fmt.Errorf("download release checksums: %w", err)
	}
	expected, err := checksumForAsset(string(checksums), assetName)
	if err != nil {
		return "", err
	}
	tempDir, err := os.MkdirTemp(os.TempDir(), "umajpvpn-update-")
	if err != nil {
		return "", fmt.Errorf("create update staging directory: %w", err)
	}
	defer os.RemoveAll(tempDir)
	packagePath := filepath.Join(tempDir, filepath.Base(assetName))
	if err := s.downloadAndVerify(asset.BrowserDownloadURL, packagePath, expected); err != nil {
		return "", err
	}
	slog.Info("installing verified application package", "version", latest, "asset", assetName)
	if err := installSystemPackage(packagePath); err != nil {
		slog.Error("system package update failed", "error", err)
		return "", err
	}
	return fmt.Sprintf("UmaJPVPN v%s was installed. Restart the application to use the update.", latest), nil
}

func (s *UpdateService) fetchLatestRelease() (githubRelease, error) {
	var release githubRelease
	body, err := s.fetchSmall(releaseAPI, maxReleaseSize)
	if err != nil {
		return release, fmt.Errorf("fetch latest GitHub release: %w", err)
	}
	if err := json.Unmarshal(body, &release); err != nil {
		return release, fmt.Errorf("decode latest GitHub release: %w", err)
	}
	if release.TagName == "" {
		return release, errors.New("GitHub returned a release without a tag")
	}
	return release, nil
}

func (s *UpdateService) fetchSmall(rawURL string, limit int64) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "UmaJPVPN-updater")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub returned HTTP %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, errors.New("GitHub response exceeds size limit")
	}
	return body, nil
}

func (s *UpdateService) downloadAndVerify(rawURL, destination, expected string) error {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "UmaJPVPN-updater")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("download package: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download package: GitHub returned HTTP %s", resp.Status)
	}
	file, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return fmt.Errorf("create package file: %w", err)
	}
	hash := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(file, hash), io.LimitReader(resp.Body, maxPackageSize+1))
	closeErr := file.Close()
	if copyErr != nil {
		return fmt.Errorf("write package: %w", copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close package: %w", closeErr)
	}
	if written == 0 || written > maxPackageSize {
		return errors.New("downloaded package has an invalid size")
	}
	if !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), expected) {
		return fmt.Errorf("SHA-256 verification failed for %s", filepath.Base(destination))
	}
	return nil
}

func checksumForAsset(contents, assetName string) (string, error) {
	for _, line := range strings.Split(contents, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || len(fields[0]) != sha256.Size*2 || strings.TrimPrefix(fields[1], "*") != assetName {
			continue
		}
		if _, err := hex.DecodeString(fields[0]); err != nil {
			return "", errors.New("release checksum is not valid hexadecimal")
		}
		return fields[0], nil
	}
	return "", fmt.Errorf("checksum entry missing for %s", assetName)
}
