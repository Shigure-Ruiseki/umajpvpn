package ui

import (
	"errors"
	"os/exec"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/shigure-ruiseki/umajpvpn/internal/connect"
	"github.com/shigure-ruiseki/umajpvpn/internal/favstore"
	"github.com/shigure-ruiseki/umajpvpn/internal/selector"
	updater "github.com/shigure-ruiseki/umajpvpn/internal/update"
	"github.com/shigure-ruiseki/umajpvpn/internal/vpngate"
)

type phase int

const (
	phaseLoading phase = iota
	phaseList
	phaseDetail
	phaseConnecting
	phaseConnected
	phaseError
	phaseAutoConnecting
	phaseAutoFailed
)

type msgServersFetched struct {
	servers []vpngate.Server
	err     error
}

type msgOpenVPNStarted struct {
	err error
}

type msgConnected struct {
	ip  string
	err error
}

type msgDisconnect struct{}

type msgCancelled struct{}

type msgSudoRefresh struct{}

type msgUpdateChecked struct {
	release *updater.Release
	err     error
}

type msgUpdateFinished struct {
	err error
}

type Model struct {
	phase      phase
	width      int
	height     int
	servers    []vpngate.Server
	filtered   []vpngate.Server
	cursor     int
	listScroll int
	filter     string

	connected  vpngate.Server
	assignedIP string
	spinner    spinner.Model
	err        error
	logs       []string

	favStore         *favstore.Store
	offlineFavorites []vpngate.Server
	offlineSet       map[string]bool
	autoCandidates   []vpngate.Server
	autoIndex        int
	autoLogs         []string
	version          string
	latestRelease    *updater.Release
	updating         bool
	updateErr        error
}

func InitialModel(store *favstore.Store, versions ...string) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	version := "dev"
	if len(versions) > 0 && strings.TrimSpace(versions[0]) != "" {
		version = strings.TrimSpace(versions[0])
	}

	return Model{
		version:    version,
		phase:      phaseLoading,
		filter:     "all",
		spinner:    s,
		favStore:   store,
		offlineSet: make(map[string]bool),
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		fetchServers(),
		sudoRefreshCmd(),
		checkUpdateCmd(m.version),
	)
}

func sudoRefreshCmd() tea.Cmd {
	return tea.Tick(4*time.Minute, func(t time.Time) tea.Msg {
		return msgSudoRefresh{}
	})
}

func fetchServers() tea.Cmd {
	return func() tea.Msg {
		servers, err := vpngate.Fetch()
		return msgServersFetched{servers: servers, err: err}
	}
}

func connectToServer(s vpngate.Server) tea.Cmd {
	return func() tea.Msg {
		_, err := connect.Connect(s.HostName, s.OvpnConfig)
		return msgOpenVPNStarted{err: err}
	}
}

func waitForTunnel() tea.Cmd {
	return func() tea.Msg {
		ip, err := connect.WaitForTunnel()
		if errors.Is(err, connect.ErrCancelConnect) {
			return msgCancelled{}
		}
		return msgConnected{ip: ip, err: err}
	}
}

