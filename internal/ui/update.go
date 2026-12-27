package ui

import (
	"context"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	updater "github.com/shigure-ruiseki/umajpvpn/internal/update"
)

func checkUpdateCmd(version string) tea.Cmd {
	return func() tea.Msg {
		if version == "" || version == "dev" {
			return msgUpdateChecked{}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		release, err := updater.CheckLatest(ctx, version)
		return msgUpdateChecked{release: release, err: err}
	}
}

func installUpdateCmd(release updater.Release) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		return msgUpdateFinished{err: updater.DownloadAndInstall(ctx, release)}
	}
}
