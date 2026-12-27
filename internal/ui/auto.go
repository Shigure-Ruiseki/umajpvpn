package ui

import (
	"errors"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/shigure-ruiseki/umajpvpn/internal/connect"
	"github.com/shigure-ruiseki/umajpvpn/internal/selector"
	"github.com/shigure-ruiseki/umajpvpn/internal/vpngate"
)

const autoConnectMaxAttempts = 5

type msgAutoConnectAttempt struct {
	server vpngate.Server
	index  int
	ip     string
	err    error
}

func autoConnectCandidates(servers []vpngate.Server) []vpngate.Server {
	filtered, err := selector.Filter(servers, selector.Options{
		CountryCode:   "JP",
		ExcludedCIDRs: selector.DefaultExcludedCIDRs,
	})
	if err != nil {
		return nil
	}

	candidates := selector.SortByPing(filtered)
	if len(candidates) > autoConnectMaxAttempts {
		candidates = candidates[:autoConnectMaxAttempts]
	}
	return candidates
}

func connectAutoCandidate(server vpngate.Server, index int) tea.Cmd {
	return func() tea.Msg {
		_, err := connect.Connect(server.HostName, server.OvpnConfig)
		var ip string
		if err == nil {
			ip, err = connect.WaitForTunnel()
		}
		if err != nil && !errors.Is(err, connect.ErrCancelConnect) {
			_ = connect.Disconnect()
		}
		return msgAutoConnectAttempt{
			server: server,
			index:  index,
			ip:     ip,
			err:    err,
		}
	}
}

func pingLabel(ping int) string {
	if ping <= 0 {
		return "unknown ping"
	}
	return fmt.Sprintf("%dms", ping)
}

func renderAutoConnect(m Model) string {
	var b strings.Builder
	width := contentWidth(m)

	if m.phase == phaseAutoConnecting && m.autoIndex >= 0 && m.autoIndex < len(m.autoCandidates) {
		server := m.autoCandidates[m.autoIndex]
		b.WriteString(TitleStyle.Render("Auto Connect") + "\n")
		b.WriteString(SubtitleStyle.Render(fmt.Sprintf("Attempt %d/%d — %s", m.autoIndex+1, len(m.autoCandidates), server.HostName)) + "\n")
		b.WriteString(fmt.Sprintf("%s  %s\n\n", server.IP, pingStyle(server.Ping)))
		b.WriteString(WarningStyle.Render(m.spinner.View()+" connecting to lowest-ping server...") + "\n")
		b.WriteString(KeyHint("esc", "Cancel") + "  " + KeyHint("q", "Quit"))
	} else {
		b.WriteString(ErrorStyle.Render("Auto Connect failed") + "\n")
		b.WriteString(MutedStyle.Render("All tested low-ping servers failed to establish a working tunnel.") + "\n\n")
		b.WriteString(KeyHint("x", "Retry") + "  " + KeyHint("esc", "Back") + "  " + KeyHint("q", "Quit"))
	}

	if len(m.autoLogs) > 0 {
		b.WriteString("\n\n" + MutedStyle.Render("--- attempts ---") + "\n")
		start := 0
		if len(m.autoLogs) > 6 {
			start = len(m.autoLogs) - 6
		}
		for _, line := range m.autoLogs[start:] {
			b.WriteString(MutedStyle.Render(line) + "\n")
		}
	}
	return Panel(b.String(), width)
}
