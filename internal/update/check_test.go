package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestVersionParts(t *testing.T) {
	tests := []struct {
		input string
		want  []int
	}{
		{"v1.2.3", []int{1, 2, 3}},
		{"1.2", []int{1, 2, 0}},
		{"v2.0.1-rc.1", []int{2, 0, 1}},
		{"dev", nil},
		{"dev-abcdef0", nil},
		{"", nil},
		{"v1", nil},
	}
	for _, tt := range tests {
		got := versionParts(tt.input)
		if len(got) != len(tt.want) {
			t.Errorf("versionParts(%q) = %v, want %v", tt.input, got, tt.want)
			continue
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Errorf("versionParts(%q) = %v, want %v", tt.input, got, tt.want)
				break
			}
		}
	}
}

func TestCompare(t *testing.T) {
	if compare([]int{1, 10, 0}, []int{1, 9, 9}) <= 0 {
		t.Fatal("expected 1.10.0 to be newer than 1.9.9")
	}
	if compare([]int{1, 2, 3}, []int{1, 2, 3}) != 0 {
		t.Fatal("expected equal versions")
	}
	if compare([]int{1, 2, 2}, []int{1, 2, 3}) >= 0 {
		t.Fatal("expected 1.2.2 to be older than 1.2.3")
	}
}

func TestCheckLatest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("missing User-Agent")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v1.3.0","html_url":"https://github.com/Shigure-Ruiseki/umajpvpn/releases/tag/v1.3.0"}`))
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	release, err := checkLatest(ctx, server.Client(), server.URL, []int{1, 2, 0})
	if err != nil {
		t.Fatal(err)
	}
	if release == nil || release.TagName != "v1.3.0" {
		t.Fatalf("unexpected release: %#v", release)
	}

	release, err = checkLatest(ctx, server.Client(), server.URL, []int{1, 3, 0})
	if err != nil {
		t.Fatal(err)
	}
	if release != nil {
		t.Fatalf("expected no update, got %#v", release)
	}
}
