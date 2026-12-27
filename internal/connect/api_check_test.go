package connect

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckGameAPIStatus(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		wantBlock bool
		wantLimit bool
	}{
		{name: "success", status: http.StatusOK},
		{name: "not found still proves host is reachable", status: http.StatusNotFound},
		{name: "server error still proves host is reachable", status: http.StatusServiceUnavailable},
		{name: "forbidden", status: http.StatusForbidden, wantBlock: true},
		{name: "legal restriction", status: http.StatusUnavailableForLegalReasons, wantBlock: true},
		{name: "rate limited", status: http.StatusTooManyRequests, wantLimit: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
			}))
			defer server.Close()

			err := checkGameAPI(server.URL, server.Client())
			if got := errors.Is(err, ErrGameAPIBlocked); got != tt.wantBlock {
				t.Fatalf("errors.Is(err, ErrGameAPIBlocked) = %v, want %v (err: %v)", got, tt.wantBlock, err)
			}
			if got := errors.Is(err, ErrGameAPIRateLimited); got != tt.wantLimit {
				t.Fatalf("errors.Is(err, ErrGameAPIRateLimited) = %v, want %v (err: %v)", got, tt.wantLimit, err)
			}
		})
	}
}

func TestCheckGameAPIUnreachable(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()

	err := checkGameAPI(server.URL, server.Client())
	if !errors.Is(err, ErrGameAPIUnreachable) {
		t.Fatalf("errors.Is(err, ErrGameAPIUnreachable) = false, want true (err: %v)", err)
	}
}
