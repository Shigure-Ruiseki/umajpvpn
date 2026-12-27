package connect

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const gameAPICheckTimeout = 4 * time.Second

var (
	// ErrGameAPIBlocked indicates that the game API explicitly rejected the
	// relay's public IP.
	ErrGameAPIBlocked = errors.New("game API access blocked")
	// ErrGameAPIUnreachable indicates that the API could not be reached, so
	// the relay's access status could not be verified.
	ErrGameAPIUnreachable = errors.New("game API is unreachable")
	// ErrGameAPIRateLimited indicates that the API is rate-limiting this relay.
	ErrGameAPIRateLimited = errors.New("game API rate limited")
)

// CheckGameAPI probes the game API over the active system routes. Call it only
// after the OpenVPN tunnel is established.
func CheckGameAPI() error {
	transport := &http.Transport{
		Proxy:                 nil, // Do not let an environment proxy bypass the VPN route.
		TLSHandshakeTimeout:   gameAPICheckTimeout,
		ResponseHeaderTimeout: gameAPICheckTimeout,
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   gameAPICheckTimeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	defer transport.CloseIdleConnections()

	return checkGameAPI("https://"+gameAPIHostname+"/", client)
}

func checkGameAPI(endpoint string, client *http.Client) error {
	ctx, cancel := context.WithTimeout(context.Background(), gameAPICheckTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("create game API check request: %w", err)
	}
	req.Header.Set("User-Agent", "umajpvpn-connectivity-check")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrGameAPIUnreachable, err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))

	switch resp.StatusCode {
	case http.StatusForbidden, http.StatusUnavailableForLegalReasons:
		return fmt.Errorf("%w (HTTP %d)", ErrGameAPIBlocked, resp.StatusCode)
	case http.StatusTooManyRequests:
		return fmt.Errorf("%w (HTTP %d)", ErrGameAPIRateLimited, resp.StatusCode)
	default:
		// Any HTTP response proves HTTPS reached the API host. It does not
		// imply that a game session or a particular API operation is authorized.
		return nil
	}
}
