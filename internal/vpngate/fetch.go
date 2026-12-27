
package vpngate

import (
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
	githubMirrorURL = "https://cdn.jsdelivr.net/gh/GeorgeXie2333/vpngate-list-mirror@latest/data/vpngate.csv"
	officialAPIURL  = "https://www.vpngate.net/api/iphone/"
)

var httpClient = &http.Client{
	Timeout: 30 * time.Second,
}

// Fetch downloads VPN Gate servers from GitHub first.
// If GitHub fails, it falls back to the official VPN Gate API.
func Fetch() ([]Server, error) {
	servers, err := fetchFromURL(githubMirrorURL)
	if err == nil && len(servers) > 0 {
		return servers, nil
	}

	// Fallback to official VPN Gate API.
	fallbackServers, fallbackErr := fetchFromURL(officialAPIURL)
	if fallbackErr == nil && len(fallbackServers) > 0 {
		return fallbackServers, nil
	}

	if err != nil && fallbackErr != nil {
		return nil, fmt.Errorf(
			"GitHub mirror failed: %v; official API failed: %v",
			err,
			fallbackErr,
		)
	}

	return nil, fmt.Errorf("no valid VPN Gate servers received")
}

func fetchFromURL(url string) ([]Server, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "vg5-vpngate-client/1.0")
	req.Header.Set("Accept", "text/csv,*/*")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP status: %s", resp.Status)
	}

	return parseCSV(resp.Body)
}

func parseCSV(body io.Reader) ([]Server, error) {
	reader := csv.NewReader(body)
	reader.Comment = '*'
	reader.LazyQuotes = true
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var servers []Server

	for _, row := range records {
		if len(row) < 15 {
			continue
		}

		// Only parse Japan VPN Gate relays for UmaJPVPN.
		if !strings.EqualFold(strings.TrimSpace(row[6]), "JP") {
			continue
		}

		// Skip CSV header if present.
		if strings.EqualFold(strings.TrimSpace(row[0]), "HostName") {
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
