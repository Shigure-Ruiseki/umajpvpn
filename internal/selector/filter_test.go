package selector

import (
	"testing"

	"github.com/shigure-ruiseki/umajpvpn/internal/vpngate"
)

func TestFilterJapanWithoutDefaultIPExclusion(t *testing.T) {
	servers := []vpngate.Server{
		{HostName: "tokyo.example", IP: "219.100.37.10", CountryShort: "JP"},
		{HostName: "osaka.example", IP: "203.0.113.8", CountryShort: "JP"},
		{HostName: "seoul.example", IP: "198.51.100.4", CountryShort: "KR"},
		{HostName: "public-vpn-123.opengw.net", IP: "203.0.113.9", CountryShort: "JP"},
		{HostName: "PUBLIC-VPN-456.opengw.net", IP: "203.0.113.10", CountryShort: "JP"},
	}

	got, err := Filter(servers, Options{
		CountryCode:   "jp",
		ExcludedCIDRs: DefaultExcludedCIDRs,
	})
	if err != nil {
		t.Fatalf("Filter returned error: %v", err)
	}
	if len(got) != 2 || got[0].HostName != "tokyo.example" || got[1].HostName != "osaka.example" {
		t.Fatalf("expected both Japanese servers, including 219.100.37.x, got: %#v", got)
	}
}

func TestFilterRejectsInvalidCIDR(t *testing.T) {
	_, err := Filter(nil, Options{ExcludedCIDRs: []string{"not-a-cidr"}})
	if err == nil {
		t.Fatal("expected invalid CIDR error")
	}
}

func TestFilterDoesNotMutateInput(t *testing.T) {
	input := []vpngate.Server{
		{HostName: "one", IP: "203.0.113.1", CountryShort: "JP"},
		{HostName: "two", IP: "203.0.113.2", CountryShort: "JP"},
	}
	got, err := Filter(input, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(input) || &got[0] == &input[0] {
		t.Fatal("Filter must return an independent slice")
	}
}
