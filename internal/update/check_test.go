package update

import "testing"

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
