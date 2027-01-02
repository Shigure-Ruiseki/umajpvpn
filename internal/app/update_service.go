package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/exec"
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
	maxScriptSize    = 256 << 10
)

type UpdateService struct {
	updater        *updater.Updater
	currentVersion string
	httpClient     *http.Client
}

type githubRelease struct {
	TagName string `json:"tag_name"`
}

func NewUpdateService(u *updater.Updater, currentVersion string) *UpdateService {
	return &UpdateService{
		updater:        u,
		currentVersion: strings.TrimPrefix(currentVersion, "v"),
		httpClient:     &http.Client{Timeout: 2 * time.Minute},
	}
}

func (s *UpdateService) GetVersion() string { return s.currentVersion }

// CheckForUpdates delegates portable binaries and AppImages to Wails. Installations
// owned by a native package manager use the repository's platform installer script.
func (s *UpdateService) CheckForUpdates() (string, error) {
	if !semver.IsValid("v"+s.currentVersion) || strings.Contains(s.currentVersion, "-dev") {
		return "", errors.New("automatic updates are unavailable in development builds")
	}
	format, err := managedInstallFormat()
	if err != nil {
		return "", fmt.Errorf("detect installation type: %w", err)
	}
	if format != "" {
		return s.updateManagedInstall(format)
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

func (s *UpdateService) updateManagedInstall(format string) (string, error) {
	release, err := s.fetchLatestRelease()
	if err != nil {
		return "", err
	}
	tag := release.TagName
	latest := strings.TrimPrefix(tag, "v")
	if !semver.IsValid("v" + latest) {
		return "", fmt.Errorf("GitHub returned an invalid release version %q", tag)
	}
	if semver.Compare("v"+latest, "v"+s.currentVersion) <= 0 {
		return fmt.Sprintf("UmaJPVPN is up to date (v%s).", s.currentVersion), nil
	}
	if !safeReleaseTag(tag) {
		return "", fmt.Errorf("GitHub returned an unsafe release tag %q", tag)
	}
	if err := s.runInstallerScript(tag, latest, format); err != nil {
		slog.Error("managed application update failed", "version", latest, "format", format, "error", err)
		return "", err
	}
	return fmt.Sprintf("UmaJPVPN v%s was installed. Restart the application to use the update.", latest), nil
}

func safeReleaseTag(tag string) bool {
	return tag != "" && !strings.ContainsAny(tag, "/\\\r\n") && strings.TrimSpace(tag) == tag
}

func (s *UpdateService) runInstallerScript(tag, version, format string) error {
	scriptName := "install.sh"
	if scriptPlatform() == "windows" {
		scriptName = "install.ps1"
	}
	scriptURL := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s", updateRepository, url.PathEscape(tag), scriptName)
	script, err := s.fetchSmall(scriptURL, maxScriptSize)
	if err != nil {
		return fmt.Errorf("download %s for release %s: %w", scriptName, tag, err)
	}
	tempDir, err := os.MkdirTemp(os.TempDir(), "umajpvpn-update-")
	if err != nil {
		return fmt.Errorf("create installer staging directory: %w", err)
	}
	defer os.RemoveAll(tempDir)
	scriptPath := filepath.Join(tempDir, scriptName)
	if err := os.WriteFile(scriptPath, script, 0700); err != nil {
		return fmt.Errorf("stage installer script: %w", err)
	}

	var cmd *exec.Cmd
	if scriptName == "install.ps1" {
		powershell, err := exec.LookPath("powershell.exe")
		if err != nil {
			return fmt.Errorf("PowerShell is required to run the Windows installer: %w", err)
		}
		cmd = exec.CommandContext(context.Background(), powershell, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", scriptPath, "-Version", version)
	} else {
		sh, err := exec.LookPath("sh")
		if err != nil {
			return fmt.Errorf("POSIX shell is required to run the platform installer: %w", err)
		}
		cmd = exec.CommandContext(context.Background(), sh, scriptPath, "--version", version, "--format", format)
	}
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	slog.Info("running platform installer", "script", scriptName, "version", version, "format", format)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run %s: %w", scriptName, err)
	}
	return nil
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
