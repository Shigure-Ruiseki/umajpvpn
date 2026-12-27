package main

import (
	"context"
	"strings"
	"time"

	"github.com/shigure-ruiseki/umajpvpn/internal/updater"
)

func checkForUpdates() {
	version := strings.TrimSpace(Version)
	if version == "" || version == "dev" || strings.HasPrefix(version, "dev-") {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	release, err := updater.CheckLatest(ctx, version)
	if err != nil || release == nil {
		return
	}
	notifyUpdate(*release)
}
