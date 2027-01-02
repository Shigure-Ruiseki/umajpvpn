package vpngate

import (
	"encoding/base64"
	"encoding/csv"
	"strings"
	"testing"
)

func csvFixture(t *testing.T, rows ...[]string) string {
	t.Helper()
	var input strings.Builder
	writer := csv.NewWriter(&input)
	for _, row := range rows {
		if err := writer.Write(row); err != nil {
			t.Fatal(err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		t.Fatal(err)
	}
	return input.String()
}

func vpnRow(host, ip, country, config string) []string {
	return []string{host, ip, "443", "25", "1250000", country, country, "10", "0", "0", "0", "0", "Test ISP", "", config}
}

func TestParseCSVReturnsJapanServersOnly(t *testing.T) {
	config := base64.StdEncoding.EncodeToString([]byte("client\ndev tun\n"))
	input := csvFixture(t,
		vpnRow("jp-relay", "203.0.113.10", "JP", config),
		vpnRow("us-relay", "198.51.100.20", "US", config),
		vpnRow("kr-relay", "198.51.100.30", "KR", config),
	)

	servers, err := parseCSV(strings.NewReader(input))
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

func TestParseCSVDoesNotDecodeOrRetainConfigs(t *testing.T) {
	// Metadata parsing must not decode configs: a non-empty but invalid Base64
	// field is sufficient to include a relay in the lightweight server list.
	input := csvFixture(t, vpnRow("jp-relay", "203.0.113.10", "JP", "not-base64!"))
	servers, err := parseCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("parseCSV returned error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected one metadata record, got %d", len(servers))
	}
}

func TestParseServerConfigDecodesOnlyRequestedRelay(t *testing.T) {
	expected := []byte("client\ndev tun\n")
	config := base64.StdEncoding.EncodeToString(expected)
	input := csvFixture(t,
		vpnRow("other-relay", "203.0.113.20", "JP", "invalid-base64!"),
		vpnRow("target-relay", "203.0.113.10", "JP", config),
	)

	got, err := parseServerConfig(strings.NewReader(input), "203.0.113.10")
	if err != nil {
		t.Fatalf("parseServerConfig returned error: %v", err)
	}
	if string(got) != string(expected) {
		t.Fatalf("unexpected config: %q", got)
	}
}

func TestParseServerConfigReturnsErrorWhenRelayIsMissing(t *testing.T) {
	config := base64.StdEncoding.EncodeToString([]byte("client\n"))
	input := csvFixture(t, vpnRow("other-relay", "203.0.113.20", "JP", config))

	if _, err := parseServerConfig(strings.NewReader(input), "203.0.113.10"); err == nil {
		t.Fatal("expected error when relay is missing")
	}
}

func TestParseCSVReturnsErrorWhenNoJapanServersExist(t *testing.T) {
	config := base64.StdEncoding.EncodeToString([]byte("client\ndev tun\n"))
	input := csvFixture(t, vpnRow("us-relay", "198.51.100.20", "US", config))

	if _, err := parseCSV(strings.NewReader(input)); err == nil {
		t.Fatal("expected error when feed contains no Japan servers")
	}
}