func disconnect() tea.Cmd {
	return func() tea.Msg {
		_ = connect.Disconnect()
		return msgDisconnect{}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		if msg.Height < 6 || msg.Height > 200 {
			msg.Height = 24
		}
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.favStore.Save()
			connect.Disconnect()
			return m, tea.Quit

		case "up", "k":
			if m.phase == phaseList && m.cursor > 0 {
				m.cursor--
				m.adjustListScroll()
			}

		case "down", "j":
			if m.phase == phaseList && m.cursor < len(m.filtered)-1 {
				m.cursor++
				m.adjustListScroll()
			}

		case "pgup":
			if m.phase == phaseList {
				m.pageUp()
			}

		case "pgdown":
			if m.phase == phaseList {
				m.pageDown()
			}

		case "enter":
			if m.phase == phaseList {
				m.phase = phaseDetail
			} else if m.phase == phaseDetail && !m.isConnected() {
				if len(m.filtered) > 0 && !m.offlineSet[m.filtered[m.cursor].IP] {
					m.phase = phaseConnecting
					m.logs = []string{"connecting VPN tunnel..."}
					return m, connectToServer(m.filtered[m.cursor])
				}
			}

		case "esc":
			switch m.phase {
			case phaseAutoConnecting:
				connect.Cancel()
				m.phase = phaseList
				m.autoCandidates = nil
				m.autoLogs = nil
			case phaseAutoFailed:
				m.phase = phaseList
				m.autoCandidates = nil
				m.autoLogs = nil
			case phaseConnecting:
				connect.Cancel()
				m.phase = phaseDetail
				m.logs = append(m.logs, "cancelled")
			case phaseDetail:
				m.phase = phaseList
			}

		case "d":
			if m.phase == phaseConnected || m.phase == phaseDetail {
				return m, disconnect()
			}

		case "r":
			if m.phase == phaseList {
				m.phase = phaseLoading
				return m, tea.Batch(m.spinner.Tick, fetchServers())
			}

		case "f":
			if m.phase == phaseList {
				m.filter = "fast"
				m.applyFilter()
			}

		case "v":
			if m.phase == phaseList {
				m.filter = "fav"
				m.applyFilter()
			}

		case "x":
			if m.phase == phaseList && !m.isConnected() {
				m.autoCandidates = autoConnectCandidates(m.servers)
				if len(m.autoCandidates) == 0 {
					m.phase = phaseError
					m.err = errors.New("no eligible Japan VPN Gate servers found")
					return m, nil
				}
				m.autoIndex = 0
				m.autoLogs = []string{"trying " + m.autoCandidates[0].HostName}
				m.phase = phaseAutoConnecting
				return m, connectAutoCandidate(m.autoCandidates[0], 0)
			}
			if m.phase == phaseAutoFailed && len(m.autoCandidates) > 0 {
				m.autoIndex = 0
				m.autoLogs = []string{"retrying " + m.autoCandidates[0].HostName}
				m.phase = phaseAutoConnecting
				return m, connectAutoCandidate(m.autoCandidates[0], 0)
			}

		case "s":
			m.toggleFavorite()

		case "u":
			if m.latestRelease != nil && !m.updating && m.phase != phaseConnecting && m.phase != phaseAutoConnecting {
				m.updating = true
				m.updateErr = nil
				if m.favStore != nil {
					_ = m.favStore.Save()
				}
				_ = connect.Disconnect()
				return m, installUpdateCmd(*m.latestRelease)
			}
		}

	case msgUpdateChecked:
		if msg.err == nil {
			m.latestRelease = msg.release
		}

	case msgUpdateFinished:
		if msg.err != nil {
			m.updating = false
			m.updateErr = msg.err
			return m, nil
		}
		return m, tea.Quit

	case msgServersFetched:
		if msg.err != nil {
			m.phase = phaseError
			m.err = msg.err
			return m, nil
		}
		m.servers = msg.servers
		m.detectOfflineFavorites()
		m.applyFilter()
		m.phase = phaseList
		m.cursor = 0
		m.listScroll = 0

	case msgAutoConnectAttempt:
		if m.phase != phaseAutoConnecting {
			return m, nil
		}
		if errors.Is(msg.err, connect.ErrCancelConnect) {
			m.phase = phaseList
			m.autoCandidates = nil
			m.autoLogs = nil
			return m, nil
		}
		if msg.err == nil {
			m.connected = msg.server
			m.assignedIP = msg.ip
			m.phase = phaseConnected
			m.logs = []string{"auto-connected to " + msg.server.HostName, "connected with IP: " + msg.ip}
			m.autoCandidates = nil
			m.autoLogs = nil
			return m, nil
		}

		m.autoLogs = append(m.autoLogs, msg.server.HostName+" ("+pingLabel(msg.server.Ping)+"): "+msg.err.Error())
		if msg.index+1 < len(m.autoCandidates) {
			m.autoIndex = msg.index + 1
			next := m.autoCandidates[m.autoIndex]
			m.autoLogs = append(m.autoLogs, "trying "+next.HostName)
			return m, connectAutoCandidate(next, m.autoIndex)
		}
		m.phase = phaseAutoFailed
		return m, nil

	case msgOpenVPNStarted:
		if m.phase != phaseConnecting {
			return m, nil
		}
		if msg.err != nil {
			m.phase = phaseDetail
			m.logs = append(m.logs, "error: "+msg.err.Error())
			return m, nil
		}
		return m, waitForTunnel()

	case msgConnected:
		if m.phase != phaseConnecting {
			return m, nil
		}
		if msg.err != nil {
			m.phase = phaseDetail
			m.logs = append(m.logs, "error: "+msg.err.Error())
			return m, nil
		}
		m.connected = m.filtered[m.cursor]
		m.assignedIP = msg.ip
		m.phase = phaseConnected
		m.logs = append(m.logs, "connected with IP: "+msg.ip)

	case msgCancelled:
		if m.phase == phaseConnecting {
			m.phase = phaseDetail
		}
		return m, nil

	case msgDisconnect:
		m.connected = vpngate.Server{}
		m.assignedIP = ""
		m.autoCandidates = nil
		m.autoLogs = nil
		m.phase = phaseList

	case msgSudoRefresh:
		go func() {
			_ = exec.Command("sudo", "-n", "-v").Run()
		}()
		return m, sudoRefreshCmd()

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m *Model) isConnected() bool {
	return m.connected.HostName != ""
}

