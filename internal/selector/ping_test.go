package selector

import (
	"testing"

	"github.com/shigure-ruiseki/umajpvpn/internal/vpngate"
)

func TestSortByPingOrdersMeasuredLatencyFirst(t *testing.T) {
	input := []vpngate.Server{
		{HostName: "slow", Ping: 80, Speed: 900},
		{HostName: "unknown", Ping: 0, Speed: 5000},
		{HostName: "fast", Ping: 12, Speed: 100},
		{HostName: "negative", Ping: -1, Speed: 1000},
		{HostName: "same-ping-slower", Ping: 12, Speed: 50},
	}

	got := SortByPing(input)
	want := []string{"fast", "same-ping-slower", "slow", "unknown", "negative"}
	for i, name := range want {
		if got[i].HostName != name {
			t.Fatalf("position %d: expected %q, got %q", i, name, got[i].HostName)
		}
	}
	if input[0].HostName != "slow" {
		t.Fatal("SortByPing mutated the input slice")
	}
}

func TestSortByPingUsesSpeedForEqualPing(t *testing.T) {
	input := []vpngate.Server{
		{HostName: "slower", Ping: 20, Speed: 100},
		{HostName: "faster", Ping: 20, Speed: 200},
	}
	got := SortByPing(input)
	if got[0].HostName != "faster" || got[1].HostName != "slower" {
		t.Fatalf("unexpected order: %#v", got)
	}
}
