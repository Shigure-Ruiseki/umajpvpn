package selector

import (
	"sort"

	"github.com/shigure-ruiseki/umajpvpn/internal/vpngate"
)

// SortByPing returns an independent copy ordered by the VPN Gate-reported ping.
// A non-positive ping is treated as unknown and sorted after measured values.
// Servers with equal ping are ordered by descending advertised speed.
func SortByPing(servers []vpngate.Server) []vpngate.Server {
	sorted := append([]vpngate.Server(nil), servers...)
	sort.SliceStable(sorted, func(i, j int) bool {
		left, right := sorted[i], sorted[j]
		leftUnknown := left.Ping <= 0
		rightUnknown := right.Ping <= 0
		if leftUnknown != rightUnknown {
			return !leftUnknown
		}
		if leftUnknown {
			return left.Speed > right.Speed
		}
		if left.Ping != right.Ping {
			return left.Ping < right.Ping
		}
		return left.Speed > right.Speed
	})
	return sorted
}
