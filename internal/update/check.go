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
		return // Development builds do not have a comparable release version.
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
	parts := strings.SplitN(value, "-", 2)[0]
	fields := strings.Split(parts, ".")
	if len(fields) < 2 || len(fields) > 3 {
		return nil
	}
	for len(fields) < 3 {
		fields = append(fields, "0")
	}
	result := make([]int, 3)
	for i, field := range fields {
		n, err := strconv.Atoi(field)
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
		script := "$ErrorActionPreference='Stop';" +
			"[Windows.UI.Notifications.ToastNotificationManager,Windows.UI.Notifications,ContentType=WindowsRuntime] > $null;" +
			"[Windows.Data.Xml.Dom.XmlDocument,Windows.Data.Xml.Dom.XmlDocument,ContentType=WindowsRuntime] > $null;" +
			"$xml=New-Object Windows.Data.Xml.Dom.XmlDocument;" +
			"$xml.LoadXml('<toast><visual><binding template=\"ToastGeneric\"><text>UmaJPVPN update available</text><text>" + xmlEscape(version) + " is ready to install. Open GitHub Releases to download it.</text></binding></visual></toast>');" +
			"$toast=[Windows.UI.Notifications.ToastNotification]::new($xml);" +
			"[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('UmaJPVPN').Show($toast)"
		_ = exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script).Start()
	}
}

func xmlEscape(value string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;", "'", "&apos;")
	return replacer.Replace(value)
}
