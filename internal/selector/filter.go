package selector

import (
	"fmt"
	"net"
	"strings"

	"github.com/shigure-ruiseki/umajpvpn/internal/vpngate"
)

// DefaultExcludedCIDRs contains relay ranges that should be skipped by default.
// Keep this configurable: VPN Gate relay availability and service reachability can change.
var DefaultExcludedCIDRs = []string{}

// Options controls the server candidates returned to the UI.
type Options struct {
	CountryCode   string
	ExcludedCIDRs []string
}

// Filter returns a new slice and never mutates the input.
func Filter(servers []vpngate.Server, options Options) ([]vpngate.Server, error) {
	excluded := make([]*net.IPNet, 0, len(options.ExcludedCIDRs))
	for _, raw := range options.ExcludedCIDRs {
		_, network, err := net.ParseCIDR(strings.TrimSpace(raw))
		if err != nil {
			return nil, fmt.Errorf("invalid excluded CIDR %q: %w", raw, err)
		}
		excluded = append(excluded, network)
	}

	country := strings.ToUpper(strings.TrimSpace(options.CountryCode))
	filtered := make([]vpngate.Server, 0, len(servers))
	for _, server := range servers {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(server.HostName)), "public-vpn-") {
			continue
		}
		if country != "" && !strings.EqualFold(server.CountryShort, country) {
			continue
		}

		ip := net.ParseIP(strings.TrimSpace(server.IP))
		if ip == nil {
			continue
		}
		blocked := false
		for _, network := range excluded {
			if network.Contains(ip) {
				blocked = true
				break
			}
		}
		if !blocked {
			filtered = append(filtered, server)
		}
	}
	return filtered, nil
}
