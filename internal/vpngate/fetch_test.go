package vpngate

import (
	"encoding/base64"
	"encoding/csv"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParseCSVReturnsJapanServersOnly(t *testing.T) {
	var input strings.Builder
	writer := csv.NewWriter(&input)
	config := base64.StdEncoding.EncodeToString([]byte("client\ndev tun\n"))
	rows := [][]string{
		{"jp-relay", "203.0.113.10", "443", "25", "1250000", "Japan", "JP", "10", "0", "0", "0", "0", "Tokyo ISP", "", config},
		{"us-relay", "198.51.100.20", "443", "30", "1250000", "United States", "US", "12", "0", "0", "0", "0", "US ISP", "", config},
		{"kr-relay", "198.51.100.30", "443", "35", "1250000", "Korea", "KR", "8", "0", "0", "0", "0", "KR ISP", "", config},
	}
	for _, row := range rows {
		if err := writer.Write(row); err != nil {
			t.Fatal(err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		t.Fatal(err)
	}

	servers, err := parseCSV(strings.NewReader(input.String()))
	if err != nil {
		t.Fatalf("parseCSV returned error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected exactly one Japan server, got %d", len(servers))
	}
	if servers[0].CountryShort != "JP" || servers[0].HostName != "jp-relay" {
		t.Fatalf("unexpected server returned: %#v", servers[0])
	}
}

func TestParseCSVReturnsErrorWhenNoJapanServersExist(t *testing.T) {
	var input strings.Builder
	writer := csv.NewWriter(&input)
	config := base64.StdEncoding.EncodeToString([]byte("client\ndev tun\n"))
	row := []string{"us-relay", "198.51.100.20", "443", "30", "1250000", "United States", "US", "12", "0", "0", "0", "0", "US ISP", "", config}
	if err := writer.Write(row); err != nil {
		t.Fatal(err)
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		t.Fatal(err)
	}

	_, err := parseCSV(strings.NewReader(input.String()))
	if err == nil {
		t.Fatal("expected error when feed contains no Japan servers")
	}
}

func TestFetchFromSourcesFallsBackToOfficial(t *testing.T) {
	config := base64.StdEncoding.EncodeToString([]byte("client\ndev tun\n"))
	csvBody := strings.Join([]string{
		"*vpn_servers",
		"#HostName,IP,Score,Ping,Speed,CountryLong,CountryShort,NumVpnSessions,Uptime,TotalUsers,TotalTraffic,LogType,Operator,Message,OpenVPN_ConfigData_Base64",
		strings.Join([]string{"jp-original", "203.0.113.10", "1", "20", "1250000", "Japan", "JP", "5", "0", "0", "0", "0", "Original ISP", "", config}, ","),
	}, "\n")

	mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "mirror unavailable", http.StatusServiceUnavailable)
	}))
	defer mirror.Close()

	original := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(csvBody))
	}))
	defer original.Close()

	servers, err := fetchFromSources([]string{mirror.URL, original.URL})
	if err != nil {
		t.Fatalf("expected fallback to succeed, got error: %v", err)
	}
	if len(servers) != 1 || servers[0].HostName != "jp-original" {
		t.Fatalf("unexpected fallback servers: %#v", servers)
	}
}

func TestFetchFromSourcesUsesMirrorFirst(t *testing.T) {
	config := base64.StdEncoding.EncodeToString([]byte("client\ndev tun\n"))
	csvBody := strings.Join([]string{
		"*vpn_servers",
		"#HostName,IP,Score,Ping,Speed,CountryLong,CountryShort,NumVpnSessions,Uptime,TotalUsers,TotalTraffic,LogType,Operator,Message,OpenVPN_ConfigData_Base64",
		strings.Join([]string{"jp-mirror", "203.0.113.11", "1", "15", "2500000", "Japan", "JP", "10", "0", "0", "0", "0", "Mirror ISP", "", config}, ","),
	}, "\n")

	mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(csvBody))
	}))
	defer mirror.Close()

	originalCalled := false
	original := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		originalCalled = true
		http.Error(w, "should not be called", http.StatusInternalServerError)
	}))
	defer original.Close()

	servers, err := fetchFromSources([]string{mirror.URL, original.URL})
	if err != nil {
		t.Fatalf("expected mirror to succeed, got error: %v", err)
	}
	if originalCalled {
		t.Fatal("expected original source not to be called when mirror succeeds")
	}
	if len(servers) != 1 || servers[0].HostName != "jp-mirror" {
		t.Fatalf("unexpected mirror servers: %#v", servers)
	}
}
