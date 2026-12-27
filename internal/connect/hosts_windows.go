//go:build windows

package connect

import (
	"context"
	"fmt"
	"net"
)

const GameAPIHostname = "api.games.umamusume.jp"
const gameAPIHostname = GameAPIHostname

// PrepareGameAPIHosts checks that the game API hostname resolves before the
// application starts. Windows manages DNS through its network configuration,
// so no hosts-file modification is needed.
func PrepareGameAPIHosts() error {
	return ensureGameAPIHosts()
}

func ensureGameAPIHosts() error {
	ips, err := net.DefaultResolver.LookupIP(context.Background(), "ip4", gameAPIHostname)
	if err != nil {
		return fmt.Errorf("resolve %s: %w", gameAPIHostname, err)
	}
	if len(ips) == 0 {
		return fmt.Errorf("DNS returned no IPv4 addresses for %s", gameAPIHostname)
	}
	return nil
}
