//go:build unix || windows

package connect

const (
	GameAPIHostname  = "api.games.umamusume.jp"
	gameAPIHostname  = GameAPIHostname
	hostsBeginMarker = "# BEGIN UMAJPVPN managed entries"
	hostsEndMarker   = "# END UMAJPVPN managed entries"
)
