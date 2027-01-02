package vpngate

import (
	"context"
	"encoding/base64"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	mirrorTimeout   = 10 * time.Second
	fallbackTimeout = 30 * time.Second
	maxCSVSize      = 32 << 20
)

const (
	mirrorAPIURL   = "https://cdn.jsdelivr.net/gh/GeorgeXie2333/vpngate-list-mirror@latest/data/vpngate.csv"
	officialAPIURL = "https://www.vpngate.net/api/iphone/"
)

var httpClient = &http.Client{
	Timeout: 30 * time.Second,
}

// Fetch downloads VPN Gate servers from the jsDelivr mirror first and falls
// back to the official VPN Gate API if the mirror fails.
func Fetch() ([]Server, error) {
	return fetchFromSources([]string{mirrorAPIURL, officialAPIURL})
}

func fetchFromSources(urls []string) ([]Server, error) {
	var errs []string
	for i, url := range urls {
		timeout := fallbackTimeout
		if i == 0 && len(urls) > 1 {
			timeout = mirrorTimeout
		}
		servers, err := fetchFromURL(url, timeout)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", url, err))
			continue
		}
		if len(servers) == 0 {
			errs = append(errs, fmt.Sprintf("%s: returned no valid servers", url))
			continue
		}
		return servers, nil
	}
	return nil, fmt.Errorf("all VPN Gate sources failed (%s)", strings.Join(errs, "; "))
}

func fetchFromURL(url string, timeout time.Duration) ([]Server, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "umajpvpn/1.0")
	req.Header.Set("Accept", "text/csv,*/*")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP status: %s", resp.Status)
	}

	limited := &io.LimitedReader{R: resp.Body, N: maxCSVSize + 1}
	servers, err := parseCSV(limited)
	if limited.N <= 0 {
		return nil, fmt.Errorf("VPN Gate CSV response exceeds %d bytes", maxCSVSize)
	}
	return servers, err
}

func parseCSV(body io.Reader) ([]Server, error) {
	reader := csv.NewReader(body)
	reader.Comment = '*'
	reader.LazyQuotes = true
	reader.FieldsPerRecord = -1

	var servers []Server

	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(row) < 15 {
			continue
		}

		// Skip CSV header if present.
		if strings.EqualFold(strings.TrimSpace(row[0]), "HostName") {
			continue
		}

		// Only parse Japan VPN Gate relays for UmaJPVPN.
		if !strings.EqualFold(strings.TrimSpace(row[6]), "JP") {
			continue
		}

		ping, _ := strconv.Atoi(strings.TrimSpace(row[3]))
		speed, _ := strconv.Atoi(strings.TrimSpace(row[4]))
		sessions, _ := strconv.Atoi(strings.TrimSpace(row[7]))

		ovpnRaw := strings.TrimSpace(row[14])
		ovpnBytes, err := base64.StdEncoding.DecodeString(ovpnRaw)
		if err != nil {
			// Some CSV sources may use URL-safe Base64.
			ovpnBytes, err = base64.URLEncoding.DecodeString(ovpnRaw)
			if err != nil {
				continue
			}
		}

		if len(ovpnBytes) == 0 {
			continue
		}

		servers = append(servers, Server{
			HostName:     strings.TrimSpace(row[0]),
			IP:           strings.TrimSpace(row[1]),
			Ping:         ping,
			Speed:        speed / 125000,
			CountryLong:  strings.TrimSpace(row[5]),
			CountryShort: strings.TrimSpace(row[6]),
			Sessions:     sessions,
			Operator:     strings.TrimSpace(row[12]),
			Message:      strings.TrimSpace(row[13]),
			OvpnConfig:   ovpnBytes,
		})
	}

	if len(servers) == 0 {
		return nil, fmt.Errorf("CSV contained no valid VPN servers")
	}

	return servers, nil
}
