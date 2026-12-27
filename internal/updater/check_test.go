package updater

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIsNewer(t *testing.T) {
	tests := []struct {
		candidate string
		current   string
		want      bool
	}{
		{"v1.0.3", "1.0.2", true},
		{"1.1.0", "1.0.9", true},
		{"2.0.0", "1.99.99", true},
		{"1.0.2", "v1.0.2", false},
		{"1.0.1", "1.0.2", false},
		{"dev-abc123", "1.0.2", false},
		{"latest", "1.0.2", false},
	}
	for _, tt := range tests {
		if got := IsNewer(tt.candidate, tt.current); got != tt.want {
			t.Errorf("IsNewer(%q, %q) = %v, want %v", tt.candidate, tt.current, got, tt.want)
		}
	}
}

func TestCheckLatest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got == "" {
			t.Error("missing User-Agent")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v1.0.3","html_url":"https://github.com/Shigure-Ruiseki/umajpvpn/releases/tag/v1.0.3"}`))
	}))
	defer server.Close()

	client := &http.Client{Timeout: time.Second}
	release, err := checkLatest(context.Background(), client, server.URL, "1.0.2")
	if err != nil {
		t.Fatal(err)
	}
	if release == nil || release.TagName != "v1.0.3" {
		t.Fatalf("unexpected release: %#v", release)
	}

	release, err = checkLatest(context.Background(), client, server.URL, "1.0.3")
	if err != nil {
		t.Fatal(err)
	}
	if release != nil {
		t.Fatalf("expected no update, got %#v", release)
	}
}
