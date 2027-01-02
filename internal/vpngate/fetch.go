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

var httpClient = &http.Client{Timeout: fallbackTimeout}

// Fetch downloads lightweight VPN Gate metadata from the mirror first, falling
// back to the official API. Config payloads are never retained in the cache.
func Fetch() ([]Server, error) {
	return fetchFromSources([]string{mirrorAPIURL, officialAPIURL})
}

// FetchServerConfig downloads the same source sequence and decodes only the
// selected relay's config, keeping metadata and connection paths consistent.
func FetchServerConfig(ip string) ([]byte, error) {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return nil, fmt.Errorf("server IP is required")
	}
	return fetchServerConfigFromSources([]string{mirrorAPIURL, officialAPIURL}, ip)
}

func fetchFromSources(urls []string) ([]Server, error) {
	var errs []string
	for i, url := range urls {
		servers, err := fetchFromURL(url, sourceTimeout(i, len(urls)))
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

func fetchServerConfigFromSources(urls []string, ip string) ([]byte, error) {
	var errs []string
	for i, url := range urls {
		config, err := fetchServerConfigFromURL(url, sourceTimeout(i, len(urls)), ip)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", url, err))
			continue
		}
		return config, nil
	}
	return nil, fmt.Errorf("all VPN Gate config sources failed (%s)", strings.Join(errs, "; "))
}

func sourceTimeout(index, count int) time.Duration {
	if index == 0 && count > 1 {
		return mirrorTimeout
	}
	return fallbackTimeout
}

func fetchFromURL(url string, timeout time.Duration) ([]Server, error) {
	resp, err := fetchCSVResponse(url, timeout)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	limited := &io.LimitedReader{R: resp.Body, N: maxCSVSize + 1}
	servers, err := parseCSV(limited)
	if limited.N <= 0 {
		return nil, fmt.Errorf("VPN Gate CSV response exceeds %d bytes", maxCSVSize)
	}
	return servers, err
}

func fetchServerConfigFromURL(url string, timeout time.Duration, ip string) ([]byte, error) {
	resp, err := fetchCSVResponse(url, timeout)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	limited := &io.LimitedReader{R: resp.Body, N: maxCSVSize + 1}
	config, err := parseServerConfig(limited, ip)
	if limited.N <= 0 {
		return nil, fmt.Errorf("VPN Gate CSV response exceeds %d bytes", maxCSVSize)
	}
	if err != nil {
		return nil, fmt.Errorf("find OpenVPN config for %s: %w", ip, err)
	}
	return config, nil
}

func fetchCSVResponse(url string, timeout time.Duration) (*http.Response, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		cancel()
		return nil, err
	}
	req.Header.Set("User-Agent", "umajpvpn/1.0")
	req.Header.Set("Accept", "text/csv,*/*")
	resp, err := httpClient.Do(req)
	if err != nil {
		cancel()
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		cancel()
		return nil, fmt.Errorf("HTTP status: %s", resp.Status)
	}
	resp.Body = &cancelOnCloseReadCloser{ReadCloser: resp.Body, cancel: cancel}
	return resp, nil
}

type cancelOnCloseReadCloser struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (r *cancelOnCloseReadCloser) Close() error { err := r.ReadCloser.Close(); r.cancel(); return err }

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
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(row) < 15 || strings.EqualFold(strings.TrimSpace(row[0]), "HostName") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(row[6]), "JP") || strings.TrimSpace(row[14]) == "" {
			continue
		}
		ping, _ := strconv.Atoi(strings.TrimSpace(row[3]))
		speed, _ := strconv.Atoi(strings.TrimSpace(row[4]))
		sessions, _ := strconv.Atoi(strings.TrimSpace(row[7]))
		servers = append(servers, Server{
			HostName: strings.TrimSpace(row[0]), IP: strings.TrimSpace(row[1]),
			Ping: ping, Speed: speed / 125000,
			CountryLong: strings.TrimSpace(row[5]), CountryShort: strings.TrimSpace(row[6]),
			Sessions: sessions, Operator: strings.TrimSpace(row[12]), Message: strings.TrimSpace(row[13]),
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
		if !strings.EqualFold(strings.TrimSpace(row[6]), "JP") || strings.TrimSpace(row[1]) != ip {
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
