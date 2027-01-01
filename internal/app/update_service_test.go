package app

import (
	"strings"
	"testing"
)

func TestChecksumForAsset(t *testing.T) {
	const digest = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	got, err := checksumForAsset(digest+"  umajpvpn-v1.2.3-windows-amd64.msi\n", "umajpvpn-v1.2.3-windows-amd64.msi")
	if err != nil {
		t.Fatal(err)
	}
	if got != digest {
		t.Fatalf("got %q, want %q", got, digest)
	}
	if _, err := checksumForAsset(strings.Repeat("0", 64)+"  other.zip\n", "missing.zip"); err == nil {
		t.Fatal("expected missing checksum error")
	}
	if _, err := checksumForAsset("not-a-digest  app.msi\n", "app.msi"); err == nil {
		t.Fatal("expected invalid digest to be rejected")
	}
}
