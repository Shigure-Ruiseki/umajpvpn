package update

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const latestReleaseURL = "https://api.github.com/repos/Shigure-Ruiseki/umajpvpn/releases/latest"

type release struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
}

func CheckAndNotify(currentVersion string) {
	current := versionParts(currentVersion)
	if current == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestReleaseURL, nil)
	if err != nil {
		return
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "UmaJPVPN-update-check")

	resp, err := (&http.Client{Timeout: 6 * time.Second}).Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return
	}

	var latest release
	if err := json.NewDecoder(resp.Body).Decode(&latest); err != nil {
		return
	}
	available := versionParts(latest.TagName)
	if available == nil || compare(available, current) <= 0 {
		return
	}

	message := fmt.Sprintf("UmaJPVPN %s is available (installed: %s). Download: %s", latest.TagName, currentVersion, latest.HTMLURL)
	notify(latest.TagName, message)
}

func versionParts(value string) []int {
	value = strings.TrimPrefix(strings.TrimSpace(value), "v")
	if value == "" || strings.Contains(strings.ToLower(value), "dev") {
		return nil
	}
	fields := strings.SplitN(value, "-", 2)[0]
	parts := strings.Split(fields, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return nil
	}
	for len(parts) < 3 {
		parts = append(parts, "0")
	}
	result := make([]int, 3)
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return nil
		}
		result[i] = n
	}
	return result
}

func compare(a, b []int) int {
	for i := range a {
		if a[i] > b[i] {
			return 1
		}
		if a[i] < b[i] {
			return -1
		}
	}
	return 0
}

func notify(version, message string) {
	switch runtime.GOOS {
	case "linux":
		if _, err := exec.LookPath("notify-send"); err == nil {
			_ = exec.Command("notify-send", "--app-name=UmaJPVPN", "Update available: "+version, message).Start()
		}
	case "darwin":
		script := fmt.Sprintf("display notification %q with title %q", message, "UmaJPVPN update available")
		_ = exec.Command("osascript", "-e", script).Start()
	case "windows":
		escapedVersion := strings.ReplaceAll(version, "'", "''")
		script := "Add-Type -AssemblyName System.Windows.Forms;" +
			"Add-Type -AssemblyName System.Drawing;" +
			"$n=New-Object System.Windows.Forms.NotifyIcon;" +
			"$n.Icon=[System.Drawing.SystemIcons]::Information;" +
			"$n.Visible=$true;" +
			"$n.BalloonTipTitle='UmaJPVPN update available';" +
			"$n.BalloonTipText='Version " + escapedVersion + " is ready. Open GitHub Releases to download it.';" +
			"$n.ShowBalloonTip(10000);" +
			"Start-Sleep -Seconds 10;" +
			"$n.Dispose()"
		_ = exec.Command("powershell.exe", "-STA", "-NoProfile", "-WindowStyle", "Hidden", "-NonInteractive", "-Command", script).Start()
	}
}
