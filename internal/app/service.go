package app

import (
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/shigure-ruiseki/umajpvpn/internal/connect"
	"github.com/shigure-ruiseki/umajpvpn/internal/favstore"
	"github.com/shigure-ruiseki/umajpvpn/internal/selector"
	"github.com/shigure-ruiseki/umajpvpn/internal/vpngate"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type Server struct {
	HostName     string `json:"hostName"`
	IP           string `json:"ip"`
	Ping         int    `json:"ping"`
	Speed        int    `json:"speed"`
	CountryLong  string `json:"countryLong"`
	CountryShort string `json:"countryShort"`
	Sessions     int    `json:"sessions"`
	Operator     string `json:"operator"`
	Favorite     bool   `json:"favorite"`
}

type Favorite struct {
	IP       string `json:"ip"`
	HostName string `json:"hostName"`
	Alias    string `json:"alias,omitempty"`
	SavedAt  string `json:"savedAt"`
}

type ConnectionStatus struct {
	State  string `json:"state"`
	Server string `json:"server,omitempty"`
	IP     string `json:"ip,omitempty"`
	Error  string `json:"error,omitempty"`
}

type Service struct {
	mu               sync.RWMutex
	servers          []vpngate.Server
	favorites        *favstore.Store
	preferences      *preferencesStore
	status           ConnectionStatus
	connecting       bool
	processRunning   bool
	connectAttempt   uint64
	launchingAttempt uint64
}

func NewService() (*Service, error) {
	path, err := favstore.DefaultPath()
	if err != nil {
		return nil, fmt.Errorf("resolve favorites path: %w", err)
	}
	store := favstore.New(path)
	if err := store.Load(); err != nil {
		return nil, fmt.Errorf("load favorites: %w", err)
	}
	preferences, err := newPreferencesStore(filepath.Join(filepath.Dir(path), "preferences.json"))
	if err != nil {
		return nil, fmt.Errorf("load preferences: %w", err)
	}
	service := &Service{
		favorites:   store,
		preferences: preferences,
		status:      ConnectionStatus{State: "disconnected"},
	}
	connect.SetLogHandler(func(level, message string) {
		service.emit("vpn:log", map[string]string{"level": level, "message": message})
	})
	return service, nil
}

func (s *Service) RefreshServers() ([]Server, error) {
	servers, err := vpngate.Fetch()
	if err != nil {
		return nil, err
	}
	filtered, err := selector.Filter(servers, selector.Options{
		CountryCode:   "JP",
		ExcludedCIDRs: selector.DefaultExcludedCIDRs,
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		return filtered[i].Speed > filtered[j].Speed
	})

	s.mu.Lock()
	s.servers = filtered
	s.mu.Unlock()
	return s.ListServers(), nil
}

func (s *Service) ListServers() []Server {
	s.mu.RLock()
	servers := append([]vpngate.Server(nil), s.servers...)
	s.mu.RUnlock()

	favs := s.favorites.GetAll()
	favSet := make(map[string]struct{}, len(favs))
	for _, fav := range favs {
		favSet[fav.IP] = struct{}{}
	}

	result := make([]Server, 0, len(servers))
	for _, item := range servers {
		_, isFav := favSet[item.IP]
		result = append(result, Server{
			HostName: item.HostName, IP: item.IP, Ping: item.Ping,
			Speed: item.Speed, CountryLong: item.CountryLong,
			CountryShort: item.CountryShort, Sessions: item.Sessions,
			Operator: item.Operator, Favorite: isFav,
		})
	}
	return result
}

func (s *Service) ListFavorites() []Favorite {
	items := s.favorites.GetAll()
	result := make([]Favorite, 0, len(items))
	for _, item := range items {
		result = append(result, Favorite{
			IP: item.IP, HostName: item.HostName, Alias: item.Alias, SavedAt: item.SavedAt,
		})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].HostName < result[j].HostName })
	return result
}

func (s *Service) ToggleFavorite(ip string) error {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return errors.New("server IP is required")
	}
	s.mu.RLock()
	var selected *vpngate.Server
	for i := range s.servers {
		if s.servers[i].IP == ip {
			copy := s.servers[i]
			selected = &copy
			break
		}
	}
	s.mu.RUnlock()

	if s.favorites.IsFavorite(ip) {
		s.favorites.Remove(ip)
	} else {
		if selected == nil {
			return errors.New("server is not in the current server list")
		}
		s.favorites.Add(selected.IP, selected.HostName, selected.CountryShort, selected.CountryLong)
	}
	return s.favorites.Save()
}

// GetPreferences returns persisted desktop preferences.
func (s *Service) GetPreferences() Preferences {
	return s.preferences.get()
}

// SetMinimizeOnClose controls whether closing the main window hides it in the
// system tray instead of terminating the application.
func (s *Service) SetMinimizeOnClose(enabled bool) error {
	current := s.preferences.get()
	current.MinimizeOnClose = enabled
	return s.preferences.set(current)
}

func (s *Service) GetConnectionStatus() ConnectionStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.status
}

