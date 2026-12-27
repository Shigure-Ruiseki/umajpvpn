package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const maxDownloadSize = 128 << 20

// DownloadAndInstall downloads the matching release package, verifies its
// checksum, installs it, and schedules a restart where required.
func DownloadAndInstall(ctx context.Context, release Release) error {
	if versionParts(release.TagName) == nil {
		return fmt.Errorf("invalid release version %q", release.TagName)
	}

	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate current executable: %w", err)
	}
	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		return fmt.Errorf("resolve current executable: %w", err)
	}

	assetName := ""
	target := executable
	isAppImage := false
	isMacPackage := false

	switch runtime.GOOS {
	case "linux":
		if appImage := os.Getenv("APPIMAGE"); appImage != "" {
			target, err = filepath.EvalSymlinks(appImage)
			if err != nil {
				return fmt.Errorf("resolve AppImage path: %w", err)
			}
			assetName = "umajpvpn-linux-amd64.AppImage"
			isAppImage = true
		} else {
			assetName = fmt.Sprintf("umajpvpn-%s-linux-%s.tar.gz", strings.TrimPrefix(release.TagName, "v"), runtime.GOARCH)
		}
	case "windows":
		if runtime.GOARCH != "amd64" {
			return fmt.Errorf("automatic updates are not supported on Windows %s", runtime.GOARCH)
		}
		assetName = "umajpvpn-windows-amd64.exe"
	case "darwin":
		assetName = "umajpvpn-macos-universal.pkg"
		isMacPackage = true
	default:
		return fmt.Errorf("automatic updates are not supported on %s", runtime.GOOS)
	}

	baseURL := "https://github.com/Shigure-Ruiseki/umajpvpn/releases/download/" + release.TagName + "/"
	checksums, err := download(ctx, baseURL+"SHA256SUMS.txt")
	if err != nil {
		return fmt.Errorf("download release checksums: %w", err)
	}
	expected, err := checksumFor(string(checksums), assetName)
	if err != nil {
		return err
	}
	asset, err := download(ctx, baseURL+assetName)
	if err != nil {
		return fmt.Errorf("download %s: %w", assetName, err)
	}
	sum := sha256.Sum256(asset)
	if !strings.EqualFold(expected, hex.EncodeToString(sum[:])) {
		return fmt.Errorf("SHA-256 verification failed for %s", assetName)
	}

	if isMacPackage {
		return installMacPackage(ctx, asset, target)
	}

	binary := asset
	if !isAppImage && runtime.GOOS == "linux" {
		binary, err = extractBinary(asset)
		if err != nil {
			return err
		}
	}
	if len(binary) == 0 {
		return fmt.Errorf("release asset is empty")
	}

	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".umajpvpn-update-*")
	if err != nil {
		return fmt.Errorf("create update file beside executable (check directory write permissions): %w", err)
	}
	tmpName := tmp.Name()
	cleanupTemp := true
	defer func() {
		if cleanupTemp {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(binary); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write update asset: %w", err)
	}
	if err := tmp.Chmod(0755); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("set update permissions: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close update asset: %w", err)
	}

	var scheduleErr error
	if runtime.GOOS == "windows" {
		scheduleErr = scheduleWindowsReplace(target, tmpName)
	} else {
		scheduleErr = scheduleUnixReplace(target, tmpName)
	}
	if scheduleErr != nil {
		return scheduleErr
	}
	cleanupTemp = false
	return nil
}

func installMacPackage(ctx context.Context, pkg []byte, executable string) error {
	tmp, err := os.CreateTemp("", "umajpvpn-update-*.pkg")
	if err != nil {
		return fmt.Errorf("create macOS installer file: %w", err)
	}
	pkgPath := tmp.Name()
	defer os.Remove(pkgPath)
	if _, err := tmp.Write(pkg); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	// macOS's system package installs to /usr/local/bin and requires admin
	// authorization. macOS presents its native authorization dialog.
	script := fmt.Sprintf(
		"do shell script \"installer -pkg \" & quoted form of %q & \" -target /\" with administrator privileges",
		pkgPath,
	)
	output, err := exec.CommandContext(ctx, "osascript", "-e", script).CombinedOutput()
	if err != nil {
		return fmt.Errorf("macOS installer failed: %w: %s", err, strings.TrimSpace(string(output)))
	}
	cmd := exec.Command(executable)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("restart updated UmaJPVPN: %w", err)
	}
	return nil
}

func download(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "UmaJPVPN-updater")
	resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxDownloadSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxDownloadSize {
		return nil, fmt.Errorf("download exceeds size limit")
	}
	return data, nil
}

func checksumFor(contents, filename string) (string, error) {
	for _, line := range strings.Split(contents, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || strings.TrimPrefix(fields[1], "*") != filename {
			continue
		}
		if len(fields[0]) != sha256.Size*2 {
			break
		}
		if _, err := hex.DecodeString(fields[0]); err != nil {
			break
		}
		return fields[0], nil
	}
	return "", fmt.Errorf("SHA256SUMS.txt has no valid checksum for %s", filename)
}

func extractBinary(data []byte) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("open release archive: %w", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read release archive: %w", err)
		}
		if filepath.Base(header.Name) != "umajpvpn" || header.Typeflag != tar.TypeReg {
			continue
		}
		if header.Size <= 0 || header.Size > maxDownloadSize {
			return nil, fmt.Errorf("invalid binary size in release archive")
		}
		return io.ReadAll(io.LimitReader(tr, maxDownloadSize))
	}
	return nil, fmt.Errorf("release archive does not contain umajpvpn")
}
