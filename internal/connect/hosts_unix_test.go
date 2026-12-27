//go:build unix

package connect

import (
	"net"
	"strings"
	"testing"
)

func TestReplaceManagedHostsBlock(t *testing.T) {
	original := []byte("127.0.0.1 localhost\n" +
		hostsBeginMarker + "\n" +
		"192.0.2.1 " + gameAPIHostname + "\n" +
		hostsEndMarker + "\n" +
		"192.0.2.10 other.example\n")

	ips := []net.IP{net.ParseIP("198.51.100.10").To4(), net.ParseIP("198.51.100.11").To4()}
	got, err := replaceManagedHostsBlock(original, ips)
	if err != nil {
		t.Fatalf("replaceManagedHostsBlock returned error: %v", err)
	}

	text := string(got)
	for _, want := range []string{
		"127.0.0.1 localhost",
		"198.51.100.10\t" + gameAPIHostname,
		"198.51.100.11\t" + gameAPIHostname,
		"192.0.2.10 other.example",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("updated hosts file does not contain %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "192.0.2.1 "+gameAPIHostname) {
		t.Errorf("old managed entry was not replaced:\n%s", text)
	}
}

func TestReplaceManagedHostsBlockRejectsUnclosedMarker(t *testing.T) {
	original := []byte("127.0.0.1 localhost\n" + hostsBeginMarker + "\n192.0.2.1 " + gameAPIHostname + "\n")
	if _, err := replaceManagedHostsBlock(original, []net.IP{net.ParseIP("198.51.100.10").To4()}); err == nil {
		t.Fatal("expected an error for an unclosed managed block")
	}
}

func TestReplaceManagedHostsBlockRejectsUnmatchedEndMarker(t *testing.T) {
	original := []byte("127.0.0.1 localhost\n" + hostsEndMarker + "\n")
	if _, err := replaceManagedHostsBlock(original, []net.IP{net.ParseIP("198.51.100.10").To4()}); err == nil {
		t.Fatal("expected an error for an unmatched end marker")
	}
}
