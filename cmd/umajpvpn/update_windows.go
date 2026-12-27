//go:build windows

package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/shigure-ruiseki/umajpvpn/internal/updater"
)

func notifyUpdate(release updater.Release) {
	version := strings.TrimPrefix(release.TagName, "v")
	title := "UmaJPVPN update available"
	body := "Version " + version + " is available. Visit " + release.HTMLURL + " to update."

	const script = `
[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null
$template = [Windows.UI.Notifications.ToastTemplateType]::ToastText02
$xml = [Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent($template)
$text = $xml.GetElementsByTagName("text")
$text.Item(0).AppendChild($xml.CreateTextNode($env:UMAJPVPN_UPDATE_TITLE)) > $null
$text.Item(1).AppendChild($xml.CreateTextNode($env:UMAJPVPN_UPDATE_BODY)) > $null
$toast = [Windows.UI.Notifications.ToastNotification]::new($xml)
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier("Windows PowerShell").Show($toast)
`

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-WindowStyle", "Hidden", "-Command", script)
	cmd.Env = append(os.Environ(),
		"UMAJPVPN_UPDATE_TITLE="+title,
		"UMAJPVPN_UPDATE_BODY="+body,
	)
	_ = cmd.Run()
}
