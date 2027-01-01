//go:build linux

package app

import "testing"

func TestLinuxPackageAssetName(t *testing.T) {
	tests := []struct {
		manager linuxPackageManager
		want    string
	}{
		{linuxAPT, "umajpvpn-v1.2.3-linux-amd64.deb"},
		{linuxRPM, "umajpvpn-v1.2.3-linux-amd64.rpm"},
		{linuxPacman, "umajpvpn-v1.2.3-linux-amd64.pkg.tar.zst"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := linuxPackageAssetName("v1.2.3", "amd64", tt.manager); got != tt.want {
			t.Errorf("linuxPackageAssetName(%q) = %q, want %q", tt.manager, got, tt.want)
		}
	}
}
