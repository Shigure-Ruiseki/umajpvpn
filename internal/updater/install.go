package updater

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
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const maxDownloadSize = 128 << 20

// DownloadAndInstall downloads the release asset for this OS/architecture,
// verifies it against SHA256SUMS.txt, and schedules an atomic self-replacement.
// The caller should exit immediately after this function succeeds.
func DownloadAndInstall(ctx context.Context, release Release) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate current executable: %w", err)
	}
	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		return fmt.Errorf("resolve current executable: %w", err)
	}

	assetName := fmt.Sprintf("umajpvpn-%s-%s-%s.tar.gz", strings.TrimPrefix(release.TagName, "v"), runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		if runtime.GOARCH != "amd64" {
			return fmt.Errorf("automatic updates are not supported on Windows %s", runtime.GOARCH)
		}
		assetName = "umajpvpn-windows-amd64.exe"
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" && runtime.GOOS != "windows" {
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

	archive, err := download(ctx, baseURL+assetName)
	if err != nil {
		return fmt.Errorf("download %s: %w", assetName, err)
	}
	sum := sha256.Sum256(archive)
	if !strings.EqualFold(expected, hex.EncodeToString(sum[:])) {
		return fmt.Errorf("SHA-256 verification failed for %s", assetName)
	}

	binary := archive
	if runtime.GOOS != "windows" {
		binary, err = extractBinary(archive)
		if err != nil {
			return err
		}
	}
	if len(binary) == 0 {
		return fmt.Errorf("release binary is empty")
	}

	dir := filepath.Dir(executable)
	tmp, err := os.CreateTemp(dir, ".umajpvpn-update-*")
	if err != nil {
		return fmt.Errorf("create update file beside executable (check write permissions): %w", err)
	}
	tmpName := tmp.Name()
	cleanupTemp := true
	defer func() {
		if cleanupTemp {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(binary); err != nil {
		tmp.Close()
		return fmt.Errorf("write update binary: %w", err)
	}
	if err := tmp.Chmod(0755); err != nil {
		tmp.Close()
		return fmt.Errorf("set update permissions: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close update binary: %w", err)
	}

	var scheduleErr error
	if runtime.GOOS == "windows" {
		scheduleErr = scheduleWindowsReplace(executable, tmpName)
	} else {
		scheduleErr = scheduleUnixReplace(executable, tmpName)
	}
	if scheduleErr != nil {
		return scheduleErr
	}
	// The detached replacement helper now owns the temporary binary.
	cleanupTemp = false
	return nil
}

func download(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "umajpvpn-updater")
	resp, err := (&http.Client{Timeout: 45 * time.Second}).Do(req)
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
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == filename {
			if len(fields[0]) != sha256.Size*2 {
				break
			}
			if _, err := hex.DecodeString(fields[0]); err != nil {
				break
			}
			return fields[0], nil
		}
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