func (m *Model) detectOfflineFavorites() {
	favs := m.favStore.GetAll()
	m.offlineFavorites = nil
	m.offlineSet = make(map[string]bool)

	online := make(map[string]bool)
	for _, s := range m.servers {
		online[s.IP] = true
	}

	for _, f := range favs {
		if !strings.EqualFold(f.CountryShort, "JP") {
			continue
		}
		if !online[f.IP] {
			m.offlineFavorites = append(m.offlineFavorites, vpngate.Server{
				HostName:     f.HostName,
				IP:           f.IP,
				CountryLong:  f.CountryLong,
				CountryShort: f.CountryShort,
			})
			m.offlineSet[f.IP] = true
		}
	}
}

func (m *Model) applyFilter() {
	filtered, err := selector.Filter(m.servers, selector.Options{
		CountryCode:   "JP",
		ExcludedCIDRs: selector.DefaultExcludedCIDRs,
	})
	if err != nil {
		m.err = err
		m.filtered = nil
		return
	}
	m.filtered = filtered

	if m.filter == "fast" {
		sort.Slice(m.filtered, func(i, j int) bool {
			return m.filtered[i].Speed > m.filtered[j].Speed
		})
	}
	if m.filter == "fav" {
		var favs []vpngate.Server
		for _, server := range m.filtered {
			if m.favStore.IsFavorite(server.IP) {
				favs = append(favs, server)
			}
		}
		favs = append(favs, m.offlineFavorites...)
		m.filtered = favs
	}
	if len(m.filtered) == 0 {
		m.cursor = 0
		m.listScroll = 0
		return
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = len(m.filtered) - 1
	}
	m.adjustListScroll()
}

func (m *Model) toggleFavorite() {
	if m.phase != phaseList && m.phase != phaseDetail {
		return
	}

	if m.phase == phaseList {
		if len(m.filtered) == 0 || m.cursor >= len(m.filtered) {
			return
		}

		ip := m.filtered[m.cursor].IP
		offline := m.offlineSet[ip]
		if offline {
			m.favStore.Remove(ip)
			m.detectOfflineFavorites()
			m.applyFilter()
			return
		}
		if m.favStore.IsFavorite(ip) {
			m.favStore.Remove(ip)
		} else {
			s := m.filtered[m.cursor]
			m.favStore.Add(s.IP, s.HostName, s.CountryShort, s.CountryLong)
		}
		m.detectOfflineFavorites()
		m.applyFilter()
		return
	}

	if m.phase == phaseDetail && len(m.filtered) > 0 {
		s := m.filtered[m.cursor]
		if m.favStore.IsFavorite(s.IP) {
			m.favStore.Remove(s.IP)
		} else {
			m.favStore.Add(s.IP, s.HostName, s.CountryShort, s.CountryLong)
		}
		m.detectOfflineFavorites()
		return
	}
}

func (m Model) View() string {
	content := ""
	switch m.phase {
	case phaseLoading:
		content = "\n\n  " + m.spinner.View() + " fetching servers...\n"

	case phaseError:
		content = ErrorStyle.Render("\n  error: "+m.err.Error()) +
			"\n\n" + MutedStyle.Render("  q for exit")

	case phaseList:
		content = "\n" + renderList(m)

	case phaseDetail, phaseConnecting, phaseConnected:
		content = "\n" + renderDetail(m)

	case phaseAutoConnecting, phaseAutoFailed:
		content = "\n" + renderAutoConnect(m)
	}

	if m.updating {
		content += "\n\n" + WarningStyle.Render(m.spinner.View()+" downloading and installing update...")
	} else if m.latestRelease != nil {
		content += "\n\n" + GreenStyle.Render("Update available: "+m.latestRelease.TagName+" — press u to download and install")
	}
	if m.updateErr != nil {
		content += "\n" + ErrorStyle.Render("Update failed: "+m.updateErr.Error())
	}

	if m.width == 0 && m.height == 0 {
		return BaseStyle.Render(content)
	}
	w := m.width
	h := m.height
	if w == 0 {
		w = 80
	}
	if h == 0 {
		h = 24
	}
	return BaseStyle.Render(lipgloss.Place(
		w, h,
		lipgloss.Center, lipgloss.Top,
		content,
	))
}
