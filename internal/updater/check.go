package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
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

type releaseResponse struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
}

// CheckLatest returns the latest stable release when it is newer than currentVersion.
// Invalid and development versions are deliberately ignored.
func CheckLatest(ctx context.Context, currentVersion string) (*Release, error) {
	if _, ok := parseVersion(currentVersion); !ok {
		return nil, nil
	}

	client := &http.Client{Timeout: 6 * time.Second}
	return checkLatest(ctx, client, latestReleaseURL, currentVersion)
}

func checkLatest(ctx context.Context, client *http.Client, endpoint, currentVersion string) (*Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "umajpvpn-update-check")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub release API returned %s", resp.Status)
	}

	var latest releaseResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&latest); err != nil {
		return nil, fmt.Errorf("decode latest release: %w", err)
	}
	if latest.TagName == "" || latest.HTMLURL == "" {
		return nil, fmt.Errorf("latest release is missing its tag or URL")
	}
	if !IsNewer(latest.TagName, currentVersion) {
		return nil, nil
	}

	return &Release{TagName: latest.TagName, HTMLURL: latest.HTMLURL}, nil
}

// IsNewer compares the numeric major/minor/patch components of two versions.
// A leading "v" and prerelease/build suffixes are accepted.
func IsNewer(candidate, current string) bool {
	candidateParts, candidateOK := parseVersion(candidate)
	currentParts, currentOK := parseVersion(current)
	if !candidateOK || !currentOK {
		return false
	}
	for i := range candidateParts {
		if candidateParts[i] != currentParts[i] {
			return candidateParts[i] > currentParts[i]
		}
	}
	return false
}

func parseVersion(version string) ([3]int, bool) {
	var parts [3]int
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	version = strings.SplitN(version, "+", 2)[0]
	version = strings.SplitN(version, "-", 2)[0]

	fields := strings.Split(version, ".")
	if len(fields) != 3 {
		return parts, false
	}
	for i, field := range fields {
		if field == "" {
			return parts, false
		}
		value, err := strconv.Atoi(field)
		if err != nil || value < 0 {
			return parts, false
		}
		parts[i] = value
	}
	return parts, true
}
