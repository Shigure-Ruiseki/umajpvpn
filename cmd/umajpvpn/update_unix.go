//go:build !windows

package main

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/shigure-ruiseki/umajpvpn/internal/updater"
)

func notifyUpdate(release updater.Release) {
	version := strings.TrimPrefix(release.TagName, "v")
	title := "UmaJPVPN update available"
	body := fmt.Sprintf("Version %s is available. Visit %s to update.", version, release.HTMLURL)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if runtime.GOOS == "darwin" {
		script := "display notification " + strconv.Quote(body) + " with title " + strconv.Quote(title)
		_ = exec.CommandContext(ctx, "osascript", "-e", script).Run()
		return
	}

	if _, err := exec.LookPath("notify-send"); err == nil {
		_ = exec.CommandContext(ctx, "notify-send", "-a", "UmaJPVPN", title, body).Run()
	}
}
