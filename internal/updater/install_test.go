package updater

import (
	"strings"
	"testing"
)

func TestChecksumFor(t *testing.T) {
	const digest = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	got, err := checksumFor(digest+"  umajpvpn-1.2.3-linux-amd64.tar.gz\n", "umajpvpn-1.2.3-linux-amd64.tar.gz")
	if err != nil {
		t.Fatal(err)
	}
	if got != digest {
		t.Fatalf("got %q, want %q", got, digest)
	}
	if _, err := checksumFor(strings.Repeat("0", 64)+"  other.zip\n", "missing.zip"); err == nil {
		t.Fatal("expected missing checksum error")
	}
}

