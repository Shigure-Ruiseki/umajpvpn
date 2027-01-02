package app

import "testing"

func TestSafeReleaseTag(t *testing.T) {
	tests := []struct {
		tag  string
		want bool
	}{
		{tag: "v1.2.3", want: true},
		{tag: "v1.2.3-rc.1", want: true},
		{tag: "v1.2.3+build.4", want: true},
		{tag: "", want: false},
		{tag: "v1.2.3/../../tmp", want: false},
		{tag: "v1.2.3\\\\payload", want: false},
		{tag: "v1.2.3\nnext", want: false},
		{tag: " v1.2.3", want: false},
	}
	for _, tt := range tests {
		if got := safeReleaseTag(tt.tag); got != tt.want {
			t.Errorf("safeReleaseTag(%q) = %t, want %t", tt.tag, got, tt.want)
		}
	}
}
