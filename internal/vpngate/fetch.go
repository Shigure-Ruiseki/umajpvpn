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

const officialAPIURL = "https://www.vpngate.net/api/iphone/"

var httpClient = &http.Client{
	Timeout: 30 * time.Second,
}

// Fetch downloads VPN Gate metadata without decoding or retaining every relay's
// OpenVPN configuration. The configuration is fetched separately on demand.
func Fetch() ([]Server, error) {
	servers, err := fetchFromURL(officialAPIURL)
	if err != nil {
		return nil, fmt.Errorf("official VPN Gate API failed: %w", err)
	}
	if len(servers) == 0 {
		return nil, fmt.Errorf("official VPN Gate API returned no valid servers")
	}

	return servers, nil
}

// FetchServerConfig downloads the current feed and decodes only the config for
// the requested relay. This keeps the long-lived server list lightweight.
func FetchServerConfig(ip string) ([]byte, error) {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return nil, fmt.Errorf("server IP is required")
	}

	req, err := http.NewRequest(http.MethodGet, officialAPIURL, nil)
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

	config, err := parseServerConfig(resp.Body, ip)
	if err != nil {
		return nil, fmt.Errorf("find OpenVPN config for %s: %w", ip, err)
	}
	return config, nil
}

func fetchFromURL(url string) ([]Server, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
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

	return parseCSV(resp.Body)
}

func newCSVReader(body io.Reader) *csv.Reader {
	reader := csv.NewReader(body)
	reader.Comment = '*'
	reader.LazyQuotes = true
	reader.FieldsPerRecord = -1
	return reader
}

func parseCSV(body io.Reader) ([]Server, error) {
	reader := newCSVReader(body)
	var servers []Server

	// Read and process one row at a time. ReadAll() retained the complete CSV
	// (including large Base64 configs) while the parsed server slice was built.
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

		if strings.EqualFold(strings.TrimSpace(row[0]), "HostName") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(row[6]), "JP") {
			continue
		}
		// A config must exist, but decoding it is deferred until connection.
		if strings.TrimSpace(row[14]) == "" {
			continue
		}

		ping, _ := strconv.Atoi(strings.TrimSpace(row[3]))
		speed, _ := strconv.Atoi(strings.TrimSpace(row[4]))
		sessions, _ := strconv.Atoi(strings.TrimSpace(row[7]))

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
		})
	}

	if len(servers) == 0 {
		return nil, fmt.Errorf("CSV contained no valid VPN servers")
	}
	return servers, nil
}

func parseServerConfig(body io.Reader, ip string) ([]byte, error) {
	reader := newCSVReader(body)
	for {
		row, err := reader.Read()
		if err == io.EOF {
			return nil, fmt.Errorf("server not found")
		}
		if err != nil {
			return nil, err
		}
		if len(row) < 15 || strings.EqualFold(strings.TrimSpace(row[0]), "HostName") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(row[6]), "JP") ||
			strings.TrimSpace(row[1]) != ip {
			continue
		}

		raw := strings.TrimSpace(row[14])
		config, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			config, err = base64.URLEncoding.DecodeString(raw)
		}
		if err != nil {
			return nil, fmt.Errorf("invalid Base64 OpenVPN config: %w", err)
		}
		if len(config) == 0 {
			return nil, fmt.Errorf("empty OpenVPN config")
		}
		return config, nil
	}
}
