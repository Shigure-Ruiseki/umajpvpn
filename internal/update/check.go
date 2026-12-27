package update

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const latestReleaseURL = "https://api.github.com/repos/Shigure-Ruiseki/umajpvpn/releases/latest"

type Release struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
}

func CheckLatest(ctx context.Context, currentVersion string) (*Release, error) {
	current := versionParts(currentVersion)
	if current == nil {
		return nil, nil
	}
	return checkLatest(ctx, &http.Client{Timeout: 6 * time.Second}, latestReleaseURL, current)
}

func checkLatest(ctx context.Context, client *http.Client, endpoint string, current []int) (*Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "UmaJPVPN-update-check")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub release API returned %s", resp.Status)
	}

	var latest Release
	if err := json.NewDecoder(resp.Body).Decode(&latest); err != nil {
		return nil, fmt.Errorf("decode latest release: %w", err)
	}
	available := versionParts(latest.TagName)
	if available == nil || compare(available, current) <= 0 {
		return nil, nil
	}
	if latest.HTMLURL == "" {
		return nil, fmt.Errorf("latest release is missing its release URL")
	}
	return &latest, nil
}

func versionParts(value string) []int {
	value = strings.TrimPrefix(strings.TrimSpace(value), "v")
	if value == "" || strings.Contains(strings.ToLower(value), "dev") {
		return nil
	}
	fields := strings.SplitN(value, "-", 2)[0]
	parts := strings.Split(fields, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return nil
	}
	for len(parts) < 3 {
		parts = append(parts, "0")
	}
	result := make([]int, 3)
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return nil
		}
		result[i] = n
	}
	return result
}

func compare(a, b []int) int {
	for i := range a {
		if a[i] > b[i] {
			return 1
		}
		if a[i] < b[i] {
			return -1
		}
	}
	return 0
}
