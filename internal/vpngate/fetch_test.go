package vpngate

import (
	"encoding/base64"
	"encoding/csv"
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
