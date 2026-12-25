// Package updates finds out whether there is a newer CubeTrail.
package updates

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	latestRelease = "https://api.github.com/repos/davimatosms/cubetrail/releases/latest"
	releasePages  = "https://github.com/davimatosms/cubetrail/releases/"
	checkInterval = 24 * time.Hour
	checkTimeout  = 10 * time.Second
	maxAnswer     = 1 << 20
)

// Release is a version that the user can download.
type Release struct {
	Version string `json:"version"`
	URL     string `json:"url"`
}

// Checker asks GitHub at most once a day, and sends nothing about the user.
type Checker struct {
	Current string // Empty in a build made from the source, which never checks.
	address string
	client  *http.Client

	mu        sync.Mutex
	checkedAt time.Time
	newer     *Release
}

// NewChecker returns a checker for the version that is running.
func NewChecker(current string) *Checker {
	return &Checker{Current: current, address: latestRelease, client: &http.Client{Timeout: checkTimeout}}
}

// Newer returns the latest release when it is newer than this one, or nil. A failure waits
// for the next day too, so that a computer without internet does not keep trying.
func (c *Checker) Newer(ctx context.Context) (*Release, error) {
	if c.Current == "" {
		return nil, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.checkedAt.IsZero() && time.Since(c.checkedAt) < checkInterval {
		return c.newer, nil
	}
	latest, err := c.latest(ctx)
	if ctx.Err() != nil {
		return nil, ctx.Err() // The page was closed, which says nothing about GitHub.
	}
	c.checkedAt, c.newer = time.Now(), nil
	if err != nil {
		return nil, err
	}
	if latest != nil && isNewer(latest.Version, c.Current) {
		c.newer = latest
	}
	return c.newer, nil
}

func (c *Checker) latest(ctx context.Context) (*Release, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.address, nil)
	if err != nil {
		return nil, fmt.Errorf("check for updates: %w", err)
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "CubeTrail")
	response, err := c.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("check for updates: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return nil, nil // Nothing was released yet.
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("check for updates: GitHub answered %d", response.StatusCode)
	}
	var release struct {
		Tag string `json:"tag_name"`
		URL string `json:"html_url"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxAnswer)).Decode(&release); err != nil {
		return nil, fmt.Errorf("check for updates: %w", err)
	}
	if !strings.HasPrefix(release.URL, releasePages) {
		return nil, fmt.Errorf("check for updates: unexpected address %q", release.URL)
	}
	return &Release{Version: strings.TrimPrefix(release.Tag, "v"), URL: release.URL}, nil
}

var versionFormat = regexp.MustCompile(`^\d{1,9}\.\d{1,9}\.\d{1,9}$`)

// isNewer compares versions like 1.2.3. Any other format, such as a preview, is not offered.
func isNewer(candidate, current string) bool {
	if !versionFormat.MatchString(candidate) || !versionFormat.MatchString(current) {
		return false
	}
	return slices.Compare(numbers(candidate), numbers(current)) > 0
}

func numbers(version string) []int {
	var parts []int
	for part := range strings.SplitSeq(version, ".") {
		number, _ := strconv.Atoi(part) // The format was already checked.
		parts = append(parts, number)
	}
	return parts
}