// Connect starts OpenVPN asynchronously. Only the selected relay's config is
// downloaded and kept in memory for the duration of the launch operation.
func (s *Service) Connect(ip string) error {
	s.mu.Lock()
	var selected *vpngate.Server
	for i := range s.servers {
		if s.servers[i].IP == ip {
			copy := s.servers[i]
			selected = &copy
			break
		}
	}
	if selected == nil {
		s.mu.Unlock()
		return errors.New("select a server from the refreshed server list")
	}
	if s.launchingAttempt != 0 {
		s.mu.Unlock()
		return errors.New("previous VPN connection is still starting")
	}
	s.connectAttempt++
	attempt := s.connectAttempt
	hadActive := s.connecting || s.status.State == "connected"
	shouldCancel := s.processRunning || s.status.State == "connected"
	s.connecting = true
	s.status = ConnectionStatus{State: "connecting", Server: selected.HostName}
	s.mu.Unlock()
	if hadActive {
		s.emit("vpn:log", map[string]string{"level": "info", "message": "Ending previous VPN connection before connecting to the new relay"})
		if shouldCancel {
			connect.Cancel()
		}
	}
	s.emit("vpn:status", s.GetConnectionStatus())

	go func(server vpngate.Server) {
		s.emit("vpn:log", map[string]string{"level": "info", "message": fmt.Sprintf("Connecting to relay · %s (%s)", server.HostName, server.IP)})

		config, err := vpngate.FetchServerConfig(server.IP)
		if err != nil {
			s.mu.RLock()
			cancelled := attempt != s.connectAttempt || !s.connecting
			s.mu.RUnlock()
			if cancelled {
				return
			}
		}
		if err == nil {
			// Keep the config lifetime short, including when this attempt was
			// cancelled while its feed request was in flight.
			defer func() {
				for i := range config {
					config[i] = 0
				}
			}()

			s.mu.Lock()
			if attempt != s.connectAttempt || !s.connecting {
				s.mu.Unlock()
				return
			}
			s.launchingAttempt = attempt
			s.mu.Unlock()

			_, err = connect.Connect(server.HostName, config)
			for i := range config {
				config[i] = 0
			}
			config = nil

			s.mu.Lock()
			cancelled := attempt != s.connectAttempt || !s.connecting
			if s.launchingAttempt == attempt {
				s.launchingAttempt = 0
			}
			if err == nil && !cancelled {
				s.processRunning = true
			}
			s.mu.Unlock()
			if cancelled {
				if err == nil {
					connect.Cancel()
				}
				return
			}
		}
		if err == nil {
			var assignedIP string
			assignedIP, err = connect.WaitForTunnel()
			s.mu.Lock()
			cancelled := attempt != s.connectAttempt || !s.connecting
			if cancelled {
				s.processRunning = false
				s.mu.Unlock()
				return
			}
			if err == nil {
				s.status = ConnectionStatus{State: "connected", Server: server.HostName, IP: assignedIP}
				s.connecting = false
				s.mu.Unlock()
				s.emit("vpn:status", s.GetConnectionStatus())
				return
			}
			s.processRunning = false
			s.mu.Unlock()
		}

		if errors.Is(err, connect.ErrCancelConnect) {
			err = nil
		}
		s.mu.Lock()
		if attempt != s.connectAttempt {
			s.mu.Unlock()
			return
		}
		s.connecting = false
		if err != nil {
			s.status = ConnectionStatus{State: "error", Server: server.HostName, Error: err.Error()}
		} else {
			s.status = ConnectionStatus{State: "disconnected"}
		}
		s.mu.Unlock()
		s.emit("vpn:status", s.GetConnectionStatus())
		if err != nil {
			s.emit("vpn:log", map[string]string{"level": "error", "message": fmt.Sprintf("Connection failed · %s · %v", server.HostName, err)})
			slog.Error("VPN connection failed", "server", server.HostName, "error", err)
		}
	}(*selected)
	return nil
}

func (s *Service) Disconnect() error {
	s.mu.Lock()
	if !s.connecting && s.status.State != "connected" {
		s.mu.Unlock()
		return nil
	}
	shouldCancel := s.processRunning || s.status.State == "connected"
	launchInProgress := s.launchingAttempt != 0
	s.connectAttempt++ // invalidate any config fetch that has not launched yet
	s.processRunning = false
	s.status = ConnectionStatus{State: "disconnecting"}
	s.mu.Unlock()
	s.emit("vpn:status", s.GetConnectionStatus())

	// A config fetch has no OpenVPN process to cancel. If Connect is currently
	// launching, its goroutine observes the invalidated attempt and cancels as
	// soon as the launch call returns.
	if shouldCancel && !launchInProgress {
		connect.Cancel()
	}
	s.mu.Lock()
	s.connecting = false
	s.status = ConnectionStatus{State: "disconnected"}
	s.mu.Unlock()
	s.emit("vpn:status", s.GetConnectionStatus())
	return nil
}

func (s *Service) emit(name string, data any) {
	if desktop := application.Get(); desktop != nil && desktop.Event != nil {
		desktop.Event.Emit(name, data)
	}
}

// ServiceShutdown tears down an active tunnel and exits the elevated helper before the desktop process exits.
func (s *Service) ServiceShutdown() error {
	err := s.Disconnect()
	connect.ShutdownHelper()
	return err
}

// ServiceStartup requests administrator privileges once when the app starts on Linux
// so subsequent VPN switches do not prompt again.
func (s *Service) ServiceStartup() error {
	go func() {
		if err := connect.InitElevation(); err != nil {
			slog.Warn("initial elevation skipped or cancelled", "error", err)
		}
	}()
	return nil
}
